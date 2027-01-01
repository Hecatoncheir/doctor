// Package maintenance готовит планы системных операций. Чтение и выполнение разделены.
package maintenance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/packages"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	"github.com/Hecatoncheir/doctor/internal/reclaim"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Plan struct {
	Choices  []string           `json:"-"`
	Forecast []reclaim.Forecast `json:"forecast,omitempty"`
	Files    reclaim.Files      `json:"-"`
	Operation
	Result   *p.Result                   `json:"-"`
	Cleanup  *Cleanup                    `json:"cleanup,omitempty"`
	Warnings map[string]string           `json:"warnings,omitempty"`
	Title    string                      `json:"title"`
	Details  []string                    `json:"details,omitempty"`
	Command  []string                    `json:"command,omitempty"`
	Apply    func(context.Context) error `json:"-"`
}

type System struct {
	Style presentation.Style
	packages.Manager
	Read func(context.Context, string, ...string) (string, error)
}

func New(m packages.Manager) System { return System{Manager: m, Read: read} }

func read(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "NO_COLOR=1")
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if name == "dnf" && exit.ExitCode() == 100 {
			return strings.TrimSpace(string(data)), nil
		}
		emptyQuery := (name == "pacman" || name == "yay") && exit.ExitCode() == 1
		noUpdates := name == "checkupdates" && exit.ExitCode() == 2
		if len(data) == 0 && len(exit.Stderr) == 0 && (emptyQuery || noUpdates) {
			return "", nil
		}
		return "", fmt.Errorf("%s: %w · %s", name, err, strings.TrimSpace(string(exit.Stderr)))
	}
	return strings.TrimSpace(string(data)), err
}

func (s System) action(title string, details []string, cmd ...string) Plan {
	p := Plan{Title: title, Details: details, Command: cmd}
	if len(cmd) > 0 {
		p.Apply = func(ctx context.Context) error { return s.Run(ctx, true, cmd[0], cmd[1:]...) }
	}
	return p
}

func (s System) Upgrade(ctx context.Context, scope string) (Plan, error) {
	if strings.HasPrefix(scope, "flatpak") {
		return s.flatpak(ctx, scope, false)
	}
	if s.Distro != "arch" {
		return s.portableUpgrade(ctx, scope)
	}
	if scope != "system" && scope != "managers" {
		return Plan{}, fmt.Errorf("неизвестный источник %q", scope)
	}
	if !s.Available("checkupdates") {
		return Plan{}, fmt.Errorf("для проверки обновлений нужен pacman-contrib (doctor install checkupdates)")
	}
	if !s.Available("fakeroot") {
		return Plan{}, fmt.Errorf("для checkupdates нужен fakeroot (doctor install fakeroot)")
	}
	repo, err := s.Read(ctx, "checkupdates", "--nocolor")
	if err != nil {
		return Plan{}, err
	}
	cmd := []string{"sudo", "pacman", "-Syu"}
	var aur string
	if s.Available("yay") {
		aur, err = s.Read(ctx, "yay", "-Qua", "--color", "never")
		if err != nil {
			return Plan{}, err
		}
		cmd = []string{"yay", "-Syu"}
	}
	updates := strings.FieldsFunc(repo+"\n"+aur, func(r rune) bool { return r == '\n' })
	var info []string
	unknownManager := false
	upgradeManager := false
	for _, bin := range []string{"pacman", "yay", "flatpak"} {
		if !s.Available(bin) {
			continue
		}
		installed, err := s.Read(ctx, "pacman", "-Q", bin)
		if err != nil || installed == "" {
			unknownManager = true
			info = append(info, bin+" · "+s.Style.Text("manager.unknown"))
			continue
		}
		name := strings.Fields(installed)[0]
		for _, row := range updates {
			if strings.HasPrefix(row, name+" ") {
				installed = row
				upgradeManager = true
			}
		}
		info = append(info, s.Style.Text("manager")+" · "+installed)
	}
	if scope == "managers" && unknownManager && !upgradeManager {
		return s.action(s.Style.Text("manager.partial"), info), nil
	}
	if scope == "managers" && !upgradeManager {
		return s.action(s.Style.Text("manager.none"), info), nil
	}
	if len(updates) == 0 {
		return s.action(s.Style.Text("packages.none"), info), nil
	}
	info = append(info, updates...)
	return s.action(s.Style.Text("packages.update"), info, cmd...), nil
}

func (s System) flatpak(ctx context.Context, scope string, clean bool) (Plan, error) {
	where := "--user"
	if scope == "flatpak-system" {
		where = "--system"
	} else if scope != "flatpak" {
		return Plan{}, fmt.Errorf("используйте flatpak или flatpak-system")
	}
	if !s.Available("flatpak") {
		return Plan{}, fmt.Errorf("Flatpak не установлен")
	}
	if clean {
		return s.unused(ctx, where)
	}
	list, err := s.Read(ctx, "flatpak", "remote-ls", where, "--updates", "--columns=ref")
	if err != nil {
		return Plan{}, err
	}
	if list == "" {
		return s.action(s.Style.Text("flatpak.none")+" "+where, nil), nil
	}
	return s.action(s.Style.Text("flatpak.update")+" "+where, strings.Split(list, "\n"), "flatpak", "update", where), nil
}

