package host

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/internal/maintenance"
	pm "github.com/Hecatoncheir/doctor/internal/packages"
)

func archSource(ctx context.Context, id string) (any, error) {
	s := maintenance.New(pm.New("arch"))
	switch id {
	case "arch.kernel", "arch.reboot":
		return archKernel("/proc/sys/kernel/osrelease", "/usr/lib/modules")
	case "arch.initramfs":
		return initImages("/usr/lib/modules", "/boot")
	case "arch.pacnew":
		return configRemnants(ctx, "/etc")
	case "arch.mirrors":
		return archMirrors(ctx)
	case "arch.keyring":
		v, err := s.Read(ctx, "pacman", "-Q", "archlinux-keyring")
		if err != nil {
			return nil, err
		}
		return keyringVersion(v, time.Now())
	case "arch.cache", "arch.orphans":
		return cleanupFacts(ctx, s, id)
	case "arch.integrity":
		return integrity(ctx)
	}
	if id == "arch.aur" && !s.Available("yay") {
		return nil, nil
	}
	return packageList(ctx, s, id)
}

func cleanupFacts(ctx context.Context, s maintenance.System, id string) (any, error) {
	if id == "arch.cache" {
		v, err := s.Clean(ctx, "summary", nil)
		if err != nil {
			return nil, err
		}
		return facts.ArchCache{Archives: v.Cleanup.Total.Archives, Bytes: v.Cleanup.Total.Bytes}, nil
	}
	v, err := s.Clean(ctx, "orphans", nil)
	if err != nil {
		return nil, err
	}
	return archList(v.DisplayDetails()), nil
}

func packageList(ctx context.Context, s maintenance.System, id string) (facts.ArchList, error) {
	commands := map[string][]string{
		"arch.dkms":    {"dkms", "status"},
		"arch.aur":     {"yay", "-Qua", "--color", "never"},
		"arch.foreign": {"pacman", "-Qm"},
		"arch.updates": {"checkupdates", "--nocolor"},
		"arch.ignored": {"pacman-conf", "IgnorePkg", "IgnoreGroup"},
		"arch.rebuild": {"checkrebuild"},
	}
	cmd, ok := commands[id]
	if !ok {
		return facts.ArchList{}, fmt.Errorf("источник Arch недоступен")
	}
	raw, err := s.Read(ctx, cmd[0], cmd[1:]...)
	if err != nil {
		return facts.ArchList{}, fmt.Errorf("%s: проверка не выполнена", cmd[0])
	}
	var items []string
	for line := range strings.Lines(raw) {
		text := strings.Join(strings.Fields(line), " ")
		if text != "" {
			items = append(items, text)
		}
	}
	return archList(items), nil
}

func archList(items []string) facts.ArchList {
	out := facts.ArchList{Total: len(items), Items: []string{}}
	for _, item := range items[:min(len(items), 50)] {
		text := []rune(strings.ToValidUTF8(item, "?"))
		out.Items = append(out.Items, string(text[:min(len(text), 400)]))
	}
	return out
}

func keyringVersion(raw string, now time.Time) (facts.Keyring, error) {
	f := strings.Fields(raw)
	if len(f) != 2 || f[0] != "archlinux-keyring" || len(f[1]) < 8 {
		return facts.Keyring{}, fmt.Errorf("неизвестная версия archlinux-keyring")
	}
	published, err := time.Parse("20060102", f[1][:8])
	if err != nil || published.After(now) {
		return facts.Keyring{}, fmt.Errorf("неверная дата версии archlinux-keyring")
	}
	return facts.Keyring{Version: f[1], Age: int(now.Sub(published) / (24 * time.Hour))}, nil
}

func archKernel(release, root string) (facts.Kernel, error) {
	var v facts.Kernel
	raw, err := os.ReadFile(release)
	if err != nil {
		return v, err
	}
	v.Running = strings.TrimSpace(string(raw))
	dirs, err := os.ReadDir(root)
	if err != nil {
		return v, err
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		info, err := os.Stat(filepath.Join(root, d.Name(), "modules.dep"))
		if err == nil && info.Mode().IsRegular() {
			v.Installed = append(v.Installed, d.Name())
		}
		if err != nil && !os.IsNotExist(err) {
			return v, err
		}
	}
	if v.Running == "" || len(v.Installed) == 0 {
		return v, fmt.Errorf("не удалось определить ядра с установленными модулями")
	}
	return v, nil
}

var baseName = regexp.MustCompile("^[a-zA-Z0-9_+.-]+$")

func initImages(root, boot string) ([]facts.Initramfs, error) {
	files, err := filepath.Glob(filepath.Join(root, "*/pkgbase"))
	if err != nil {
		return nil, err
	}
	var images []facts.Initramfs
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		base := strings.TrimSpace(string(raw))
		if !baseName.MatchString(base) {
			return nil, fmt.Errorf("неизвестное имя ядра")
		}
		kernel, err := os.Stat(filepath.Join(boot, "vmlinuz-"+base))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		v := facts.Initramfs{Name: base}
		image, err := os.Stat(filepath.Join(boot, "initramfs-"+base+".img"))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		if err == nil && image.Mode().IsRegular() && image.Size() > 0 {
			v.Image = true
			v.Older = image.ModTime().Before(kernel.ModTime())
		}
		images = append(images, v)
	}
	if len(images) == 0 {
		return nil, fmt.Errorf("нет стандартных образов /boot/vmlinuz-*")
	}
	return images, nil
}

func configRemnants(ctx context.Context, root string) (facts.ArchList, error) {
	var changes []string
	var items []string
	skipped := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if path == root {
				return fmt.Errorf("каталог конфигурации недоступен")
			}
			skipped++
			return nil
		}
		if d.Type().IsRegular() && (strings.HasSuffix(path, ".pacnew") || strings.HasSuffix(path, ".pacsave")) {
			if len(items) < 50 {
				change := ""
				if strings.HasSuffix(path, ".pacnew") {
					change = configChange(path)
				}
				changes = append(changes, change)
			}
			items = append(items, filepath.Base(path))
		}
		return nil
	})
	v := archList(items)
	v.Skipped = skipped
	v.Changes = changes
	return v, err
}

// Сохраняем только имена пакетов. Пути из pacman не передаются модулю.
func integrity(ctx context.Context) (facts.ArchList, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pacman", "-Qkq")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = time.Second
	out := limitedOutput{max: 4 << 20}
	cmd.Stdout = &out
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1 && out.buf.Len() > 0) {
		return facts.ArchList{}, fmt.Errorf("pacman: проверка целостности не завершилась")
	}
	seen := map[string]bool{}
	var packages []string
	for line := range strings.Lines(out.buf.String()) {
		f := strings.Fields(line)
		if len(f) < 2 || !baseName.MatchString(f[0]) {
			return facts.ArchList{}, fmt.Errorf("неверный ответ pacman")
		}
		if !seen[f[0]] {
			packages = append(packages, f[0])
			seen[f[0]] = true
		}
	}
	return archList(packages), nil
}
