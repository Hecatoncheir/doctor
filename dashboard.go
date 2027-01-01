package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

func options(items ...string) []ui.Option {
	out := make([]ui.Option, len(items))
	for i, s := range items {
		out[i].Text = s
	}
	return out
}

func selectChecks(a *app.App, load func()) (bool, error) {
	t := a.Style.Text
	picks, err := ui.Choose(a.Style, t("preset"), []string{t("preset.help")}, options(t("recommended"), t("all"), t("manual"), t("profiles")), false)
	if err != nil || picks == nil {
		return false, err
	}
	if picks[0] >= 2 && load != nil {
		load()
	}
	if picks[0] == 3 {
		return selectProfiles(a)
	}
	s := a.Settings
	s.Profiles = nil
	s.All, s.Selected = picks[0] == 1, nil
	if picks[0] == 2 {
		var items []ui.Option
		var ids []string
		for _, e := range a.Entries {
			if a.System.Applies(e.Manifest) {
				items = append(items, ui.Option{Text: a.Name(e) + " · " + e.ID, Checked: a.Settings.Enabled(e)})
				ids = append(ids, e.ID)
			}
		}
		if len(items) == 0 {
			return false, fmt.Errorf("%s", t("no.modules"))
		}
		chosen, err := ui.Choose(a.Style, t("choose"), nil, items, true)
		if err != nil || chosen == nil {
			return false, err
		}
		s.Selected = map[string]bool{}
		for i, id := range ids {
			s.Selected[id] = slices.Contains(chosen, i)
		}
	}
	return true, a.Save(s)
}

func reportLines(r app.Report, note string, style presentation.Style) []ui.ReportLine {
	var lines []ui.ReportLine
	add := func(text string) {
		lines = append(lines, ui.ReportLine{Text: text})
	}
	if note != "" {
		add(ui.Clean(note))
	}
	for _, it := range r.Results {
		if it.Status == app.Waiting {
			it.Message = style.Text("run.wait")
			if it.Running {
				it.Message = style.Text("run.active")
			}
		}
		lines = append(lines, ui.ReportLine{
			ID: it.ID, Group: ui.Clean(it.Group), Status: it.DisplayStatus(), Name: it.Name, Tools: it.Recommendations,
			Text: ui.Clean(it.Message), Details: it.Details, UsedPercent: it.UsedPercent, Metrics: it.Metrics,
		})
	}
	for _, err := range r.Errors {
		add("! " + ui.Clean(err))
	}
	return lines
}

func reportFrame(a *app.App, r app.Report, note string) ui.Frame {
	items := slices.Clone(r.Results)
	slices.SortStableFunc(items, func(a, b app.Item) int { return strings.Compare(a.Group, b.Group) })
	rows := reportLines(app.Report{Results: items, Errors: r.Errors}, note, a.Style)
	for i, row := range rows {
		switch row.Status {
		case "WARN", "CRITICAL", "FAIL", "ERROR", "UNKNOWN":
			code := row.ID + "/" + strings.ToLower(row.Status)
			if v, err := a.Explain(code); err == nil {
				rows[i].Details = append(slices.Clone(row.Details), v.Advice, "doctor explain "+code)
			}
		}
	}
	return ui.Frame{Rows: rows, Installer: recommendationInstaller(a, r)}
}

