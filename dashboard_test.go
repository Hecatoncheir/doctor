package main

import (
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestReportDetails(t *testing.T) {
	r := app.Report{Results: []app.Item{
		{ID: "hardware.sensors", Name: "Температура", Result: p.Result{Status: "INFO", Message: "Максимум", Details: []string{"Датчик 1"}}},
		{ID: "storage.nvme", Name: "Накопители", Result: p.Result{Status: "UNKNOWN", Message: "SMART", Details: []string{"Нет доступа"}}},
		{ID: "example.custom", Name: "Модуль", Result: p.Result{Status: "INFO", Message: "Сводка", Details: []string{"Дополнительно"}}},
	}, Errors: []string{"Ошибка"}}
	lines := reportLines(r, "Сообщение", presentation.Style{})
	if len(lines) != 5 || lines[0].ID != "" || lines[4].ID != "" {
		t.Fatal(lines)
	}
	for i, item := range r.Results {
		row := lines[i+1]
		if row.ID != item.ID || row.Status != item.Status || row.Name != item.Name || row.Text != item.Message || len(row.Details) != 1 || row.Details[0] != item.Details[0] || strings.Contains(row.Text, row.Details[0]) {
			t.Fatal(row)
		}
	}
}

func TestRelatedEventsInViews(t *testing.T) {
	report := app.Report{Results: []app.Item{
		{ID: "graphics.drm", Result: p.Result{Status: "WARN", Message: "DRM × 2"}},
		{ID: "system.kernel", Result: p.Result{Status: "INFO", Message: "graphics.drm", Details: []string{"WARN · 2", "NVIDIA DRM Flip timeout × 2"}}},
	}}
	rows := reportLines(report, "", presentation.Style{})
	if len(rows) != 2 || rows[0].Status != "WARN" || rows[1].Status != "INFO" || len(rows[1].Details) != 2 {
		t.Fatal(rows)
	}
	count := 0
	send := newResults(func(item app.Item) {
		row := reading(item)
		if row.Id == "system.kernel" {
			count++
			if row.Status != "INFO" || row.Message != rows[1].Text || len(row.Details) != 2 {
				t.Fatal(row)
			}
		}
	})
	send(report)
	send(report)
	if count != 1 {
		t.Fatal(count)
	}
}
