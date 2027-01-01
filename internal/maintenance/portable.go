package maintenance

import (
	"context"
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/packages"
)

func (s System) portableUpgrade(ctx context.Context, scope string) (Plan, error) {
	backend := packages.For(s.Distro)
	if backend.Name == "" || !s.Available(backend.Name) {
		return Plan{}, fmt.Errorf("менеджер недоступен для %q", s.Distro)
	}
	if scope != "system" && scope != "managers" {
		return Plan{}, fmt.Errorf("неизвестный источник %q", scope)
	}
	var show, apply []string
	switch backend.Name {
	case "apt":
		show = []string{"apt-get", "--simulate", "upgrade"}
		apply = []string{"sudo", "apt-get", "upgrade"}
	case "dnf":
		show = []string{"dnf", "--quiet", "check-upgrade"}
		apply = []string{"sudo", "dnf", "upgrade"}
	case "brew":
		show = []string{"brew", "outdated", "--verbose"}
		apply = []string{"brew", "upgrade"}
	case "winget":
		show = []string{"winget", "upgrade", "--source", "winget", "--disable-interactivity"}
		apply = []string{"winget", "upgrade", "--source", "winget", "--all"}
	}
	out, err := s.Read(ctx, show[0], show[1:]...)
	if err != nil {
		return Plan{}, err
	}
	candidates := portableUpdates(backend.Name, out)
	if scope == "managers" {
		if backend.Name == "brew" {
			return s.brewUpdate(ctx)
		}
		if !managerPending(backend.Name, candidates) {
			return s.action(s.Style.Text("manager.none")+" · "+backend.Name, nil), nil
		}
	}
	if len(candidates) == 0 {
		return s.action(s.Style.Text("packages.none")+" · "+backend.Name, nil), nil
	}
	if !s.Available(apply[0]) {
		return Plan{}, fmt.Errorf("%s недоступен", apply[0])
	}
	return s.action(s.Style.Text("portable.update")+" · "+backend.Name, candidates, apply...), nil
}

// brew update обновляет сам Homebrew и его каталоги. Не меняем их при просмотре.
func (s System) brewUpdate(ctx context.Context) (Plan, error) {
	version, err := s.Read(ctx, "brew", "--version")
	if err != nil {
		return Plan{}, err
	}
	return s.action("Homebrew · brew update", []string{version, s.Style.Text("brew.refresh")}, "brew", "update"), nil
}

func portableUpdates(manager, output string) []string {
	var rows []string
	header := manager != "winget"
	for raw := range strings.Lines(output) {
		line := strings.TrimSpace(raw)
		if !header {
			header = strings.HasPrefix(line, "------")
			continue
		}
		switch manager {
		case "apt":
			if !strings.HasPrefix(line, "Inst ") {
				continue
			}
		case "winget":
			if len(strings.Fields(line)) < 4 {
				continue
			}
		case "dnf":
			if len(strings.Fields(line)) < 3 {
				continue
			}
		}
		if line != "" {
			rows = append(rows, line)
		}
	}
	return rows
}

func managerPending(manager string, rows []string) bool {
	for _, line := range rows {
		switch manager {
		case "apt":
			if strings.HasPrefix(line, "Inst apt ") {
				return true
			}
		case "dnf":
			if strings.HasPrefix(line, "dnf.") || strings.HasPrefix(line, "dnf5.") {
				return true
			}
		case "winget":
			if strings.Contains(line, "Microsoft.AppInstaller") {
				return true
			}
		}
	}
	return false
}
