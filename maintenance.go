package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	"github.com/Hecatoncheir/doctor/internal/repository"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

func showPlan(ctx context.Context, p plan, preview, asJSON bool, style presentation.Style) error {
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(p)
	}
	fmt.Println(ui.Clean(p.Title))
	if p.Kind != "" {
		fmt.Printf("  %s %s · %s %s · %s %s\n", p.Kind, ui.Clean(p.Target), style.Text("operation.risk"), style.Text("risk."+p.Risk), style.Text("operation.rights"), style.Text("rights."+p.Rights))
		if p.Rollback != "" {
			fmt.Println("  ↶ " + p.Rollback)
		}
	}
	for _, line := range p.DisplayDetails() {
		fmt.Println("  " + ui.Clean(line))
	}
	if len(p.Command) > 0 {
		fmt.Println("  " + ui.Clean(strings.Join(p.Command, " ")))
	}
	if preview || p.Apply == nil {
		return nil
	}
	if !confirm(style.Text("confirm") + " " + style.Text("yesno")) {
		return fmt.Errorf("%s", style.Text("cancel"))
	}
	stop := func() {}
	if p.Rights == "user" && len(p.Command) == 0 {
		stop = ui.Progress(p.Title)
	}
	err := p.Apply(ctx)
	stop()
	if err != nil {
		return err
	}
	if p.Result != nil {
		fmt.Println(p.Result.Status, ui.Clean(p.Result.Message))
		for _, detail := range p.Result.Details {
			fmt.Println("  " + ui.Clean(detail))
		}
	}
	fmt.Println(style.Text("done"))
	return nil
}

func maintenanceCLI(ctx context.Context, args []string, asJSON bool) error {
	preview := asJSON || args[0] == "updates" || slices.Contains(args, "--check") || slices.Contains(args, "--dry-run")
	args = slices.DeleteFunc(args, func(s string) bool { return s == "--check" || s == "--dry-run" })
	if args[0] == "self-update" {
		if len(args) != 1 {
			return fmt.Errorf("используйте doctor self-update [--check]")
		}
		args = []string{"update", "self"}
	}
	if args[0] == "updates" {
		args[0] = "update"
	}
	if len(args) == 1 {
		if args[0] == "clean" {
			args = append(args, "summary")
			preview = true
		} else {
			args = append(args, "system")
		}
	}
	r := request{args[0], args[1], args[2:]}
	// Системным операциям не требуется загружать сторонние WASM.
	a := baseApp()
	if r.Action == "inspect" || (r.Action == "update" || r.Action == "rollback") && r.Target == "modules" {
		var err error
		a, err = openApp(ctx)
		if err != nil {
			return err
		}
		defer a.Engine.Close(ctx)
	}
	stop := ui.Progress(a.Style.Text("maintenance"))
	p, err := prepare(ctx, a, r)
	stop()
	if err != nil {
		return err
	}
	return showPlan(ctx, p, preview, asJSON, a.Style)
}

func maintenanceUI(ctx context.Context, a *app.App) error {
	t := a.Style.Text
	labels := []string{"Doctor"}
	for _, k := range []string{"modules", "system", "managers", "flatpak", "flatpak-system", "cache", "yay", "orphans", "user", "shared"} {
		labels = append(labels, t("maintenance."+k))
	}
	targets := []string{"self", "modules", "system", "managers", "flatpak", "flatpak-system", "cache", "yay", "orphans", "flatpak", "flatpak-system"}
	officialIndex := -1
	if variant == "doctor-minimal" && officialDigest != "" {
		officialIndex = len(labels)
		labels = append(labels, t("official.download"))
	}
	inspectIndex := -1
	sources := inspectable(a)
	if len(sources) > 0 {
		inspectIndex = len(labels)
		labels = append(labels, t("maintenance.inspect"))
	}
	if a.System.OS == "linux" {
		targets = append(targets, "dev", "shaders")
		labels = append(labels, t("cache.dev"), t("cache.shaders"))
	}
	extra := configOptions(a)
	extraStart := len(labels)
	for _, r := range extra {
		p, _ := configPlan(a, r)
		labels = append(labels, p.Title)
	}
	backups := repository.Backups(a.Directory, a.Catalog)
	if len(backups) > 0 {
		labels = append(labels, t("maintenance.rollback"))
	}
	lines := []string{t("maintenance.help")}
	if a.Manager.Distro == "arch" && a.Manager.Available("paccache") {
		stop := ui.Progress(t("maintenance"))
		summary, err := prepare(ctx, a, request{Action: "clean", Target: "summary"})
		stop()
		if err != nil {
			lines = append(lines, t("maintenance.error")+" · "+ui.Clean(err.Error()))
		} else {
			lines = append(lines, summary.Title)
			lines = append(lines, summary.Details...)
		}
	}
	choice, err := ui.Choose(a.Style, t("maintenance"), lines, options(labels...), false)
	if err != nil || len(choice) == 0 {
		return err
	}
	i := choice[0]
	var r request
	if i >= extraStart && i < extraStart+len(extra) {
		r = extra[i-extraStart]
	} else if i == officialIndex {
		r = request{Action: "install", Target: "official"}
	} else if i == inspectIndex {
		ids, err := ui.Choose(a.Style, t("maintenance.inspect"), nil, options(sources...), false)
		if err != nil || len(ids) == 0 {
			return err
		}
		r = request{Action: "inspect", Target: sources[ids[0]]}
	} else if i >= len(targets) {
		ids, err := ui.Choose(a.Style, t("maintenance.rollback"), nil, options(backups...), false)
		if err != nil || len(ids) == 0 {
			return err
		}
		r = request{Action: "rollback", Target: "modules", Names: []string{backups[ids[0]]}}
	} else {
		r = request{Action: "update", Target: targets[i]}
		if i >= 6 {
			r.Action = "clean"
		}
	}
	stop := ui.Progress(a.Style.Text("maintenance"))
	p, err := prepare(ctx, a, r)
	stop()
	if err != nil {
		return err
	}
	if (r.Target == "orphans" || r.Target == "dev" || r.Target == "shaders") && len(p.Details) > 0 {
		ids, err := ui.Choose(a.Style, t("maintenance.select"), nil, options(p.DisplayDetails()...), true)
		if err != nil || len(ids) == 0 {
			return err
		}
		for _, id := range ids {
			name, _, _ := strings.Cut(p.Details[id], " · ")
			r.Names = append(r.Names, name)
		}
		p, err = prepare(ctx, a, r)
		if err != nil {
			return err
		}
	}
	if err = showPlan(ctx, p, false, false, a.Style); err != nil {
		return err
	}
	ask(t("maintenance.back"))
	return nil
}
