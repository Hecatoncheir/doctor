package main

import (
	"context"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPlans(t *testing.T) {
	var s pending
	count := 0
	p := plan{Apply: func(context.Context) error { count++; return nil }}
	token := s.issue(p).Token
	if _, err := s.execute(t.Context(), approval{token, false}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.execute(t.Context(), approval{token, true}); err == nil {
		t.Fatal("повтор отменённого плана")
	}
	token = s.issue(p).Token
	s.expires = time.Now().Add(-time.Minute)
	if _, err := s.execute(t.Context(), approval{token, true}); err == nil {
		t.Fatal("просроченный план")
	}
	token = s.issue(p).Token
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
	list := call("doctor_list", map[string]any{})
	if list["settings"].(map[string]any)["all"] != true {
		t.Fatal(list)
	}
}
