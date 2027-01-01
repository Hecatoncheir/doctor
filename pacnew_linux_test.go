package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/maintenance"
	"github.com/Hecatoncheir/doctor/internal/pacnew"
)

func TestPacnewApproval(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	for name, value := range map[string]string{"app.conf": "secret1", "app.conf.pacnew": "secret2"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	rev, err := pacnew.Open(dir, "merge", "app.conf")
	if err != nil {
		t.Fatal(err)
	}
	called := false
	a.Manager.Run = func(_ context.Context, interactive bool, program string, args ...string) error {
		if !interactive || program != "/usr/bin/sudo" || args[2] != "__pacnew" || strings.Contains(strings.Join(args, " "), "secret") {
			t.Fatal("диалог")
		}
		called = true
		return rev.Apply(t.Context(), dir, map[int]bool{1: true})
	}
	req := request{Action: "pacnew", Target: "merge", Names: []string{"app.conf", "1"}}
	p, err := reviewPlan(a, req, rev)
	if err != nil {
		t.Fatal(err)
	}
	p = describe(a, req, p)
	if p.Risk != "high" || p.Rights != "sudo" || p.Rollback == "" {
		t.Fatal(p)
	}
	var pendingPlan pending
	for _, confirm := range []bool{false, true} {
		preview := pendingPlan.issue(t.Context(), p)
		data, err := json.Marshal(preview)
		if err != nil || strings.Contains(string(data), "secret") || strings.Contains(string(data), rev.Fingerprint) {
			t.Fatal("содержимое плана", err)
		}
		if _, err = pendingPlan.execute(t.Context(), approval{Token: preview.Token, Confirm: confirm}); err != nil || called != confirm {
			t.Fatal(err, called)
		}
	}
	events, err := maintenance.Journal(journalDir(a))
	if err != nil || len(events) != 1 || events[0].Target != "merge" || events[0].Status != "done" {
		t.Fatal(err, events)
	}
}

func TestPacnewDialog(t *testing.T) {
	dir := t.TempDir()
	for name, value := range map[string]string{"app.conf": "old\nkeep\nold", "app.conf.pacnew": "new\nkeep\nnew"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	rev, err := pacnew.Open(dir, "merge", "app.conf")
	if err != nil {
		t.Fatal(err)
	}
	show := func(int, pacnew.Hunk) {}
	replies := []string{"Да", "нет"}
	chosen, err := chooseHunks(rev, "merge", nil, show, func() string { answer := replies[0]; replies = replies[1:]; return answer })
	if err != nil || !chosen[1] || chosen[2] {
		t.Fatal(chosen, err)
	}
	if _, err = chooseHunks(rev, "merge", nil, show, func() string { return "q" }); err != context.Canceled {
		t.Fatal(err)
	}
	chosen, err = chooseHunks(rev, "merge", []string{"2"}, show, nil)
	if err != nil || chosen[1] || !chosen[2] {
		t.Fatal(chosen, err)
	}
}
