package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/background"
	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/maintenance"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	"github.com/Hecatoncheir/doctor/internal/repository"
	"github.com/Hecatoncheir/doctor/internal/selfupdate"
	"github.com/Hecatoncheir/doctor/internal/workstation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

var version = "dev"

type plan = maintenance.Plan

type request struct {
	Action string   `json:"action" jsonschema:"background (target run), fix, optimize, snapshot, inspect, update, rollback, clean, pacnew, install, track или settings"`
	Target string   `json:"target" jsonschema:"pacnew: merge или rollback. fix: appearance. optimize: startup. rollback: settings или modules. snapshot: фильтр проверок или пустая строка. clean или settings: history. inspect: точный ID проверки SMBIOS. rollback: modules и один ID в names. update: self, modules, system, managers, flatpak, flatpak-system. clean: dev (go, pip), shaders (steam, mesa), summary (только оценка), cache, yay, orphans, flatpak, flatpak-system. install: имя зависимости, URL Git или official с профилем в names. track: URL Git и один ID в names. settings: recommended, all, custom, theme, language, profiles, overrides, network, startup, background"`
	Names  []string `json:"names,omitempty" jsonschema:"Для pacnew путь относительно /etc и необязательные номера фрагментов с единицы. Для отката только имя резервной копии. Для settings history: on/off, необязательно часы замеров, дни средних, дни отчётов и МиБ. Для clean history без ID только автоматические записи, с ID только указанные ручные. Для startup режим quick, all, manual или custom с последующими ID проверок. Для profiles список ID, для overrides +ID или -ID, для network или background on или off. Имена для clean orphans, ID проверок для settings custom или один ID для update modules, settings theme или settings language"`
}

func buildPlan(ctx context.Context, a *app.App, r request) (plan, error) {
	system := maintenance.New(a.Manager)
	system.Style = a.Style
	switch r.Action {
	case "pacnew":
		return pacnewPlan(a, r)
	case "background":
		if r.Target != "run" || len(r.Names) != 0 {
			return plan{}, fmt.Errorf("укажите background run")
		}
		timer := background.New(a.Config)
		if !timer.Status(ctx)["active"] {
			return plan{}, fmt.Errorf("таймер выключен")
		}
		return plan{Title: a.Style.Text("background"), Details: []string{a.Style.Text("background.help")}, Apply: func(ctx context.Context) error { return timer.Run(ctx, "start", "doctor-monitor.service") }}, nil
	case "fix", "optimize":
		return configPlan(a, r)
	case "snapshot":
		return snapshotPlan(a, r)
	case "inspect":
		return inspectPlan(a, r)
	case "update":
		if len(r.Names) > 0 && r.Target != "modules" {
			return plan{}, fmt.Errorf("точечное обновление системных пакетов не поддерживается")
		}
		switch r.Target {
		case "self":
			return doctorPlan(ctx, a.Style)
		case "modules":
			return modulePlan(ctx, a, r.Names)
		default:
			p, err := system.Upgrade(ctx, r.Target)
			return system.Checked(p, r.Target, true), err
		}
	case "rollback":
		if r.Target == "settings" {
			return configPlan(a, r)
		}
		if r.Target != "modules" || len(r.Names) != 1 {
			return plan{}, fmt.Errorf("укажите rollback modules и один ID")
		}
		u, err := repository.Rollback(ctx, a.Directory, a.Catalog, r.Names[0])
		if err != nil {
			return plan{}, err
		}
		return plan{Title: a.Style.Text("maintenance.rollback"), Details: []string{u.Description()}, Apply: func(context.Context) error { return u.Apply(a.Directory) }}, nil
	case "clean":
		if r.Target == "dev" || r.Target == "shaders" {
			cp, err := workstation.Plan(ctx, r.Target, r.Names)
			p := plan{Title: a.Style.Text("cache." + r.Target), Details: cp.Details, Choices: cp.Details, Apply: cp.Apply, Files: cp.Files}
			return forecast(a.Style, p), err
		}
		if r.Target == "history" {
			return historyClean(ctx, a, r.Names)
		}
		p, err := system.Clean(ctx, r.Target, r.Names)
		if err != nil {
			return plan{}, err
		}
		if r.Target == "summary" {
			// Полный обход кешей разработки выполняется только по явному запросу.
			for _, id := range []string{"go", "pip"} {
				dev, err := workstation.Plan(ctx, "dev", []string{id})
				if ctx.Err() != nil {
					return plan{}, ctx.Err()
				}
				if err != nil {
					p.Details = append(p.Details, id+" · "+a.Style.Text("cache.excluded"))
					continue
				}
				p.Files.Merge(dev.Files)
				p.Details = append(p.Details, dev.Details...)
			}
		}
		return forecast(a.Style, system.Checked(p, r.Target, false)), nil
	case "install":
		if r.Target == "official" {
			return officialPlan(a, r.Names)
		}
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
		if r.Target == "background" {
			return timerPlan(ctx, a, r.Names)
		}
		if r.Target == "history" {
			return historySettings(a, r.Names)
		}
		return settingsPlan(a, r)
	}
	return plan{}, fmt.Errorf("неизвестное действие %q", r.Action)
}

