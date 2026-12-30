package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/maintenance"
	"github.com/Hecatoncheir/doctor/internal/repository"
	"github.com/Hecatoncheir/doctor/internal/selfupdate"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

var version = "dev"

type plan = maintenance.Plan

type request struct {
	Action string   `json:"action" jsonschema:"update, clean, install, track или settings"`
	Target string   `json:"target" jsonschema:"update: self, modules, system, managers, flatpak, flatpak-system. clean: summary (только оценка), cache, yay, orphans, flatpak, flatpak-system. install: имя зависимости или URL Git. track: URL Git и один ID в names. settings: recommended, all, custom"`
	Names  []string `json:"names,omitempty" jsonschema:"Имена для clean orphans, ID проверок для settings custom или один ID для update modules"`
}

func prepare(ctx context.Context, a *app.App, r request) (plan, error) {
	system := maintenance.New(a.Manager)
	switch r.Action {
	case "update":
		if len(r.Names) > 0 && r.Target != "modules" {
			return plan{}, fmt.Errorf("точечное обновление системных пакетов не поддерживается")
		}
		switch r.Target {
		case "self":
			return doctorPlan(ctx)
		case "modules":
			return modulePlan(ctx, a, r.Names)
		default:
			return system.Upgrade(ctx, r.Target)
		}
	case "clean":
		return system.Clean(ctx, r.Target, r.Names)
	case "install":
		if len(r.Names) != 0 {
			return plan{}, fmt.Errorf("укажите одну программу или URL")
		}
		if strings.Contains(r.Target, "://") {
			return gitPlan(ctx, a, r.Target)
		}
		return dependencyPlan(ctx, a, r.Target)
	case "track":
		return trackPlan(ctx, a, r.Target, r.Names)
	case "settings":
		return settingsPlan(a, r)
	}
	return plan{}, fmt.Errorf("неизвестное действие %q", r.Action)
}

func settingsPlan(a *app.App, r request) (plan, error) {
	s := app.Settings{All: r.Target == "all"}
	if r.Target != "custom" && r.Target != "all" && r.Target != "recommended" {
		return plan{}, fmt.Errorf("неизвестный набор")
	}
	if r.Target != "custom" && len(r.Names) > 0 {
		return plan{}, fmt.Errorf("список доступен только для custom")
	}
	if r.Target == "custom" {
		s.Selected = map[string]bool{}
		for _, e := range a.Entries {
			if a.System.Applies(e.Manifest) {
				s.Selected[e.ID] = slices.Contains(r.Names, e.ID)
			}
		}
		for _, id := range r.Names {
			if !s.Selected[id] {
				return plan{}, fmt.Errorf("неизвестная или недоступная проверка %q", id)
			}
		}
	}
	return plan{Title: "Сохранить набор " + r.Target, Details: r.Names, Apply: func(context.Context) error { return a.Save(s) }}, nil
}

func doctorPlan(ctx context.Context) (plan, error) {
	tag, asset, err := selfupdate.Check(ctx, version, variant)
	if err != nil {
		return plan{}, err
	}
	if tag == "" {
		return plan{Title: "В GitHub Releases пока нет стабильного выпуска Doctor"}, nil
	}
	if asset.Name == "" {
		return plan{Title: "Doctor " + version + " · обновление не требуется"}, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return plan{}, err
	}
	return plan{Title: "Обновить Doctor " + version + " → " + tag, Details: []string{asset.URL, asset.Digest, exe, "Предыдущая версия останется в " + exe + ".previous. После обновления перезапустите Doctor."}, Apply: func(ctx context.Context) error { return asset.Apply(ctx, exe) }}, nil
}

