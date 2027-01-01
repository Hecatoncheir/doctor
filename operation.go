package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/maintenance"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

func journalDir(a *app.App) string { return filepath.Join(filepath.Dir(a.Config), "actions") }

func journal(ctx context.Context, a *app.App, asJSON, interactive bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	events, err := maintenance.Journal(journalDir(a))
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(events)
	}
	lines := []string{}
	for _, e := range events {
		lines = append(lines, ui.Clean(fmt.Sprintf("%s · %s %s · %s", e.Time.Local().Format("2006-01-02 15:04:05"), e.Kind, e.Target, e.Status)))
	}
	if len(lines) == 0 {
		lines = append(lines, "—")
	}
	if interactive {
		_, err = ui.Choose(a.Style, a.Style.Text("journal"), nil, options(lines...), false)
		return err
	}
	fmt.Println(strings.Join(lines, "\n"))
	return nil
}

func prepare(ctx context.Context, a *app.App, r request) (plan, error) {
	p, err := buildPlan(ctx, a, r)
	if err != nil {
		return plan{}, err
	}
	return describe(a, r, p), nil
}

func describe(a *app.App, r request, p plan) plan {
	op := maintenance.Operation{Kind: maintenance.Kind(r.Action), Target: r.Target, Preview: true, Rights: "user", Risk: "low"}
	switch op.Kind {
	case "pacnew":
		op.Risk = "high"
		op.Rights = "sudo"
		op.Rollback = p.Rollback
	case maintenance.Install:
		if strings.Contains(r.Target, "://") {
			op.Target = "git"
		} else if r.Target != "official" {
			op.Rights = "manager"
		}
		op.Risk = "medium"
	case "track":
		op.Target = "git"
	case "snapshot":
		op.Target = "history"
	case "inspect":
		op.Rights = "sudo"
	case maintenance.Settings, maintenance.Fix, maintenance.Optimize:
		if r.Target == "background" {
			op.Risk = "medium"
		} else if !a.First {
			op.Rollback = "doctor rollback settings"
		}
	case maintenance.Rollback:
		op.Risk = "medium"
		if r.Target == "settings" {
			op.Rollback = "doctor rollback settings"
		}
	case maintenance.Update, maintenance.Clean:
		if r.Target == "modules" {
			op.Rollback = "doctor rollback modules <ID>"
		}
		op.Risk = "medium"
		if r.Target == "orphans" || r.Target == "history" || r.Target == "system" || r.Target == "managers" {
			op.Risk = "high"
		}
	}
	if len(p.Command) > 0 {
		switch p.Command[0] {
		case "sudo":
			op.Rights = "sudo"
		case "yay":
			op.Rights = "manager"
		}
	}
	if r.Target == "flatpak-system" {
		op.Rights = "manager"
	}
	if p.Apply == nil {
		op.Rollback = ""
		op.Rights = "user"
		op.Risk = "none"
	}
	p.Operation = op
	if a.Config == "" || p.Kind == "inspect" {
		return p
	}
	return p.WithJournal(journalDir(a))
}

func configPlan(a *app.App, r request) (plan, error) {
	if len(r.Names) != 0 {
		return plan{}, errors.New("для этой операции не нужны дополнительные аргументы")
	}
	next := a.Settings
	title := "maintenance." + r.Action
	switch {
	case r.Action == "fix" && r.Target == "appearance":
		if next.Theme != "" && next.Theme != a.Style.Theme.ID {
			next.Theme = a.Style.Theme.ID
		}
		if next.Language != "" && next.Language != a.Style.Language.ID {
			next.Language = a.Style.Language.ID
		}
	case r.Action == "optimize" && r.Target == "startup":
		if next.StartupMode() != "all" {
			return plan{}, errors.New("оптимизация предусмотрена только для режима all")
		}
		next.Startup = "quick"
		next.Auto = nil
	case r.Action == "rollback" && r.Target == "settings":
		var err error
		next, err = a.Backup()
		if err != nil {
			return plan{}, err
		}
		title = "maintenance.restore"
	default:
		return plan{}, errors.New("поддерживаются fix appearance, optimize startup и rollback settings")
	}
	old, _ := json.Marshal(a.Settings)
	data, _ := json.Marshal(next)
	if slices.Equal(old, data) {
		return plan{}, errors.New("изменения не требуются")
	}
	return plan{Title: a.Style.Text(title), Details: []string{a.Config, string(old), "→ " + string(data)}, Apply: func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.Action == "rollback" {
			saved, err := a.Backup()
			if err != nil {
				return err
			}
			current, _ := json.Marshal(saved)
			if !slices.Equal(current, data) {
				return errors.New("резервная копия изменилась, повторите просмотр")
			}
		}
		return a.Save(next)
	}}, nil
}

// Предложение исправления определяется состоянием системы, а не ответом WASM.
func configOptions(a *app.App) []request {
	var out []request
	for _, r := range []request{{Action: "fix", Target: "appearance"}, {Action: "optimize", Target: "startup"}, {Action: "rollback", Target: "settings"}} {
		if _, err := configPlan(a, r); err == nil {
			out = append(out, r)
		}
	}
	return out
}
