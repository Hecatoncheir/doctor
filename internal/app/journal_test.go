package app

import (
	"strings"
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func journalRow(index int, key string, count float64) completion {
	return completion{index, p.Result{Status: "WARN", Message: "events", Metrics: []p.Metric{{Key: key, Value: count}}}}
}
func TestJournalBatch(t *testing.T) {
	b := batch{app: &App{}, report: Report{Results: []Item{{ID: "system.kernel"}, {ID: "graphics.drm"}, {ID: "hardware.dualsense"}}}}
	for i := range b.report.Results {
		b.tasks = append(b.tasks, task{index: i, builtin: true})
	}
	for _, order := range [][]int{{0, 1, 2}, {2, 0, 1}, {1, 2, 0}} {
		k := journalRow(0, "kernel.alerts", 5)
		k.result.Metrics = append(k.result.Metrics, p.Metric{Key: "kernel.flip", Value: 2}, p.Metric{Key: "kernel.dualsense", Value: 3})
		jobs := []completion{k, journalRow(1, "drm.flip", 2), journalRow(2, "dualsense.crc", 3)}
		j := b.journalBatch()
		var rows []completion
		for _, i := range order {
			rows = append(rows, j.accept(jobs[i])...)
		}
		if len(rows) != 3 || rows[2].index != 0 || rows[2].result.Status != "INFO" || !strings.Contains(rows[2].result.Message, "graphics.drm, hardware.dualsense") || rows[2].result.Details[0] != "WARN · events" {
			t.Fatal(rows)
		}
		again := j.accept(k)
		if len(again) != 1 || again[0].result.Status != "WARN" {
			t.Fatal(again)
		}
	}
}

func TestJournalPreservesUnrelatedWarnings(t *testing.T) {
	b := batch{app: &App{}, report: Report{Results: []Item{{ID: "system.kernel"}, {ID: "graphics.drm"}}}, tasks: []task{{index: 0, builtin: true}, {index: 1, builtin: true}}}
	for _, tc := range []struct {
		alerts, count float64
		status, want  string
	}{
		{2, 2, "WARN", "INFO"}, {3, 2, "WARN", "WARN"}, {2, 1, "WARN", "WARN"}, {2, 2, "UNKNOWN", "WARN"}, {2, 0, "PASS", "WARN"},
	} {
		j := b.journalBatch()
		k := journalRow(0, "kernel.alerts", tc.alerts)
		k.result.Metrics = append(k.result.Metrics, p.Metric{Key: "kernel.flip", Value: 2})
		drm := journalRow(1, "drm.flip", tc.count)
		drm.result.Status = tc.status
		j.accept(drm)
		got := j.accept(k)[0].result
		if got.Status != tc.want {
			t.Fatal(tc, got)
		}
		d := b.app.Summarize(Scenario{ID: "black-screen"}, Report{Results: []Item{{ID: "system.kernel", Result: got}, {ID: "graphics.drm", Result: drm.result}}})
		if tc.want == "INFO" && (len(d.Hypotheses) != 1 || d.Hypotheses[0].Topic != "graphics") {
			t.Fatal(d)
		}
	}
	b.tasks[1].builtin = false
	if b.journalBatch() != nil {
		t.Fatal("сторонний модуль")
	}
	b.tasks[1] = task{index: 1, builtin: true, fresh: true}
	if b.journalBatch() != nil {
		t.Fatal("независимый замер")
	}
	b.tasks = b.tasks[:1]
	if b.journalBatch() != nil {
		t.Fatal("одиночная проверка")
	}
}

func TestBlackScreenEvidence(t *testing.T) {
	for _, tc := range []struct {
		flips, all float64
		want       string
	}{{0, 3, ""}, {2, 5, "graphics"}, {2, 6, "events"}} {
		k := journalRow(0, "kernel.alerts", tc.all)
		k.result.Metrics = append(k.result.Metrics, p.Metric{Key: "kernel.dualsense", Value: 3}, p.Metric{Key: "kernel.flip", Value: tc.flips})
		item := Item{ID: "system.kernel", Result: k.result}
		if got := hypothesisTopic("black-screen", item); got != tc.want {
			t.Fatalf("%v: %s", tc, got)
		}
		if hypothesisTopic("freezes", item) != "events" {
			t.Fatal("изменился другой сценарий")
		}
	}
}