func (s System) Clean(ctx context.Context, scope string, names []string) (Plan, error) {
	if scope != "orphans" && len(names) > 0 {
		return Plan{}, fmt.Errorf("имена пакетов поддерживает только clean orphans")
	}
	if strings.HasPrefix(scope, "flatpak") {
		return s.flatpak(ctx, scope, true)
	}
	if s.Distro != "arch" {
		return Plan{}, fmt.Errorf("этот способ очистки поддерживается на Arch Linux")
	}
	switch scope {
	case "orphans":
		return s.orphans(ctx, names)
	case "cache", "yay", "summary":
		return s.cache(ctx, scope)
	}
	return Plan{}, fmt.Errorf("неизвестный режим очистки %q", scope)
}

var packageName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9@._+-]*$`)

func (s System) candidates(ctx context.Context) ([]string, error) {
	data, err := s.Read(ctx, "pacman", "-Qdtq")
	if err != nil {
		return nil, err
	}
	return strings.Fields(data), nil
}

func (s System) orphans(ctx context.Context, names []string) (Plan, error) {
	candidates, err := s.candidates(ctx)
	if err != nil {
		return Plan{}, err
	}
	if len(names) == 0 {
		return Plan{Title: s.Style.Text("orphans.preview"), Details: candidates, Warnings: s.orphanWarnings(candidates)}, nil
	}
	for _, name := range names {
		if !packageName.MatchString(name) || !slices.Contains(candidates, name) {
			return Plan{}, fmt.Errorf("%q отсутствует среди неиспользуемых зависимостей", name)
		}
	}
	cmd := append([]string{"sudo", "pacman", "-R", "--"}, names...)
	p := s.action(s.Style.Text("orphans.remove"), names, cmd...)
	p.Warnings = s.orphanWarnings(names)
	run := p.Apply
	p.Apply = func(ctx context.Context) error {
		now, err := s.candidates(ctx)
		if err != nil {
			return err
		}
		if !slices.Equal(now, candidates) {
			return fmt.Errorf("состав зависимостей изменился, повторите просмотр")
		}
		return run(ctx)
	}
	return p, nil
}

func (s System) cache(ctx context.Context, scope string) (Plan, error) {
	if !s.Available("paccache") {
		return Plan{}, fmt.Errorf("нужен pacman-contrib (doctor install paccache)")
	}
	if scope == "summary" {
		return s.summary(ctx)
	}
	args, err := cacheArgs(scope)
	if err != nil {
		return Plan{}, err
	}
	if len(args) == 0 {
		return Plan{Title: s.Style.Text("cache.no-yay")}, nil
	}
	cmd := []string{"sudo", "paccache", "-r"}
	if scope == "yay" {
		cmd = cmd[1:]
	}
	preview := func(ctx context.Context) (string, error) {
		return s.Read(ctx, "paccache", append([]string{"-d", "-vv", "-z"}, args...)...)
	}
	data, err := preview(ctx)
	if err != nil {
		return Plan{}, err
	}
	if data == "" || strings.HasPrefix(data, "==> no candidate packages found") {
		return Plan{Title: s.Style.Text("cache.none")}, nil
	}
	files := reclaim.Files{}
	var names []string
	_, err = measure(data, map[string]bool{}, func(path string, info os.FileInfo) {
		files.Add(cacheName(scope), info)
		names = append(names, filepath.Base(path))
	})
	if err != nil {
		return Plan{}, err
	}
	p := s.action(s.Style.Text("cache.remove"), names, append(cmd, args...)...)
	p.Files = files
	return recheck(p, preview, data), nil
}

// У flatpak uninstall --unused нет режима предпросмотра. При наличии
// PyGObject получаем список через API libflatpak без запуска удаления.
const listUnused = `import gi,sys
gi.require_version("Flatpak","1.0")
from gi.repository import Flatpak
scope = Flatpak.Installation.new_user if sys.argv[1]=="--user" else Flatpak.Installation.new_system
print("\n".join(sorted(ref.format_ref() for ref in scope(None).list_unused_refs(None,None))))`

func (s System) unused(ctx context.Context, where string) (Plan, error) {
	preview := func(ctx context.Context) (string, error) {
		return s.Read(ctx, "python3", "-I", "-c", listUnused, where)
	}
	list, err := preview(ctx)
	if err != nil {
		return Plan{}, fmt.Errorf("для предпросмотра Flatpak нужны python-gobject и libflatpak: %w", err)
	}
	if list == "" {
		return Plan{Title: s.Style.Text("flatpak.used") + " " + where}, nil
	}
	p := s.action(s.Style.Text("flatpak.clean")+" "+where, strings.Split(list, "\n"), "flatpak", "uninstall", where, "--unused")
	return recheck(p, preview, list), nil
}

func recheck(p Plan, preview func(context.Context) (string, error), expected string) Plan {
	run := p.Apply
	p.Apply = func(ctx context.Context) error {
		now, err := preview(ctx)
		if err != nil {
			return err
		}
		if now != expected {
			return fmt.Errorf("список кандидатов изменился, повторите просмотр")
		}
		return run(ctx)
	}
	return p
}
