package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/background"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

func timerPlan(ctx context.Context, a *app.App, names []string) (plan, error) {
	if len(names) != 1 || names[0] != "on" && names[0] != "off" {
		return plan{}, errors.New("укажите on или off")
	}
	details, apply, err := background.New(a.Config).Plan(ctx, names[0] == "on")
	if err != nil {
		return plan{}, err
	}
	return plan{Title: a.Style.Text("background") + " · " + a.Style.Text("background."+names[0]), Details: append([]string{a.Style.Text("background.help")}, details...), Apply: apply}, nil
}

func backgroundCLI(ctx context.Context, args []string, asJSON bool) error {
	a := baseApp()
	timer := background.New(a.Config)
	if len(args) == 1 || len(args) == 2 && args[1] == "status" {
		state := timer.Status(ctx)
		if asJSON {
			return json.NewEncoder(os.Stdout).Encode(state)
		}
		fmt.Printf("%s · %t · systemd %t\n", a.Style.Text("background"), state["active"], state["supported"])
		return nil
	}
	if len(args) == 2 && args[1] == "run" {
		if !timer.Status(ctx)["active"] {
			return errors.New("таймер выключен")
		}
		return backgroundRun(ctx, timer, asJSON)
	}
	if len(args) > 3 || len(args) == 3 && args[2] != "--dry-run" {
		return errors.New("doctor background [status|on|off|run]")
	}
	p, err := prepare(ctx, a, request{"settings", "background", args[1:2]})
	if err != nil {
		return err
	}
	return showPlan(ctx, p, asJSON || len(args) == 3, asJSON, a.Style)
}

func backgroundRun(ctx context.Context, timer background.Timer, asJSON bool) error {
	a, err := openApp(ctx)
	if err != nil {
		return err
	}
	defer a.Engine.Close(ctx)
	selected := map[string]bool{}
	for _, e := range a.Entries {
		selected[e.ID] = false
	}
	for _, e := range a.StartupEntries() {
		allowed := e.Execution == nil || !e.Execution.Network
		selected[e.ID] = allowed && a.Settings.Automatic(e) && e.Monitoring != nil && e.Monitoring.Supported
	}
	a.Settings.Selected = selected
	report := a.Stream(ctx, nil)
	if len(report.Errors) > 0 {
		return errors.New(strings.Join(report.Errors, " · "))
	}
	changes, err := timer.Record(a.HistoryRows(report.Results))
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(changes)
	}
	fmt.Printf("Doctor · %d · Δ %d\n", len(report.Results), len(changes))
	for _, line := range changes {
		fmt.Println(ui.Clean(line))
	}
	if err := background.Notify(ctx, changes); err != nil {
		fmt.Fprintln(os.Stderr, "notify-send ·", err)
	}
	return nil
}

func chooseBackground(ctx context.Context, a *app.App) error {
	target := "on"
	if background.New(a.Config).Installed() {
		target = "off"
	}
	p, err := prepare(ctx, a, request{"settings", "background", []string{target}})
	if err != nil {
		return err
	}
	return showPlan(ctx, p, false, false, a.Style)
}
