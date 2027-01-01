package main

import (
	"context"
	"os"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/maintenance"
)

func TestConfigActions(t *testing.T) {
	a := newTestApp(t)
	ctx := t.Context()
	if err := a.Save(app.Settings{Startup: "all", Network: true, Theme: "absent"}); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare(ctx, a, request{"fix", "shell", []string{"anything"}}); err == nil {
		t.Fatal("неизвестный вид исправления")
	}
	p, err := prepare(ctx, a, request{Action: "optimize", Target: "startup"})
	if err != nil || !p.Preview || p.Apply == nil || p.Rollback == "" || p.Rights != "user" {
		t.Fatal(p, err)
	}
	if _, err = os.Stat(journalDir(a)); !os.IsNotExist(err) {
		t.Fatal("изменения при предпросмотре")
	}
	if err = p.Apply(ctx); err != nil || a.Settings.Startup != "quick" || !a.Settings.Network {
		t.Fatal(err)
	}
	if _, err = prepare(ctx, a, request{Action: "optimize", Target: "startup"}); err == nil {
		t.Fatal("повторная оптимизация")
	}
	restore := request{Action: "rollback", Target: "settings"}
	p, err = prepare(ctx, a, restore)
	if err != nil || p.Apply(ctx) != nil || a.Settings.Startup != "all" {
		t.Fatal(err)
	}
	p, err = prepare(ctx, a, request{Action: "fix", Target: "appearance"})
	if err != nil || p.Apply(ctx) != nil || a.Settings.Theme == "absent" {
		t.Fatal(err)
	}
	p, err = prepare(ctx, a, restore)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(a.Config+".previous", []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if p.Apply(ctx) == nil {
		t.Fatal("изменённая копия принята")
	}
	entries, err := maintenance.Journal(journalDir(a))
	if err != nil || len(entries) != 4 || entries[0].Status != "failed" || entries[1].Status != "done" {
		t.Fatal(entries, err)
	}
}

func TestJournalInterrupted(t *testing.T) {
	dir := t.TempDir()
	p := plan{Apply: func(ctx context.Context) error {
		events, err := maintenance.Journal(dir)
		if err != nil || len(events) != 1 || events[0].Status != "started" {
			t.Fatal(err, events)
		}
		return context.Canceled
	}}
	p = p.WithJournal(dir)
	if p.Apply(t.Context()) == nil {
		t.Fatal("отмена не учтена")
	}
}

func TestMaintenanceMenuTargets(t *testing.T) {
	a := newTestApp(t)
	a.System.OS = "linux"
	a.Manager.Available = func(name string) bool { return name == "flatpak" }
	for _, sources := range [][]string{nil, {"memory.modules"}} {
		seen := map[string]bool{}
		for _, opt := range maintenanceOptions(a, sources, []string{"test.extra"}) {
			seen[opt.Action+" "+opt.Target] = true
			if opt.label == a.Style.Text("cache.shaders") && opt.Target != "shaders" {
				t.Fatal(opt)
			}
		}
		for _, id := range []string{"clean dev", "clean shaders", "clean flatpak", "update flatpak", "rollback modules"} {
			if !seen[id] {
				t.Fatal(id, seen)
			}
		}
	}
}
