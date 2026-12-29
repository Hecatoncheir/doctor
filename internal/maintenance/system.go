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
)

type Plan struct {
	Title   string                      `json:"title"`
	Details []string                    `json:"details,omitempty"`
	Command []string                    `json:"command,omitempty"`
	Apply   func(context.Context) error `json:"-"`
}

type System struct {
	packages.Manager
	Read func(context.Context, string, ...string) (string, error)
}

func New(m packages.Manager) System { return System{m, read} }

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
		return Plan{}, fmt.Errorf("системное обновление поддерживается на Arch Linux")
	}
	if scope != "system" && scope != "managers" {
		return Plan{}, fmt.Errorf("неизвестный источник %q", scope)
	}
	if !s.Available("checkupdates") {
		return Plan{}, fmt.Errorf("для проверки обновлений нужен pacman-contrib (doctor install checkupdates)")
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
			info = append(info, bin+" · версия пакета неизвестна")
			continue
		}
		name := strings.Fields(installed)[0]
		for _, row := range updates {
			if strings.HasPrefix(row, name+" ") {
				installed = row
				upgradeManager = true
			}
		}
		info = append(info, "Менеджер · "+installed)
	}
	if scope == "managers" && unknownManager && !upgradeManager {
		return s.action("Не все версии менеджеров удалось определить", info), nil
	}
	if scope == "managers" && !upgradeManager {
		return s.action("Новых версий менеджеров не найдено", info), nil
	}
	if len(updates) == 0 {
		return s.action("Обновлений пакетов нет", info), nil
	}
	info = append(info, updates...)
	return s.action("Полное обновление Arch Linux вместе с менеджерами пакетов", info, cmd...), nil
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
		return s.action("Обновлений Flatpak "+where+" нет", nil), nil
	}
	return s.action("Обновление Flatpak "+where, strings.Split(list, "\n"), "flatpak", "update", where), nil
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
	case "cache", "yay":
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
		return s.action("Неиспользуемые зависимости · удаление только по имени через doctor clean orphans <имя>", candidates), nil
	}
	for _, name := range names {
		if !packageName.MatchString(name) || !slices.Contains(candidates, name) {
			return Plan{}, fmt.Errorf("%q отсутствует среди неиспользуемых зависимостей", name)
		}
	}
	cmd := append([]string{"sudo", "pacman", "-R", "--"}, names...)
	p := s.action("Удаление только выбранных зависимостей", names, cmd...)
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
	args := []string{"-k", "1", "--nocolor"}
	cmd := []string{"sudo", "paccache", "-r"}
	if scope == "yay" {
		base, err := os.UserCacheDir()
		if err != nil {
			return Plan{}, err
		}
		dir := filepath.Join(base, "yay")
		entries, err := os.ReadDir(dir)
		if err != nil {
			return Plan{}, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				args = append(args, "-c", filepath.Join(dir, entry.Name()))
			}
		}
		if len(args) == 3 {
			return Plan{Title: "Нет каталогов сборки yay"}, nil
		}
		cmd = []string{"paccache", "-r"}
	}
	preview := func(ctx context.Context) (string, error) {
		return s.Read(ctx, "paccache", append([]string{"-d", "-v"}, args...)...)
	}
	data, err := preview(ctx)
	if err != nil {
		return Plan{}, err
	}
	if data == "" || strings.Contains(data, "no candidate packages found") {
		return Plan{Title: "Нет старых архивов пакетов"}, nil
	}
	p := s.action("Удалить старые архивы · оставить последнюю версию каждого пакета", strings.Split(data, "\n"), append(cmd, args...)...)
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
		return Plan{Title: "Неиспользуемых сред Flatpak " + where + " нет"}, nil
	}
	p := s.action("Очистка неиспользуемых сред Flatpak "+where, strings.Split(list, "\n"), "flatpak", "uninstall", where, "--unused")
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
