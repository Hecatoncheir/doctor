package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPlans(t *testing.T) {
	var s pending
	count := 0
	p := plan{Apply: func(context.Context) error { count++; return nil }}
	token := s.issue(t.Context(), p).Token
	if _, err := s.execute(t.Context(), approval{token, false}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.execute(t.Context(), approval{token, true}); err == nil {
		t.Fatal("повтор отменённого плана")
	}
	token = s.issue(t.Context(), p).Token
	s.expires = time.Now().Add(-time.Minute)
	if _, err := s.execute(t.Context(), approval{token, true}); err == nil {
		t.Fatal("просроченный план")
	}
	token = s.issue(t.Context(), p).Token
	if _, err := s.execute(t.Context(), approval{token, true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.execute(t.Context(), approval{token, true}); err == nil || count != 1 {
		t.Fatal("повторное применение")
	}
}

func TestMCP(t *testing.T) {
	ctx := t.Context()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DOCTOR_CHECKS", t.TempDir())
	a, b := mcp.NewInMemoryTransports()
	srv, err := newServer().Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	call := func(name string, args map[string]any) map[string]any {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || result.IsError {
			t.Fatalf("%v %v", result, err)
		}
		return result.StructuredContent.(map[string]any)
	}
	p := call("doctor_plan", map[string]any{"action": "settings", "target": "all"})
	call("doctor_apply", map[string]any{"token": p["token"], "confirm": true})
	for k, v := range map[string]string{"theme": "gruvbox", "language": "en"} {
		p = call("doctor_plan", map[string]any{"action": "settings", "target": k, "names": []string{v}})
		call("doctor_apply", map[string]any{"token": p["token"], "confirm": true})
	}
	list := call("doctor_list", map[string]any{})
	appearance := list["appearance"].(map[string]any)
	if appearance["theme"] != "gruvbox" || appearance["language"] != "en" {
		t.Fatal(appearance)
	}
	if list["settings"].(map[string]any)["all"] != true || list["settings"].(map[string]any)["startup"] != "quick" {
		t.Fatal(list)
	}

	p = call("doctor_plan", map[string]any{"action": "settings", "target": "startup", "names": []string{"custom", "system.memory"}})
	call("doctor_apply", map[string]any{"token": p["token"], "confirm": true})
	list = call("doctor_list", map[string]any{})
	got := list["settings"].(map[string]any)
	if got["startup"] != "custom" || got["auto"].([]any)[0] != "system.memory" {
		t.Fatal(got)
	}
	if len(list["profiles"].([]any)) < 11 {
		t.Fatal("неполный список профилей")
	}
	p = call("doctor_plan", map[string]any{"action": "settings", "target": "profiles", "names": []string{"performance", "storage"}})
	call("doctor_apply", map[string]any{"token": p["token"], "confirm": true})
	list = call("doctor_list", map[string]any{})
	settings := list["settings"].(map[string]any)
	if settings["all"] != false || len(settings["profiles"].([]any)) != 2 || settings["theme"] != "gruvbox" {
		t.Fatal(settings)
	}
	if len(list["scenarios"].([]any)) != 9 {
		t.Fatal("нет сценариев")
	}
	explanation := call("doctor_explain", map[string]any{"code": "storage.space/warn"})
	if explanation["id"] != "storage.space" || !strings.Contains(explanation["meaning"].(string), "attention") {
		t.Fatal(explanation)
	}
	if runtime.GOOS == "linux" {
		diagnosis := call("doctor_diagnose", map[string]any{"symptom": "no-internet"})
		if len(diagnosis["results"].([]any)) == 0 || len(diagnosis["unavailable"].([]any)) < 3 {
			t.Fatal(diagnosis)
		}
	}
	r := call("doctor_check", map[string]any{"target": "@storage"})
	if len(r["results"].([]any)) == 0 {
		t.Fatal("нет результатов по профилю")
	}

	if runtime.GOOS == "linux" && len(list["modules"].([]any)) > 0 {
		home := t.TempDir()
		t.Setenv("HOME", home)
		if err := os.MkdirAll(filepath.Join(home, "one", "two", "three"), 0700); err != nil {
			t.Fatal(err)
		}
		report := call("doctor_check", map[string]any{"target": "storage.large"})
		rows := report["results"].([]any)
		if len(rows) != 1 {
			t.Fatal(report)
		}
		details := rows[0].(map[string]any)["details"].([]any)
		if !strings.Contains(details[len(details)-1].(string), "~/one/two/three") {
			t.Fatal(details)
		}
	}

	if _, err := exec.LookPath("sqlite3"); err == nil {
		apply := func(action, target string, names ...string) {
			if names == nil {
				names = []string{}
			}
			plan := call("doctor_plan", map[string]any{"action": action, "target": target, "names": names})
			call("doctor_apply", map[string]any{"token": plan["token"], "confirm": true})
		}
		apply("settings", "history", "on", "24", "30", "90", "1")
		call("doctor_check", map[string]any{"target": "system.memory"})
		apply("snapshot", "system.memory")
		h := call("doctor_history", nil)
		if len(h["list"].([]any)) != 2 {
			t.Fatal(h)
		}
		call("doctor_history", map[string]any{"view": "diff", "id": 1, "other": 2})
		h = call("doctor_history", map[string]any{"view": "html", "id": 2})
		if !strings.Contains(h["document"].(string), "system.memory") {
			t.Fatal(h)
		}
		apply("clean", "history")
		h = call("doctor_history", nil)
		if len(h["list"].([]any)) != 1 {
			t.Fatal(h)
		}
	}
}

func TestLocalService(t *testing.T) {
	ctx := t.Context()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DOCTOR_CHECKS", t.TempDir())
	a, b := mcp.NewInMemoryTransports()
	srv, err := localServer(false).Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "GUI", Version: "test"}, nil)
	session, err := client.Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tool := range tools.Tools {
		switch tool.Name {
		case "doctor_check":
			found = true
		case "doctor_plan", "doctor_apply":
			t.Fatal("изменения доступны через GUI")
		}
	}
	if !found {
		t.Fatal("диагностика недоступна")
	}
}

func TestTemperatureDuration(t *testing.T) {
	for _, q := range []checkQuery{{"hardware.sensors", 3}, {"hardware.sensors", 120}, {"", 0}} {
		if err := q.validate(); err != nil {
			t.Fatal(q, err)
		}
	}
	for _, q := range []checkQuery{{"hardware.sensors", 2}, {"hardware.sensors", 121}, {"", -1}, {"all", 30}, {"storage.space", 30}} {
		if q.validate() == nil {
			t.Fatal(q)
		}
	}
}
