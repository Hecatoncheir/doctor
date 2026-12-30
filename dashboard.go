package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/ui"
)

func options(items ...string) []ui.Option {
	out := make([]ui.Option, len(items))
	for i, s := range items {
		out[i].Text = s
	}
	return out
}

func settings(a *app.App) (bool, error) {
	picks, err := ui.Choose("Набор проверок", []string{"Выбор сохраняется на этом компьютере. Его можно изменить в настройках."}, options("Рекомендовано", "Все применимые проверки", "Выбрать вручную"), false)
	if err != nil || picks == nil {
		return false, err
	}
	s := app.Settings{All: picks[0] == 1}
	if picks[0] == 2 {
		var items []ui.Option
		var ids []string
		for _, e := range a.Entries {
			if a.System.Applies(e.Manifest) {
				items = append(items, ui.Option{Text: e.Name + " · " + e.ID, Checked: a.Settings.Enabled(e)})
				ids = append(ids, e.ID)
			}
		}
		if len(items) == 0 {
			return false, fmt.Errorf("нет применимых модулей")
		}
		chosen, err := ui.Choose("Выберите проверки", nil, items, true)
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

func reportLines(r app.Report, note string) []ui.ReportLine {
	var lines []ui.ReportLine
	add := func(text string) {
		lines = append(lines, ui.ReportLine{Text: text})
	}
	if note != "" {
		add(ui.Clean(note))
	}
	colors := map[string]int{"PASS": 32, "INFO": 36, "WARN": 33, "CRITICAL": 31, "FAIL": 31, "ERROR": 31}
	for _, it := range r.Results {
		text := fmt.Sprintf("\033[%dm%-9s\033[0m %-22s %s", colors[it.Status], it.Status, it.Name, ui.Clean(it.Message))
		lines = append(lines, ui.ReportLine{ID: it.ID, Text: text, Details: it.Details})
	}
	for _, err := range r.Errors {
		add("! " + ui.Clean(err))
	}
	if len(r.Recommendations) > 0 {
		add("")
		add("Рекомендовано к установке")
	}
	for _, t := range r.Recommendations {
		add("+ " + t.Binary + " · " + t.Description)
	}
	return lines
}

func dashboard(ctx context.Context, a *app.App) error {
	if a.First && len(a.Entries) > 0 {
		if ok, err := settings(a); err != nil || !ok {
			return err
		}
	}
	expanded := make(map[string]bool)
	note := ""
	for {
		r := a.Run(ctx, "")
		lines := reportLines(r, note)
		note = ""
		selected, err := ui.ChooseReport(strings.ToUpper(a.System.OS)+" / "+a.System.Arch+"   "+a.System.Distro, lines, options("Повторить диагностику", "Рекомендации и установка", "Настройки проверок", "Добавить модули из Git", "Обновление и очистка", "Выйти"), expanded)
		if err != nil || selected == nil {
			return err
		}
		switch selected[0] {
		case 1:
			err = recommend(ctx, a, r)
		case 2:
			_, err = settings(a)
		case 3:
			raw := ask("URL репозитория Git")
			if raw != "" {
				err = installGit(ctx, a, raw)
			}
		case 4:
			err = maintenanceUI(ctx, a)
			if err == nil {
				scan(ctx, a)
			}
		case 5:
			return nil
		}
		if err != nil {
			note = err.Error()
		}
	}
}
