package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/desktop"
	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/packages"
	"github.com/Hecatoncheir/doctor/internal/ui"
	"github.com/Hecatoncheir/doctor/internal/wasm"
)

func printHelp() {
	t := baseApp().Style.Text
	for _, key := range []string{"title", "", "tui", "settings", "monitor", "profiles", "list", "check", "diagnose", "explain", "history", "journal", "fix", "background", "all", "storage", "recommendations", "install", "git", "official", "", "track", "rollback", "inspect", "version", "mcp", "service", "desktop", "updates", "update", "self", "clean", "pacnew", "dry", "", "directory"} {
		if key == "" {
			fmt.Println()
			continue
		}
		fmt.Println(t("help." + key))
	}
}

func main() {
	code, err := run(context.Background(), os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Doctor ·", ui.Clean(err.Error()))
		code = 2
	}
	os.Exit(code)
}

func baseApp() *app.App {
	system := host.Detect()
	a := &app.App{System: system, Manager: packages.New(system.Distro)}
	if dir, err := os.UserConfigDir(); err == nil {
		a.Config = filepath.Join(dir, "doctor", "config.json")
		_ = a.Read()
	}
	return a
}

func openApp(ctx context.Context) (*app.App, error) {
	a, err := newApp(ctx)
	if err == nil {
		scan(ctx, a)
	}
	return a, err
}

func newApp(ctx context.Context) (*app.App, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	engine, err := wasm.New(ctx)
	if err != nil {
		return nil, err
	}
	system := host.Detect()
	a := &app.App{
		Catalog:   &catalog.Catalog{Engine: engine, Errors: []string{}},
		System:    system,
		Manager:   packages.New(system.Distro),
		Config:    filepath.Join(dir, "doctor", "config.json"),
		Directory: os.Getenv("DOCTOR_CHECKS"),
	}
	if err := a.Read(); err != nil {
		engine.Close(ctx)
		return nil, err
	}
	return a, nil
}

func scan(ctx context.Context, a *app.App) {
	dir := filepath.Dir(a.Config)
	a.Entries = nil
	a.Errors = []string{}
	a.Scan(ctx, bundled, "", true)
	loadOfficial(ctx, a)
	if os.Getenv("DOCTOR_CHECKS") == "" {
		a.Directory = filepath.Join(dir, "checks")
		if exe, err := os.Executable(); err == nil {
			adjacent := filepath.Join(filepath.Dir(exe), "checks")
			if adjacent != a.Directory {
				a.Catalog.Directory(ctx, adjacent)
			}
		}
	}
	a.Catalog.Directory(ctx, a.Directory)
}

