package main

import (
	"context"
	"slices"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/wasm"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestInspectSelection(t *testing.T) {
	m := &wasm.Module{Manifest: p.Manifest{ID: "test.memory", Requires: []string{"memory.modules"}}}
	a := &app.App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{{Module: m}}}, System: host.System{OS: "linux"}}
	if len(inspectable(a)) != 0 {
		t.Fatal("нет запроса прав")
	}
	m.Execution = &p.Execution{Privileged: true}
	if !slices.Equal(inspectable(a), []string{m.ID}) {
		t.Fatal("нет источника")
	}
	for _, r := range []request{{"inspect", "all", nil}, {"inspect", m.ID, []string{"/tmp/17-1/raw"}}} {
		if _, err := prepare(t.Context(), a, r); err == nil {
			t.Fatal(r)
		}
	}
	m.Execution.Network = true
	if len(inspectable(a)) != 0 {
		t.Fatal("сетевой модуль")
	}
	m.Execution.Network = false
	m.Requires = append(m.Requires, "storage.space")
	if len(inspectable(a)) != 0 {
		t.Fatal("лишний источник")
	}
}

func TestInspectOneUse(t *testing.T) {
	state := new(pending)
	r := new(p.Result)
	count := 0
	v := plan{Result: r, Apply: func(context.Context) error { count++; r.Status = "INFO"; return nil }}
	token := state.issue(t.Context(), v).Token
	if out, err := state.execute(t.Context(), approval{token, false}); err != nil || count != 0 || out.Result != nil {
		t.Fatal(out, err)
	}
	token = state.issue(t.Context(), v).Token
	out, err := state.execute(t.Context(), approval{token, true})
	if err != nil || count != 1 || out.Result == nil || out.Result.Status != "INFO" {
		t.Fatal(out, err)
	}
	if _, err = state.execute(t.Context(), approval{token, true}); err == nil || count != 1 {
		t.Fatal("повторное чтение")
	}
}
