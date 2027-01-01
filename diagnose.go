package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

func diagnosticsCLI(ctx context.Context, a *app.App, args []string, asJSON bool) (int, error) {
	if args[0] == "explain" {
		if len(args) != 2 {
			return 2, fmt.Errorf("%s", a.Style.Text("help.explain"))
		}
		v, err := a.Explain(args[1])
		if err != nil {
			return 2, err
		}
		if asJSON {
			return 0, json.NewEncoder(os.Stdout).Encode(v)
		}
		for _, line := range explanationLines(a, v) {
			fmt.Println(ui.Clean(line))
		}
		return 0, nil
	}
	if len(args) == 1 {
		if asJSON {
			return 0, json.NewEncoder(os.Stdout).Encode(a.Scenarios())
		}
		for _, s := range a.Scenarios() {
			fmt.Printf("%-18s %s\n", s.ID, s.Name)
		}
		return 0, nil
	}
	d, err := a.Diagnose(ctx, args[1], nil)
	if err != nil {
		return 2, err
	}
	if asJSON {
		return d.Code(), json.NewEncoder(os.Stdout).Encode(d)
	}
	fmt.Println(d.Scenario.Name)
	printReport(a, d.Report)
	for _, line := range conclusions(a, d) {
		fmt.Println(ui.Clean(line))
	}
	return d.Code(), nil
}

func explanationLines(a *app.App, v app.Explanation) []string {
	title := v.ID
	if v.Code != "" {
		title = v.Code
	}
	return []string{v.Name + " · " + title + " · " + v.Version, v.Meaning, a.Style.Text("explain.sources") + " · " + strings.Join(v.Sources, ", "), v.Advice, v.Command}
}

func conclusions(a *app.App, d app.Diagnosis) []string {
	var lines []string
	for _, h := range d.Hypotheses {
		lines = append(lines, a.Style.Text("diagnose.hypothesis")+" · "+h.Cause+". "+h.Advice+" ["+strings.Join(h.Evidence, ", ")+"]")
	}
	if len(lines) == 0 {
		lines = append(lines, a.Style.Text("diagnose.none"))
	}
	if len(d.Unavailable) > 0 {
		lines = append(lines, a.Style.Text("diagnose.gaps")+" · "+strings.Join(d.Unavailable, ", "))
	}
	return lines
}

func diagnoseUI(ctx context.Context, a *app.App) error {
	scenarios := a.Scenarios()
	var items []ui.Option
	for _, s := range scenarios {
		items = append(items, ui.Option{Text: s.Name + " · " + s.ID})
	}
	selected, err := ui.Choose(a.Style, a.Style.Text("diagnose"), nil, items, false)
	if err != nil || len(selected) == 0 {
		return err
	}
	s := scenarios[selected[0]]
	source := func(ctx context.Context, requests <-chan string, send func(ui.Frame)) {
		render := func(r app.Report) {
			frame := reportFrame(a, r, "")
			d := a.Summarize(s, r)
			for _, line := range conclusions(a, d) {
				frame.Rows = append(frame.Rows, ui.ReportLine{Text: line})
			}
			send(frame)
		}
		d, err := a.Diagnose(ctx, s.ID, func(r app.Report) { send(reportFrame(a, r, "")) })
		if err != nil {
			send(ui.Frame{Rows: []ui.ReportLine{{Text: err.Error()}}})
			return
		}
		render(d.Report)
		for {
			select {
			case <-ctx.Done():
				return
			case id, ok := <-requests:
				if !ok {
					return
				}
				if row, found := a.RunExact(ctx, id); found {
					for i, item := range d.Results {
						if item.ID == id {
							d.Results[i] = row
						}
					}
					render(d.Report)
				}
			}
		}
	}
	_, err = ui.LiveReport(ctx, a.Style, s.Name, options(a.Style.Text("back")), nil, source, nil)
	return err
}
