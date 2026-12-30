package app

import (
	"testing"
	"time"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/wasm"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func testEntry(id string, interval int) catalog.Entry {
	m := p.Manifest{ID: id, Name: id, Profiles: []string{"performance"}, Tools: []p.Tool{{Binary: id}}}
	if interval > 0 {
		m.Monitoring = &p.Monitoring{Supported: true, Interval: interval}
	}
	return catalog.Entry{Module: &wasm.Module{Manifest: m}, Builtin: true}
}

func TestSchedule(t *testing.T) {
	a := App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{testEntry("cpu.fast", 2), testEntry("cpu.slow", 300), testEntry("cpu.once", 0)}}, Settings: Settings{All: true}}
	calls := map[string]int{}
	a.Manager.Available = func(bin string) bool { calls[bin]++; return false }
	start := time.Unix(1000, 0)
	initial := a.Run(t.Context(), "")
	for i := range initial.Results {
		initial.Results[i].Result = p.Result{Status: "PASS", Message: "старое значение"}
	}
	s := a.Schedule(initial, start)
	if s.Interval("cpu.fast") != 2 || s.Interval("cpu.slow") != 300 || s.Interval("cpu.once") != 0 {
		t.Fatal(s.next)
	}
	if _, ok := s.Refresh(t.Context(), start.Add(time.Second), false); ok {
		t.Fatal("ранний замер")
	}
	r, ok := s.Refresh(t.Context(), start.Add(2*time.Second), false)
	if !ok || r.Results[0].Status != "SKIP" || r.Results[1].Message != "старое значение" || calls["cpu.slow"] != 1 {
		t.Fatal(r, calls)
	}
	r, ok = s.Refresh(t.Context(), start.Add(300*time.Second), false)
	if !ok || r.Results[1].Status != "SKIP" || r.Results[2].Status != "PASS" || calls["cpu.once"] != 1 {
		t.Fatal(r, calls)
	}
	r, _ = s.Refresh(t.Context(), start.Add(301*time.Second), true)
	if r.Results[2].Status != "SKIP" || calls["cpu.once"] != 2 {
		t.Fatal(r, calls)
	}
}

func TestProfilesAndPolicy(t *testing.T) {
	e := testEntry("cpu.extra", 0)
	a := App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{e}}}
	s, err := a.WithProfiles([]string{"performance", "hardware"})
	if err != nil || !s.Enabled(e) || !s.matches(e, "@performance") || s.matches(e, "@storage") {
		t.Fatal(s, err)
	}
	s.Selected = map[string]bool{e.ID: false}
	if s.Enabled(e) || !s.matches(e, e.ID) {
		t.Fatal(s)
	}
	if _, err = a.WithProfiles([]string{"wrong"}); err == nil {
		t.Fatal("неизвестный профиль")
	}
	e.Execution = &p.Execution{Cost: "heavy", Network: true}
	if a.blocked(e, e.ID) == "" {
		t.Fatal("нет разрешения сети")
	}
	a.Settings.Network = true
	if a.blocked(e, "all") == "" || a.blocked(e, "@performance") == "" || a.blocked(e, e.ID) != "" {
		t.Fatal("неверная политика тяжёлых проверок")
	}
	e.Execution.Privileged = true
	if a.blocked(e, e.ID) == "" {
		t.Fatal("модуль запросил повышение прав")
	}
}
