package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/history"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

type historyQuery struct {
	View   string `json:"view,omitempty" jsonschema:"list, hourly, show, diff, markdown или html"`
	ID     int64  `json:"id,omitempty" jsonschema:"ID снимка"`
	Other  int64  `json:"other,omitempty" jsonschema:"Второй ID для diff"`
	Offset int    `json:"offset,omitempty" jsonschema:"Смещение при просмотре по 100 строк"`
}
type historyView struct {
	Info     history.Info      `json:"info"`
	List     []history.Entry   `json:"list,omitempty"`
	Hourly   []history.Average `json:"hourly,omitempty"`
	Rows     []history.Row     `json:"rows,omitempty"`
	Diff     []history.Change  `json:"diff,omitempty"`
	Document string            `json:"document,omitempty"`
}

func readHistory(ctx context.Context, a *app.App, q historyQuery) (historyView, error) {
	store := a.History()
	info, err := store.Info(ctx)
	v := historyView{Info: info}
	if err != nil {
		return v, err
	}
	if q.Offset < 0 {
		return v, errors.New("смещение должно быть неотрицательным")
	}
	switch q.View {
	case "", "list":
		v.List, err = store.List(ctx, q.Offset)
	case "hourly":
		v.Hourly, err = store.Averages(ctx, q.Offset)
	case "show", "diff", "markdown", "html":
		rows, e := store.Read(ctx, q.ID)
		if e != nil {
			return v, e
		}
		switch q.View {
		case "show":
			v.Rows = rows
		case "diff":
			other, e := store.Read(ctx, q.Other)
			if e != nil {
				return v, e
			}
			v.Diff = history.Diff(rows, other)
		default:
			v.Document = history.Export(rows, q.View)
		}
	default:
		return v, errors.New("укажите list, hourly, show, diff, markdown или html")
	}
	return v, err
}

func policyText(a *app.App, p history.Policy) string {
	state := "off"
	if p.Enabled {
		state = "on"
	}
	return fmt.Sprintf(a.Style.Text("history.policy"), state, p.Hours, p.Days, p.Reports, p.MiB)
}

func (v historyView) lines(a *app.App) []string {
	i := v.Info
	lines := []string{policyText(a, i.Policy), fmt.Sprintf("%d B · report %d · sample %d · hourly %d · manual %d", i.Bytes, i.Reports, i.Samples, i.Hourly, i.Manual)}
	if i.Warning != "" {
		lines = append(lines, i.Warning)
	}
	for _, r := range v.List {
		lines = append(lines, fmt.Sprintf("#%d · %s UTC · %s · %d", r.ID, r.Time, r.Kind, r.Count))
	}
	for _, r := range v.Hourly {
		lines = append(lines, fmt.Sprintf("%s UTC · %s · %s=%g × %d", r.Time, r.ID, r.Metric, r.Mean, r.Count))
	}
	for _, r := range v.Rows {
		lines = append(lines, r.ID+" · "+r.String())
	}
	for _, r := range v.Diff {
		lines = append(lines, r.ID+" · "+r.Before.String()+" → "+r.After.String())
	}
	if v.Diff != nil && len(v.Diff) == 0 {
		lines = append(lines, "Δ = 0")
	}
	return lines
}

func historySettings(a *app.App, names []string) (plan, error) {
	s := a.Settings
	p, err := s.History.Change(names)
	if err != nil {
		return plan{}, err
	}
	if p.Enabled {
		if err = history.Available(); err != nil {
			return plan{}, err
		}
	}
	s.History = p
	return plan{Title: a.Style.Text("history"), Details: []string{policyText(a, p), a.Style.Text("history.expiry")}, Apply: func(context.Context) error { return a.Save(s) }}, nil
}

func historyClean(ctx context.Context, a *app.App, ids []string) (plan, error) {
	i, apply, err := a.History().Preview(ctx, ids)
	if err != nil {
		return plan{}, err
	}
	target := fmt.Sprintf("report %d · sample %d · hourly %d", i.Reports, i.Samples, i.Hourly)
	if len(ids) > 0 {
		target = "manual #" + strings.Join(ids, ", #")
	}
	return plan{Title: a.Style.Text("history.clean"), Details: []string{target}, Apply: apply}, nil
}

func snapshotPlan(a *app.App, r request) (plan, error) {
	if len(r.Names) != 0 {
		return plan{}, errors.New("укажите один фильтр для snapshot")
	}
	if err := history.Available(); err != nil {
		return plan{}, err
	}
	return plan{Title: a.Style.Text("history.snapshot"), Details: []string{r.Target, a.History().File}, Apply: func(ctx context.Context) error {
		live, err := openApp(ctx)
		if err != nil {
			return err
		}
		defer live.Engine.Close(ctx)
		live.Settings.History.Enabled = false
		report := live.Run(ctx, r.Target)
		if len(report.Errors) > 0 {
			return errors.New(strings.Join(report.Errors, " · "))
		}
		return a.History().Save(ctx, time.Now(), history.Manual, live.HistoryRows(report.Results))
	}}, nil
}