func dashboard(ctx context.Context, a *app.App) error {
	load := true
	loadCatalog := func(scanCtx context.Context) {
		if load {
			scan(scanCtx, a)
			load = false
		}
	}
	if a.First && variant == "doctor-minimal" {
		loadCatalog(ctx)
		if len(a.Entries) == 0 && officialDigest != "" {
			t := a.Style.Text
			choice, err := ui.Choose(a.Style, t("official.download"), []string{officialBundle(a).URL()}, options(t("official.download"), t("official.skip")), false)
			if err != nil {
				return err
			}
			if len(choice) > 0 && choice[0] == 0 {
				p, err := prepare(ctx, a, request{Action: "install", Target: "official"})
				if err != nil {
					return err
				}
				if err = p.Apply(ctx); err != nil {
					return err
				}
				scan(ctx, a)
			}
		}
	}
	if a.First && (load || len(a.Entries) > 0) {
		if ok, err := selectChecks(a, func() { loadCatalog(ctx) }); err != nil || !ok {
			return err
		}
	}
	expanded := make(map[string]bool)
	note := ""
	for {
		t := a.Style.Text
		title := strings.ToUpper(a.System.OS) + " / " + a.System.Arch + "   " + a.System.Distro
		menu := options(t("repeat"), t("install"), t("settings"), t("git"), t("maintenance"), t("monitor"), t("diagnose"), t("history"), t("journal"), t("exit"))
		menu[1].Recommendations = true
		source := func(ctx context.Context, requests <-chan string, send func(ui.Frame)) {
			loadCatalog(ctx)
			a.Dashboard(ctx, requests, func(report app.Report) {
				send(reportFrame(a, report, note))
			})
		}
		selected, err := ui.LiveReport(ctx, a.Style, title, menu, expanded, source, func(ctx context.Context) string {
			if a.Settings.Startup == "manual" {
				return ""
			}
			return cacheEstimate(ctx, a)
		})
		note = ""
		if err != nil || selected == nil {
			return err
		}
		switch selected.Action {
		case 2:
			err = settings(ctx, a)
		case 3:
			raw := ask(t("git.url"))
			if raw != "" {
				err = installGit(ctx, a, raw)
			}
		case 4:
			err = maintenanceUI(ctx, a)
			if err == nil {
				scan(ctx, a)
			}
		case 5:
			err = monitor(ctx, a, false)
		case 6:
			loadCatalog(ctx)
			err = diagnoseUI(ctx, a)
		case 7:
			err = historyUI(ctx, a)
		case 8:
			err = journal(ctx, a, false, true)
		case 9:
			return nil
		}
		if err != nil {
			note = err.Error()
		}
	}
}

func monitor(ctx context.Context, a *app.App, load bool) error {
	return ui.LiveMonitor(ctx, a.Style, monitorSource(a, load))
}

func monitorSource(a *app.App, load bool) ui.Source {
	return func(ctx context.Context, requests <-chan string, send func(ui.Frame)) {
		if load {
			scan(ctx, a)
		}
		schedule := a.Schedule(app.Report{}, time.Now())
		frame := func(r app.Report, done bool) ui.Frame {
			f := reportFrame(a, r, "")
			for i := range f.Rows {
				f.Rows[i].Interval = schedule.Interval(f.Rows[i].ID)
			}
			f.Done = done
			return f
		}
		show := func(r app.Report) { send(frame(r, false)) }
		initial := a.Stream(ctx, show)
		schedule = a.Schedule(initial, time.Now())
		send(frame(initial, true))
		for {
			select {
			case <-ctx.Done():
				return
			case req := <-requests:
				var r app.Report
				var changed bool
				if id, ok := strings.CutPrefix(req, "check:"); ok {
					r, changed = schedule.RefreshOne(ctx, time.Now(), id)
				} else {
					r, changed = schedule.RefreshProgress(ctx, time.Now(), req == "manual", show)
				}
				if changed {
					send(frame(r, true))
				} else {
					send(ui.Frame{Done: true})
				}
			}
		}
	}
}

// Для сводки используем только предварительную оценку с ограничением времени.
func cacheEstimate(ctx context.Context, a *app.App) string {
	if a.Manager.Distro != "arch" || !a.Manager.Available("paccache") {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	p, err := prepare(ctx, a, request{Action: "clean", Target: "summary"})
	if err != nil || p.Cleanup == nil {
		return ""
	}
	return p.Cleanup.Total.Volume(a.Style)
}
