package main

import (
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/app"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestScenarioCatalog(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	a.ReloadStyle()
	for _, s := range a.Scenarios() {
		if strings.HasPrefix(s.Name, "symptom.") {
			t.Fatal(s)
		}
		for _, id := range s.Checks {
			explanation, err := a.Explain(id + "/warn")
			if err != nil || explanation.Code != id+"/warn" || strings.HasPrefix(explanation.Advice, "advice.") {
				t.Fatal(s.ID, id, err, explanation)
			}
		}
	}
	for _, raw := range []string{"unknown.id", "system.memory/", "system.memory/random", "system.memory/warn/extra"} {
		if _, err := a.Explain(raw); err == nil {
			t.Fatal(raw)
		}
	}
	if _, err := a.Diagnose(t.Context(), "not-a-symptom", nil); err == nil {
		t.Fatal("принят неизвестный симптом")
	}
	if runtime.GOOS != "linux" {
		return
	}
	a.Settings.Selected = map[string]bool{"system.memory": true}
	d, err := a.Diagnose(t.Context(), "no-internet", nil)
	if err != nil || len(d.Results) != len(d.Scenario.Checks) || !slices.Contains(d.Unavailable, "network.dns/skip") || len(a.Settings.Selected) != 1 {
		t.Fatal(d.Unavailable, len(d.Results), err)
	}
	for _, v := range d.Results {
		if !slices.Contains(d.Scenario.Checks, v.ID) {
			t.Fatal(v.ID)
		}
	}
}

func TestHypotheses(t *testing.T) {
	a := newTestApp(t)
	a.ReloadStyle()
	report := app.Report{Results: []app.Item{
		{ID: "system.watchdog", Result: p.Result{Status: "WARN", Message: "a"}},
		{ID: "system.kernel", Result: p.Result{Status: "FAIL", Message: "b"}},
		{ID: "memory.ecc", Result: p.Result{Status: "UNKNOWN", Message: "c"}},
		{ID: "gpu.driver", Result: p.Result{Status: "ERROR", Message: "d"}},
		{ID: "network.dns", Result: p.Result{Status: "SKIP", Message: "e"}},
	}}
	d := a.Summarize(app.Scenario{}, report)
	if len(d.Unavailable) != 3 || len(d.Hypotheses) != 1 || !slices.Equal(d.Hypotheses[0].Evidence, []string{"system.watchdog/warn", "system.kernel/fail"}) {
		t.Fatal(d)
	}
	lines := conclusions(a, d)
	if len(lines) != 2 || !strings.Contains(lines[0], "Гипотеза") || !strings.Contains(lines[0], d.Hypotheses[0].Cause) {
		t.Fatal(lines)
	}
	data, err := json.Marshal(d)
	if err != nil || !strings.Contains(string(data), `"code":"system.kernel/fail"`) {
		t.Fatal(string(data), err)
	}
}
