package app

import (
	"fmt"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/catalog"
)

func (s Settings) StartupMode() string {
	switch s.Startup {
	case "manual", "all", "custom":
		return s.Startup
	default:
		return "quick"
	}
}

func (s Settings) Automatic(e catalog.Entry) bool {
	if e.Execution != nil && e.Execution.Cost == "heavy" {
		return false
	}
	switch s.StartupMode() {
	case "all":
		return true
	case "manual":
		return false
	case "custom":
		return slices.Contains(s.Auto, e.ID)
	default:
		return e.Execution == nil || e.Execution.Cost != "periodic"
	}
}

func (a *App) StartupEntries() []catalog.Entry {
	var entries []catalog.Entry
	for _, e := range a.Entries {
		if a.System.Applies(e.Manifest) && a.Settings.Enabled(e) && a.blocked(e, "") == "" {
			entries = append(entries, e)
		}
	}
	return entries
}

func (a *App) WithStartup(names []string) (Settings, error) {
	s := a.Settings
	if len(names) == 0 {
		return s, fmt.Errorf("укажите режим запуска")
	}
	s.Startup, s.Auto = names[0], nil
	if s.Startup != s.StartupMode() || (s.Startup != "custom" && len(names) != 1) {
		return a.Settings, fmt.Errorf("ожидается quick, manual, all или custom со списком ID")
	}
	if s.Startup == "custom" {
		entries := a.StartupEntries()
		for _, id := range names[1:] {
			if slices.Contains(s.Auto, id) || !slices.ContainsFunc(entries, func(e catalog.Entry) bool { return e.ID == id }) {
				return a.Settings, fmt.Errorf("проверка недоступна для автозапуска или повторяется %q", id)
			}
			s.Auto = append(s.Auto, id)
		}
	}
	return s, nil
}