func run(ctx context.Context, args []string) (int, error) {
	if len(args) > 0 && args[0] == "__pacnew" {
		return 0, pacnewHelper(ctx, args[1:])
	}
	if len(args) > 0 && (args[0] == "--help" || args[0] == "help" || args[0] == "-h") {
		printHelp()
		return 0, nil
	}
	asJSON := slices.Contains(args, "--json")
	args = slices.DeleteFunc(args, func(s string) bool { return s == "--json" })
	if len(args) == 0 {
		if asJSON {
			args = []string{"check"}
		} else {
			args = []string{"tui"}
		}
	}
	switch args[0] {
	case "pacnew":
		if len(args) > 1 && args[1] == "diff" {
			return 0, pacnewDiff(args[2:], asJSON)
		}
		return 0, maintenanceCLI(ctx, args, asJSON)
	case "background":
		return 0, backgroundCLI(ctx, args, asJSON)
	case "journal":
		if len(args) != 1 {
			return 2, fmt.Errorf("doctor journal [--json]")
		}
		return 0, journal(ctx, baseApp(), asJSON, false)
	case "history", "snapshot", "diff", "export":
		return 0, historyCLI(ctx, args, asJSON)
	case "track":
		if len(args) != 3 {
			return 2, fmt.Errorf("укажите URL и ID")
		}
		a, err := openApp(ctx)
		if err != nil {
			return 2, err
		}
		defer a.Engine.Close(ctx)
		p, err := prepare(ctx, a, request{"track", args[1], args[2:]})
		if err != nil {
			return 2, err
		}
		return 0, showPlan(ctx, p, asJSON, asJSON, a.Style)
	case "desktop":
		if len(args) == 2 && args[1] == "--stdio" && !asJSON {
			return 0, desktop.ServeStdio(ctx, os.Stdin, os.Stdout, desktopCheck, desktopAppearance)
		}
		if len(args) != 1 || asJSON {
			return 2, fmt.Errorf("doctor desktop")
		}
		return 0, desktop.Serve(ctx, os.Stdin, os.Stdout, desktopCheck, desktopAppearance)
	case "service":
		if len(args) != 1 || asJSON {
			return 2, fmt.Errorf("doctor service")
		}
		return 0, serveLocal(ctx)
	case "mcp":
		if len(args) != 1 || asJSON {
			return 2, fmt.Errorf("используйте doctor mcp")
		}
		return 0, serveMCP(ctx)
	case "version", "--version":
		if asJSON {
			return 0, json.NewEncoder(os.Stdout).Encode(map[string]string{"version": version, "variant": variant})
		}
		fmt.Println(variant, version)
		return 0, nil
	case "fix", "optimize", "updates", "update", "self-update", "clean", "rollback", "inspect":
		return 0, maintenanceCLI(ctx, args, asJSON)
	}
	if len(args) >= 2 && args[0] == "install" && args[1] == "official" {
		a := baseApp()
		a.Catalog = &catalog.Catalog{}
		p, err := prepare(ctx, a, request{"install", "official", args[2:]})
		if err != nil {
			return 2, err
		}
		return 0, showPlan(ctx, p, asJSON, asJSON, a.Style)
	}
	if len(args) > 2 || (len(args) == 2 && !slices.Contains([]string{"install", "check", "diagnose", "explain"}, args[0])) {
		return 2, fmt.Errorf("проверьте аргументы с помощью doctor --help")
	}
	if asJSON && slices.Contains([]string{"install", "tui", "settings", "monitor"}, args[0]) {
		return 2, fmt.Errorf("эта команда не поддерживает --json")
	}
	a, err := newApp(ctx)
	if err != nil {
		return 2, err
	}
	defer a.Engine.Close(ctx)
	switch args[0] {
	case "tui":
		return 0, dashboard(ctx, a)
	case "monitor":
		return 0, monitor(ctx, a, true)
	}
	scan(ctx, a)
	switch args[0] {
	case "diagnose", "explain":
		return diagnosticsCLI(ctx, a, args, asJSON)
	case "settings":
		return 0, settings(ctx, a)
	case "profiles":
		profiles := a.Profiles()
		if asJSON {
			return 0, json.NewEncoder(os.Stdout).Encode(profiles)
		}
		for _, v := range profiles {
			fmt.Printf("%-18s %s · %d\n", v.ID, v.Name, len(v.Checks))
		}
		return 0, nil
	case "list":
		return list(a, asJSON)
	case "install":
		if len(args) != 2 {
			return 2, fmt.Errorf("укажите программу или URL Git")
		}
		return 0, install(ctx, a, args[1])
	case "recommendations":
		r := a.Run(ctx, "")
		if asJSON {
			return r.Code(), json.NewEncoder(os.Stdout).Encode(r)
		}
		if !ui.Interactive() || len(r.Recommendations) == 0 {
			printReport(a, r)
			return r.Code(), nil
		}
		ids, err := recommendationInstaller(a, r)(ctx, "", nil)
		if err != nil {
			return 2, err
		}
		schedule := a.Schedule(r, time.Now())
		for _, id := range ids {
			r, _ = schedule.RefreshOne(ctx, time.Now(), id)
		}
		printReport(a, r)
		return 0, nil
	}
	filter := args[0]
	if filter == "check" {
		filter = ""
		if len(args) == 2 {
			filter = args[1]
		}
	}
	r := a.Run(ctx, filter)
	if asJSON {
		return r.Code(), json.NewEncoder(os.Stdout).Encode(r)
	}
	printReport(a, r)
	return r.Code(), nil
}

type row struct {
	catalog.Entry
	Enabled    bool `json:"enabled"`
	Applicable bool `json:"applicable"`
}

func listRows(a *app.App) []row {
	rows := []row{}
	for _, e := range a.Entries {
		rows = append(rows, row{e, a.Settings.Enabled(e), a.System.Applies(e.Manifest)})
	}
	return rows
}
func list(a *app.App, asJSON bool) (int, error) {
	rows := listRows(a)
	code := 0
	if len(a.Errors) > 0 {
		code = 2
	}
	if asJSON {
		return code, json.NewEncoder(os.Stdout).Encode(map[string]any{"modules": rows, "errors": a.Errors})
	}
	for _, it := range rows {
		mark := "✓"
		if !it.Applicable {
			mark = "–"
		} else if !it.Enabled {
			mark = "○"
		}
		fmt.Printf("%s %-24s %s · %s · %s\n", mark, it.ID, a.Name(it.Entry), it.Version, ui.Clean(it.Source))
	}
	for _, err := range a.Errors {
		fmt.Fprintln(os.Stderr, ui.Clean(err))
	}
	if len(rows) == 0 {
		fmt.Println(a.Style.Text("list.empty"), a.Directory)
	}
	return code, nil
}

func printReport(a *app.App, r app.Report) {
	for _, it := range r.Results {
		fmt.Printf("%-9s %-22s %s\n", it.Status, it.ID, ui.Clean(it.Message))
		if it.Status == "WARN" || it.Status == "FAIL" || it.Status == "CRITICAL" || it.Status == "UNKNOWN" || it.Status == "ERROR" {
			fmt.Println("   doctor explain " + it.Code())
		}
		for _, v := range it.Metrics {
			fmt.Printf("   %s %.2f %s\n", v.Label, v.Value, v.Unit)
		}
		for _, line := range it.Details {
			fmt.Println("  ", ui.Clean(line))
		}
	}
	if len(r.Recommendations) > 0 {
		fmt.Println("\n" + a.Style.Text("suggested"))
		for _, t := range r.Recommendations {
			fmt.Printf("  %s · %s  (doctor install %s)\n", t.Binary, t.Description, t.Binary)
		}
	}
	for _, err := range r.Errors {
		fmt.Fprintln(os.Stderr, ui.Clean(err))
	}
}
