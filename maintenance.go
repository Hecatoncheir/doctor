package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/packages"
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

type maintenanceOption struct {
	label string
	request
}

func maintenanceOptions(a *app.App, sources, backups []string) []maintenanceOption {
	t := a.Style.Text
	var items []maintenanceOption
	add := func(label, action, target string) {
		items = append(items, maintenanceOption{label, request{Action: action, Target: target}})
	}
	add("Doctor", "update", "self")
	add(t("maintenance.modules"), "update", "modules")
	manager := packages.For(a.Manager.Distro)
	if a.Manager.Distro == "arch" || manager.Name != "" && a.Manager.Available(manager.Name) {
		title := t("maintenance.system")
		if manager.Name != "" {
			title = t("portable.update") + " · " + manager.Name
		}
		add(title, "update", "system")
		add(t("maintenance.managers"), "update", "managers")
	}
	if a.Manager.Available("flatpak") {
		add(t("maintenance.flatpak"), "update", "flatpak")
		add(t("maintenance.flatpak-system"), "update", "flatpak-system")
		add(t("maintenance.user"), "clean", "flatpak")
		add(t("maintenance.shared"), "clean", "flatpak-system")
	}
	if a.Manager.Distro == "arch" {
		add(t("pacnew.merge"), "pacnew", "merge")
		add(t("pacnew.rollback"), "pacnew", "rollback")
		for _, id := range []string{"cache", "yay", "orphans"} {
			add(t("maintenance."+id), "clean", id)
		}
	}
	if a.System.OS == "linux" {
		add(t("cache.dev"), "clean", "dev")
		add(t("cache.shaders"), "clean", "shaders")
	}
	if variant == "doctor-minimal" && officialDigest != "" {
		add(t("official.download"), "install", "official")
	}
	if len(sources) > 0 {
		add(t("maintenance.inspect"), "inspect", "")
	}
	for _, r := range configOptions(a) {
		p, err := configPlan(a, r)
		if err == nil {
			add(p.Title, r.Action, r.Target)
		}
	}
	if len(backups) > 0 {
		add(t("maintenance.rollback"), "rollback", "modules")
	}
	return items
}

func maintenanceUI(ctx context.Context, a *app.App) error {
	t := a.Style.Text
	sources := inspectable(a)
	backups := repository.Backups(a.Directory, a.Catalog)
	items := maintenanceOptions(a, sources, backups)
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.label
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
	r := items[choice[0]].request
	if r.Action == "pacnew" {
		r, err = pacnewMenu(a, r)
		if err != nil {
			return err
		}
	} else if r.Action == "inspect" {
		ids, err := ui.Choose(a.Style, t("maintenance.inspect"), nil, options(sources...), false)
		if err != nil || len(ids) == 0 {
			return err
		}
		r = request{Action: "inspect", Target: sources[ids[0]]}
	} else if r.Action == "rollback" && r.Target == "modules" {
		ids, err := ui.Choose(a.Style, t("maintenance.rollback"), nil, options(backups...), false)
		if err != nil || len(ids) == 0 {
			return err
		}
		r = request{Action: "rollback", Target: "modules", Names: []string{backups[ids[0]]}}
	}
	stop := ui.Progress(a.Style.Text("maintenance"))
	p, err := prepare(ctx, a, r)
	stop()
	if err != nil {
		return err
	}
	if (r.Target == "orphans" || r.Target == "dev" || r.Target == "shaders") && len(p.Details) > 0 {
		choices := p.Choices
		if r.Target == "orphans" {
			choices = p.DisplayDetails()
		}
		ids, err := ui.Choose(a.Style, t("maintenance.select"), nil, options(choices...), true)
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