func forecast(style presentation.Style, p plan) plan {
	if len(p.Files) == 0 && p.Cleanup == nil {
		return p
	}
	mounts, err := host.LocalMounts()
	project := p.Files.Project
	if p.Cleanup != nil {
		project = p.Files.Summary
	}
	rows, missing := project(mounts)
	p.Forecast = rows
	p.Files = nil
	for _, row := range rows {
		p.Details = append(p.Details, row.Describe(style))
		if len(row.Next) > 0 {
			p.Details = append(p.Details, row.Path+" · "+style.Text("cache.next")+" · "+strings.Join(row.Next, " · "))
		}
	}
	if err != nil || missing {
		p.Details = append(p.Details, style.Text("cache.partial"))
	}
	return p
}

func settingsPlan(a *app.App, r request) (plan, error) {
	if r.Target == "profiles" || r.Target == "network" || r.Target == "overrides" || r.Target == "startup" {
		s, err := profileSettings(a, r)
		if err != nil {
			return plan{}, err
		}
		return plan{Title: a.Style.Text("save.set") + " · " + r.Target, Details: r.Names, Apply: func(context.Context) error { return a.Save(s) }}, nil
	}
	if r.Target == "theme" || r.Target == "language" {
		if len(r.Names) != 1 {
			return plan{}, fmt.Errorf("укажите один ID из doctor_list")
		}
		s, err := preference(a, r.Target, r.Names[0])
		if err != nil {
			return plan{}, err
		}
		return plan{Title: a.Style.Text(r.Target) + " · " + r.Names[0], Apply: func(context.Context) error { return a.Save(s) }}, nil
	}
	s := a.Settings
	s.All, s.Selected, s.Profiles = r.Target == "all", nil, nil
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
	return plan{Title: a.Style.Text("save.set") + " · " + r.Target, Details: r.Names, Apply: func(context.Context) error { return a.Save(s) }}, nil
}

func doctorPlan(ctx context.Context, style presentation.Style) (plan, error) {
	tag, asset, err := selfupdate.Check(ctx, version, variant)
	if err != nil {
		return plan{}, err
	}
	if tag == "" {
		return plan{Title: style.Text("self.empty")}, nil
	}
	if asset.Name == "" {
		return plan{Title: "Doctor " + version + " · " + style.Text("self.ok")}, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return plan{}, err
	}
	return plan{Title: style.Text("self.update") + " " + version + " → " + tag, Details: []string{asset.URL, asset.Digest, exe, style.Text("self.saved") + " " + exe + ".previous. " + style.Text("self.restart")}, Apply: func(ctx context.Context) error { return asset.Apply(ctx, exe) }}, nil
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
		return plan{Title: a.Style.Text("modules.empty")}, nil
	}
	for _, u := range updates {
		notes = append(notes, u.Description())
	}
	p := plan{Title: fmt.Sprintf("%s · %d", a.Style.Text("modules.updates"), len(updates)), Details: notes}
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
	tool, err := dependency(a, name)
	if err != nil {
		return plan{}, err
	}
	return toolPlan(ctx, a, tool)
}

func dependency(a *app.App, name string) (p.Tool, error) {
	switch name {
	case "sqlite3":
		return p.Tool{Binary: name, Packages: map[string]string{"arch": "sqlite", "fedora": "sqlite"}}, nil
	case "notify-send":
		return p.Tool{Binary: name, Packages: map[string]string{"arch": "libnotify", "debian": "libnotify-bin", "fedora": "libnotify"}}, nil
	case "git", "fakeroot":
		return p.Tool{Binary: name}, nil
	case "paccache", "checkupdates", "pacman-contrib":
		if name == "pacman-contrib" {
			name = "checkupdates"
		}
		return p.Tool{Binary: name, Packages: map[string]string{"arch": "pacman-contrib"}}, nil
	}
	for _, t := range a.MissingTools() {
		if name != "" && (name == t.Binary || name == t.Packages[a.System.Distro]) {
			return t, nil
		}
	}
	return p.Tool{}, fmt.Errorf("нет недостающей зависимости %q", name)
}

func toolPlan(ctx context.Context, a *app.App, t p.Tool) (plan, error) {
	c, err := a.Manager.Find(ctx, t)
	if err != nil {
		return plan{}, err
	}
	source := a.Style.Text("install.official")
	if c.Manager == "yay" {
		source = a.Style.Text("install.aur")
	}
	cmd, err := a.Manager.Command(c)
	if err != nil {
		return plan{}, err
	}
	if a.Manager.Distro != "arch" {
		source = c.Manager
	}
	return plan{Command: cmd, Title: a.Style.Text("install.package") + " " + c.Package + " " + a.Style.Text("install.for") + " " + t.Binary, Details: []string{source}, Apply: func(ctx context.Context) error { return a.Manager.Install(ctx, c) }}, nil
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
	if files[0].Publisher != "" {
		details = append(details, "Ed25519 · "+files[0].Publisher)
	} else {
		details = append(details, a.Style.Text("git.unsigned"))
	}
	for _, f := range files {
		details = append(details, fmt.Sprintf("%s · %s · %s", f.ID, f.Version, f.Name))
	}
	return plan{Title: a.Style.Text("install.git"), Details: details, Apply: func(context.Context) error {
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
		return plan{Title: a.Style.Text("track.module") + " · " + f.ID, Details: []string{url, f.Revision, f.Version}, Apply: func(context.Context) error { return repository.Track(a.Directory, f, true) }}, nil
	}
	return plan{}, fmt.Errorf("модуль %q не найден в репозитории", names[0])
}
