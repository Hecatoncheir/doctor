package main

import (
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/ui"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestReportSensorSection(t *testing.T) {
	r := app.Report{Results: []app.Item{
		{ID: "hardware.sensors", Name: "Температура", Result: p.Result{Status: "INFO", Message: "Максимум", Details: []string{"Датчик 1"}}},
		{ID: "storage.nvme", Name: "Накопители", Result: p.Result{Status: "UNKNOWN", Message: "SMART", Details: []string{"Нет доступа"}}},
	}}
	section := ui.Section{}
	lines := reportLines(r, "Сообщение", &section)
	summary := strings.Join(lines, "\n")
	if section.Row != 1 || !strings.Contains(lines[section.Row], "Максимум") || strings.Contains(summary, "Датчик 1") || !strings.Contains(summary, "Нет доступа") {
		t.Fatal(lines)
	}
	section.Expanded = true
	r.Results[0].Details = []string{"Новое показание"}
	reportLines(r, "", &section)
	if !section.Expanded || section.Row != 0 || len(section.Details) != 1 || section.Details[0] != "Новое показание" {
		t.Fatal(section)
	}
	r.Results = r.Results[1:]
	reportLines(r, "", &section)
	if len(section.Details) > 0 {
		t.Fatal("данные отключённой проверки не очищены")
	}
}
