package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/packages"
	"github.com/Hecatoncheir/doctor/internal/ui"
	"github.com/Hecatoncheir/doctor/internal/wasm"
)

const help = `Doctor · диагностика компьютера

  doctor                         Открыть терминальный интерфейс
  doctor settings                Выбрать набор проверок
  doctor list [--json]           Показать обнаруженные модули
  doctor check [цель] [--json]   Проверить активный набор, группу или ID
  doctor all                     Выполнить все применимые проверки
  doctor storage                 Проверить накопители
  doctor recommendations         Показать и выбрать недостающие программы
  doctor install <программа>     Найти и предложить зависимость
  doctor install <URL>           Установить модули из Git

  doctor track <URL> <ID>        Связать старую установку WASM с источником
  doctor version                 Версия и вариант программы
  doctor mcp                     Сервер MCP через stdio
  doctor updates [цель]          Проверить system, managers, self, modules, flatpak или flatpak-system
  doctor update [цель] [ID]      Показать план и запросить подтверждение
  doctor self-update [--check]   Обновить сам Doctor или проверить версию
  doctor clean [цель] [имена]    summary (по умолчанию), cache, yay, orphans, flatpak или flatpak-system
  --dry-run или --json           Только просмотр для update и clean

DOCTOR_CHECKS задаёт единственный внешний каталог модулей.`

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
	return &app.App{System: system, Manager: packages.New(system.Distro)}
}

func openApp(ctx context.Context) (*app.App, error) {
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
	scan(ctx, a)
	return a, nil
}

func scan(ctx context.Context, a *app.App) {
	dir := filepath.Dir(a.Config)
	a.Entries = nil
	a.Errors = []string{}
	a.Scan(ctx, bundled, "", true)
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
	if len(args) > 0 && (args[0] == "--help" || args[0] == "help" || args[0] == "-h") {
		fmt.Println(help)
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
	case "track":
		if len(args) != 3 {
			return 2, fmt.Errorf("укажите URL и ID")
		}
		a, err := openApp(ctx)
		if err != nil {
			return 2, err
		}
		defer a.Engine.Close(ctx)
		p, err := trackPlan(ctx, a, args[1], args[2:])
		if err != nil {
			return 2, err
		}
		return 0, showPlan(ctx, p, asJSON, asJSON)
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
	case "updates", "update", "self-update", "clean":
		return 0, maintenanceCLI(ctx, args, asJSON)
	}
	if len(args) > 2 || (len(args) == 2 && args[0] != "install" && args[0] != "check") {
		return 2, fmt.Errorf("проверьте аргументы с помощью doctor --help")
	}
	if asJSON && slices.Contains([]string{"install", "tui", "settings"}, args[0]) {
		return 2, fmt.Errorf("эта команда не поддерживает --json")
	}
	a, err := openApp(ctx)
	if err != nil {
		return 2, err
	}
	defer a.Engine.Close(ctx)
	switch args[0] {
	case "tui":
		return 0, dashboard(ctx, a)
	case "settings":
		_, err := settings(a)
		return 0, err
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
			printReport(r)
			return r.Code(), nil
		}
		if err := recommend(ctx, a, r); err != nil {
			return 2, err
		}
		printReport(a.Run(ctx, ""))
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
	printReport(r)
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
		fmt.Printf("%s %-24s %s · %s · %s\n", mark, it.ID, it.Name, it.Version, ui.Clean(it.Source))
	}
	for _, err := range a.Errors {
		fmt.Fprintln(os.Stderr, ui.Clean(err))
	}
	if len(rows) == 0 {
		fmt.Println("Нет модулей. Добавьте .wasm в", a.Directory)
	}
	return code, nil
}

func printReport(r app.Report) {
	for _, it := range r.Results {
		fmt.Printf("%-9s %-22s %s\n", it.Status, it.ID, ui.Clean(it.Message))
		for _, line := range it.Details {
			fmt.Println("  ", ui.Clean(line))
		}
	}
	if len(r.Recommendations) > 0 {
		fmt.Println("\nРекомендовано к установке")
		for _, t := range r.Recommendations {
			fmt.Printf("  %s · %s  (doctor install %s)\n", t.Binary, t.Description, t.Binary)
		}
	}
	for _, err := range r.Errors {
		fmt.Fprintln(os.Stderr, ui.Clean(err))
	}
}