func historyCLI(ctx context.Context, args []string, asJSON bool) error {
	dry := asJSON || slices.Contains(args, "--dry-run")
	args = slices.DeleteFunc(args, func(s string) bool { return s == "--dry-run" })
	a := baseApp()
	if err := a.Read(); err != nil {
		return err
	}
	if args[0] == "snapshot" || args[0] == "history" && len(args) > 1 && args[1] == "settings" {
		r := request{Action: "settings", Target: "history"}
		if args[0] == "snapshot" {
			r.Action, r.Target = "snapshot", ""
			if len(args) > 2 {
				return errors.New("doctor snapshot [filter]")
			}
			if len(args) == 2 {
				r.Target = args[1]
			}
		} else {
			r.Names = args[2:]
		}
		p, err := prepare(ctx, a, r)
		if err != nil {
			return err
		}
		return showPlan(ctx, p, dry, asJSON, a.Style)
	}
	q, err := historyArgs(args)
	if err != nil {
		return err
	}
	v, err := readHistory(ctx, a, q)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(v)
	}
	if v.Document != "" {
		fmt.Print(v.Document)
		return nil
	}
	for _, line := range v.lines(a) {
		fmt.Println(ui.Clean(line))
	}
	return nil
}

func historyArgs(args []string) (historyQuery, error) {
	var q historyQuery
	var err error
	switch {
	case args[0] == "history" && len(args) == 1:
	case args[0] == "history" && (args[1] == "hourly" || args[1] == "list") && len(args) <= 3:
		q.View = args[1]
		if len(args) == 3 {
			q.Offset, err = strconv.Atoi(args[2])
		}
	case args[0] == "history" && len(args) == 2:
		q.View = "show"
		q.ID, err = strconv.ParseInt(args[1], 10, 64)
	case args[0] == "diff" && len(args) == 3:
		q.View = "diff"
		q.ID, err = strconv.ParseInt(args[1], 10, 64)
		if err == nil {
			q.Other, err = strconv.ParseInt(args[2], 10, 64)
		}
	case args[0] == "export" && len(args) == 3 && (args[2] == "markdown" || args[2] == "html"):
		q.View = args[2]
		q.ID, err = strconv.ParseInt(args[1], 10, 64)
	default:
		err = errors.New("doctor history [ID|list|hourly] · doctor diff ID ID · doctor export ID markdown|html")
	}
	return q, err
}

func historyUI(ctx context.Context, a *app.App) error {
	t := a.Style.Text
	keys := []string{"list", "hourly", "show", "diff", "markdown", "html", "snapshot", "settings", "clean"}
	var labels []string
	for _, key := range keys {
		labels = append(labels, t("history."+key))
	}
	for {
		i, err := a.History().Info(ctx)
		if err != nil {
			return err
		}
		picked, err := ui.Choose(a.Style, t("history"), historyView{Info: i}.lines(a), options(append(labels, t("back"))...), false)
		if err != nil || len(picked) == 0 || picked[0] == len(keys) {
			return err
		}
		key := keys[picked[0]]
		switch key {
		case "snapshot", "settings", "clean":
			r := request{Action: key, Target: "history"}
			switch key {
			case "snapshot":
				r.Target = ask(t("history.filter"))
			case "settings":
				r.Names = strings.Fields(ask(t("history.input")))
			case "clean":
				ids := ask(t("history.ids"))
				if ids == "" {
					continue
				}
				if ids != "auto" {
					r.Names = strings.Fields(ids)
				}
			}
			p, err := prepare(ctx, a, r)
			if err != nil {
				return err
			}
			if err = showPlan(ctx, p, false, false, a.Style); err != nil {
				return err
			}
		default:
			if err = historyBrowse(ctx, a, key); err != nil {
				return err
			}
		}
	}
}

func historyBrowse(ctx context.Context, a *app.App, key string) error {
	t := a.Style.Text
	q := historyQuery{View: key}
	if key != "list" && key != "hourly" {
		id, err := strconv.ParseInt(ask("ID"), 10, 64)
		if err != nil {
			return err
		}
		q.ID = id
	}
	if key == "diff" {
		id, err := strconv.ParseInt(ask("ID 2"), 10, 64)
		if err != nil {
			return err
		}
		q.Other = id
	}
	for {
		v, err := readHistory(ctx, a, q)
		if err != nil {
			return err
		}
		if v.Document != "" {
			name := "doctor-" + strconv.FormatInt(q.ID, 10) + "." + map[string]string{"html": "html", "markdown": "md"}[key]
			path := filepath.Join(filepath.Dir(a.Config), name)
			if !confirm(path + " · " + t("yesno")) {
				return nil
			}
			return writeExport(path, v.Document)
		}
		lines := v.lines(a)
		if len(v.List)+len(v.Hourly) == 100 {
			lines = append(lines, t("history.next"))
		}
		picked, err := ui.Choose(a.Style, t("history."+key), nil, options(lines...), false)
		if err != nil || len(picked) == 0 {
			return err
		}
		if lines[picked[0]] == t("history.next") {
			q.Offset += 100
			continue
		}
		if n := picked[0] - len((historyView{Info: v.Info}).lines(a)); n >= 0 && n < len(v.List) {
			q = historyQuery{View: "show", ID: v.List[n].ID}
			continue
		}
		return nil
	}
}

func writeExport(path, data string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.WriteString(data)
	return errors.Join(writeErr, f.Close())
}
