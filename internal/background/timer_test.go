package background

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/history"
)

func TestStateTransitions(t *testing.T) {
	timer := New(filepath.Join(t.TempDir(), "doctor", "config.json"))
	for i, status := range []string{"PASS", "PASS", "WARN", "WARN", "PASS"} {
		changes, err := timer.Record([]history.Row{{ID: "system.memory", Status: status, Metrics: map[string]float64{"value": float64(i)}}})
		if err != nil || (len(changes) == 1) != (i == 2 || i == 4) {
			t.Fatal(i, changes, err)
		}
	}
}

func TestUnits(t *testing.T) {
	tm := New(filepath.Join(t.TempDir(), "doctor", "config.json"))
	tm.Exe = "/tmp/Имя Doctor%h $HOME"
	if !strings.Contains(tm.unit(), `ExecStart="/tmp/Имя Doctor%%h $$HOME" background run`) {
		t.Fatal(tm.unit())
	}
	file := tm.path(timer)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if tm.disable(t.Context()) == nil {
		t.Fatal("не распознан чужой юнит")
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "existing" {
		t.Fatal(err)
	}
}
