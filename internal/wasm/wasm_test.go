package wasm

import (
	"os"
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestWASI(t *testing.T) {
	ctx := t.Context()
	e, err := New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close(ctx)
	data, err := os.ReadFile("../../builtin/storage-space.wasm")
	if err != nil {
		t.Fatal("сначала выполните make modules", err)
	}
	m, err := e.Load(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != "storage.space" {
		t.Fatal(m.ID)
	}
	if r := e.Check(ctx, m, p.Input{}); r.Status != "UNKNOWN" {
		t.Fatal(r)
	}
}

func TestInvalidManifest(t *testing.T) {
	m := p.Manifest{API: 1, ID: "storage.x", Version: "1", Name: "Проверка"}
	if err := validate(m); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"-Sy", "a/b", "x;command", "../outside", "a b", "a\n"} {
		m.Tools = []p.Tool{{Binary: "bin", Description: "Проверка", Packages: map[string]string{"arch": bad}}}
		if validate(m) == nil {
			t.Fatalf("принято имя %q", bad)
		}
	}
}

func TestOutputLimit(t *testing.T) {
	var buf output
	if _, err := buf.Write(make([]byte, maxOutput+1)); err == nil || !buf.overflow {
		t.Fatal("превышен лимит")
	}
}

func TestDetails(t *testing.T) {
	if !validDetails(nil) || !validDetails([]string{"Датчик 1"}) || validDetails([]string{"ok", "\x1b[2J"}) || validDetails([]string{"перенос\nстроки"}) {
		t.Fatal("проверка деталей WASM")
	}
}
