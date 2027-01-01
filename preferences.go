package main

import (
	"cmp"
	"context"
	"fmt"
	"github.com/Hecatoncheir/doctor/internal/background"
	"os"
	"path/filepath"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

type choice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func choices(a *app.App, key string) []choice {
	var items []choice
	switch key {
	case "theme":
		for _, t := range a.Resources.Themes {
			items = append(items, choice{t.ID, t.Name})
		}
	case "language":
		for _, l := range a.Resources.Languages {
			items = append(items, choice{l.ID, l.Name})
		}
	}
	slices.SortFunc(items, func(a, b choice) int { return cmp.Compare(a.ID, b.ID) })
	return items
}

func preferences(a *app.App) map[string]any {
	return map[string]any{"themes": choices(a, "theme"), "languages": choices(a, "language"), "theme": a.Style.Theme.ID, "language": a.Style.Language.ID, "warnings": a.Resources.Warnings}
}

func settings(ctx context.Context, a *app.App) error {
	for _, dir := range []string{"themes", "languages"} {
		if err := os.MkdirAll(filepath.Join(filepath.Dir(a.Config), dir), 0700); err != nil {
			return err
		}
	}
	for {
		a.ReloadStyle()
		t := a.Style.Text
		status := t("off")
		if a.Settings.Network {
			status = t("on")
		}
		opts := options(t("preset"), t("theme")+" · "+a.Style.Theme.Name, t("language")+" · "+a.Style.Language.Name, t("profiles"), t("network")+" · "+status, t("startup")+" · "+t("startup."+a.Settings.StartupMode()), t("back"))
		timer := background.New(a.Config)
		if timer.Supported() || timer.Installed() {
			state := "off"
			if timer.Installed() {
				state = "on"
			}
			opts = append(opts[:len(opts)-1], options(t("background")+" · "+t("background."+state), t("back"))...)
		}
		picked, err := ui.Choose(a.Style, t("settings"), a.Resources.Warnings, opts, false)
		if err != nil || len(picked) == 0 || picked[0] == len(opts)-1 {
			return err
		}
		switch picked[0] {
		case 0:
			_, err = selectChecks(a, nil)
		case 1:
			err = choosePreference(a, "theme", a.Style.Theme.ID)
		case 2:
			err = choosePreference(a, "language", a.Style.Language.ID)
		case 3:
			_, err = selectProfiles(a)
		case 4:
			err = chooseNetwork(a)
		case 5:
			err = chooseStartup(a)
		case 6:
			err = chooseBackground(ctx, a)
		}
		if err != nil {
			return err
		}
	}
}

func choosePreference(a *app.App, key, current string) error {
	a.ReloadStyle()
	items := choices(a, key)
	var opts []ui.Option
	for _, item := range items {
		mark := "  "
		if current == item.ID {
			mark = "✓ "
		}
		opts = append(opts, ui.Option{Text: mark + item.Name + " · " + item.ID})
	}
	lines := []string{filepath.Join(filepath.Dir(a.Config), key+"s")}
	lines = append(lines, a.Resources.Warnings...)
	picked, err := ui.Choose(a.Style, a.Style.Text(key), lines, opts, false)
	if err != nil || len(picked) == 0 {
		return err
	}
	next, err := preference(a, key, items[picked[0]].ID)
	if err != nil {
		return err
	}
	return a.Save(next)
}

func preference(a *app.App, key, id string) (app.Settings, error) {
	s := a.Settings
	switch {
	case key == "theme" && a.Resources.Themes[id].ID != "":
		s.Theme = id
	case key == "language" && a.Resources.Languages[id].ID != "":
		s.Language = id
	default:
		return s, fmt.Errorf("неизвестное значение %s %q", key, id)
	}
	return s, nil
}

func selectProfiles(a *app.App) (bool, error) {
	t := a.Style.Text
	profiles := a.Profiles()
	var opts []ui.Option
	for _, profile := range profiles {
		checked := slices.Contains(a.Settings.Profiles, profile.ID)
		if len(a.Settings.Profiles) == 0 && !a.Settings.All {
			checked = profile.ID == "recommended"
		}
		opts = append(opts, ui.Option{Text: fmt.Sprintf("%s · %d", profile.Name, len(profile.Checks)), Checked: checked})
	}
	chosen, err := ui.Choose(a.Style, t("profiles"), []string{t("profiles.help")}, opts, true)
	if err != nil || len(chosen) == 0 {
		return false, err
	}
	var ids []string
	for _, index := range chosen {
		ids = append(ids, profiles[index].ID)
	}
	s, err := a.WithProfiles(ids)
	if err != nil {
		return false, err
	}
	var checks []ui.Option
	var names []string
	var defaults []bool
	for _, e := range a.Entries {
		if !a.System.Applies(e.Manifest) {
			continue
		}
		checked := s.Enabled(e)
		defaults = append(defaults, checked)
		if slices.Equal(a.Settings.Profiles, s.Profiles) {
			checked = a.Settings.Enabled(e)
		}
		checks = append(checks, ui.Option{Text: a.Name(e) + " · " + e.ID, Checked: checked})
		names = append(names, e.ID)
	}
	selected, err := ui.Choose(a.Style, t("choose"), ids, checks, true)
	if err != nil || selected == nil {
		return false, err
	}
	s.Selected = map[string]bool{}
	for i, name := range names {
		enabled := slices.Contains(selected, i)
		if enabled != defaults[i] {
			s.Selected[name] = enabled
		}
	}
	return true, a.Save(s)
}

func chooseNetwork(a *app.App) error {
	t := a.Style.Text
	picked, err := ui.Choose(a.Style, t("network"), nil, options(t("off"), t("on")), false)
	if err != nil || len(picked) == 0 {
		return err
	}
	s := a.Settings
	s.Network = picked[0] == 1
	return a.Save(s)
}

func profileSettings(a *app.App, r request) (app.Settings, error) {
	s := a.Settings
	switch r.Target {
	case "startup":
		return a.WithStartup(r.Names)
	case "profiles":
		return a.WithProfiles(r.Names)
	case "network":
		if len(r.Names) != 1 || (r.Names[0] != "on" && r.Names[0] != "off") {
			return s, fmt.Errorf("укажите on или off")
		}
		s.Network = r.Names[0] == "on"
	case "overrides":
		s.Selected = map[string]bool{}
		for _, value := range r.Names {
			if len(value) < 2 || (value[0] != '+' && value[0] != '-') {
				return s, fmt.Errorf("нужен +ID или -ID")
			}
			id := value[1:]
			found := false
			for _, e := range a.Entries {
				if e.ID == id && a.System.Applies(e.Manifest) {
					found = true
					break
				}
			}
			if _, exists := s.Selected[id]; !found || exists {
				return s, fmt.Errorf("неверный или повторный ID %q", id)
			}
			s.Selected[id] = value[0] == '+'
		}
	}
	return s, nil
}

func chooseStartup(a *app.App) error {
	t := a.Style.Text
	modes := []string{"quick", "all", "manual", "custom"}
	var opts []ui.Option
	for _, mode := range modes {
		mark := "  "
		if mode == a.Settings.StartupMode() {
			mark = "✓ "
		}
		opts = append(opts, ui.Option{Text: mark + t("startup."+mode)})
	}
	picked, err := ui.Choose(a.Style, t("startup"), []string{t("startup.help")}, opts, false)
	if err != nil || len(picked) == 0 {
		return err
	}
	names := []string{modes[picked[0]]}
	if names[0] == "custom" {
		entries := a.StartupEntries()
		if len(entries) == 0 {
			return fmt.Errorf("%s", t("no.modules"))
		}
		var checks []ui.Option
		for _, e := range entries {
			checks = append(checks, ui.Option{Text: a.Name(e) + " · " + e.ID, Checked: a.Settings.Automatic(e)})
		}
		selected, err := ui.Choose(a.Style, t("startup"), []string{t("startup.custom.help")}, checks, true)
		if err != nil || selected == nil {
			return err
		}
		for _, i := range selected {
			names = append(names, entries[i].ID)
		}
	}
	next, err := a.WithStartup(names)
	if err != nil {
		return err
	}
	return a.Save(next)
}