func modulePlan(ctx context.Context, a *app.App, names []string) (plan, error) {
	if len(names) > 1 {
		return plan{}, fmt.Errorf("укажите один ID проверки")
	}
	filter := strings.Join(names, "")
	updates, notes, err := repository.Updates(ctx, a.Directory, a.Catalog, filter)
	if err != nil {
		return plan{}, err
	}
	if len(updates) == 0 && len(notes) == 0 {
		return plan{Title: "Управляемых модулей не найдено"}, nil
	}
	for _, u := range updates {
		notes = append(notes, u.Description())
	}
	p := plan{Title: fmt.Sprintf("Обновления WASM · %d", len(updates)), Details: notes}
	if len(updates) > 0 {
		p.Apply = func(context.Context) error {
			for _, u := range updates {
				if err := u.Apply(a.Directory); err != nil {
					return fmt.Errorf("%s: %w", u.ID, err)
				}
			}
			return nil
		}
	}
	return p, nil
}

func dependencyPlan(ctx context.Context, a *app.App, name string) (plan, error) {
	switch name {
	case "git":
		return toolPlan(ctx, a, p.Tool{Binary: "git"})
	case "paccache", "checkupdates", "pacman-contrib":
		if name == "pacman-contrib" {
			name = "checkupdates"
		}
		return toolPlan(ctx, a, p.Tool{Binary: name, Packages: map[string]string{"arch": "pacman-contrib"}})
	}
	for _, t := range a.Run(ctx, "all").Recommendations {
		if name != "" && (name == t.Binary || name == t.Packages[a.System.Distro]) {
			return toolPlan(ctx, a, t)
		}
	}
	return plan{}, fmt.Errorf("нет недостающей зависимости %q", name)
}

func toolPlan(ctx context.Context, a *app.App, t p.Tool) (plan, error) {
	c, err := a.Manager.Find(ctx, t)
	if err != nil {
		return plan{}, err
	}
	source := "официальный репозиторий · pacman"
	if c.Manager == "yay" {
		source = "AUR · yay · проверьте сборочный сценарий перед установкой"
	}
	return plan{Title: "Установить " + c.Package + " для " + t.Binary, Details: []string{source}, Apply: func(ctx context.Context) error { return a.Manager.Install(ctx, c) }}, nil
}

func gitPlan(ctx context.Context, a *app.App, url string) (plan, error) {
	if err := repository.Validate(url); err != nil {
		return plan{}, err
	}
	if !a.Manager.Available("git") {
		return plan{}, fmt.Errorf("нужен Git · сначала выполните install git")
	}
	files, err := repository.Fetch(ctx, url, a.Catalog)
	if err != nil {
		return plan{}, err
	}
	details := []string{url, files[0].Revision, a.Directory}
	for _, f := range files {
		details = append(details, fmt.Sprintf("%s · %s · %s", f.ID, f.Version, f.Name))
	}
	return plan{Title: "Установить модули из доверенного репозитория", Details: details, Apply: func(context.Context) error {
		if err := repository.Save(a.Directory, files); err != nil {
			return err
		}
		for _, f := range files {
			category, _, _ := strings.Cut(f.ID, ".")
			a.Entries = append(a.Entries, catalog.Entry{Module: f.Module, Source: filepath.Join(a.Directory, category, f.ID+".wasm")})
		}
		return nil
	}}, nil
}

func trackPlan(ctx context.Context, a *app.App, url string, names []string) (plan, error) {
	if len(names) != 1 {
		return plan{}, fmt.Errorf("укажите URL и один ID модуля")
	}
	files, err := repository.Fetch(ctx, url, &catalog.Catalog{Engine: a.Engine})
	if err != nil {
		return plan{}, err
	}
	for _, f := range files {
		if f.ID != names[0] {
			continue
		}
		if err := repository.Track(a.Directory, f, false); err != nil {
			return plan{}, err
		}
		return plan{Title: "Связать существующий модуль " + f.ID + " с источником обновлений", Details: []string{url, f.Revision, f.Version}, Apply: func(context.Context) error { return repository.Track(a.Directory, f, true) }}, nil
	}
	return plan{}, fmt.Errorf("модуль %q не найден в репозитории", names[0])
}
