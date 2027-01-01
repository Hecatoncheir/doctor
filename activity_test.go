package main

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func activitySession(t *testing.T, emit func(*pb.Event)) *mcp.ClientSession {
	t.Helper()
	ctx := t.Context()
	s := newServer()
	s.AddReceivingMiddleware(observe(emit))
	a, b := mcp.NewInMemoryTransports()
	host, err := s.Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { host.Close() })
	client, err := mcp.NewClient(&mcp.Implementation{Name: "activity-test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func TestAgentActivity(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DOCTOR_CHECKS", t.TempDir())
	var mu sync.Mutex
	var events []*pb.Event
	ctx := t.Context()
	emit := func(e *pb.Event) { mu.Lock(); defer mu.Unlock(); events = append(events, e) }
	one, two := activitySession(t, emit), activitySession(t, emit)
	call := func(c *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: "doctor_" + name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	check := call(one, "check", map[string]any{"target": "system.memory"})
	if check.IsError || !strings.Contains(fmt.Sprint(check.StructuredContent), "system.memory") {
		t.Fatalf("проверка памяти: %v", check.StructuredContent)
	}
	call(one, "list", nil)
	call(one, "background", nil)
	call(one, "journal", nil)
	call(one, "history", nil)
	call(one, "explain", map[string]any{"code": "system.memory/warn"})
	call(one, "diagnose", map[string]any{"symptom": "no-sound"})
	plan := func() string {
		return call(one, "plan", map[string]any{"action": "settings", "target": "all"}).StructuredContent.(map[string]any)["token"].(string)
	}
	old := plan()
	token := plan()
	decision := map[string]any{"token": token, "confirm": false}
	if !call(two, "apply", decision).IsError || call(one, "apply", decision).IsError {
		t.Fatal("изоляция")
	}
	mu.Lock()
	defer mu.Unlock()
	starts := map[string]bool{}
	phases := map[pb.Event_Phase]bool{}
	var planID string
	for _, e := range events {
		if strings.Contains(e.String(), token) || strings.Contains(e.String(), old) {
			t.Fatal("утечка токена")
		}
		if e.Phase == pb.Event_STARTED {
			starts[e.Tool] = true
			if e.Tool == "doctor_check" && e.Target != "system.memory" {
				t.Fatal("не определена цель вызова", e)
			}
		}
		if e.Phase == pb.Event_AWAITING {
			planID = e.PlanId
		}
		if e.Phase == pb.Event_CANCELLED && (e.PlanId != planID || planID == "") {
			t.Fatal(e)
		}
		if e.Tool == "doctor_check" && e.Phase == pb.Event_PROGRESS && (e.GetReading().GetId() != "system.memory" || e.Reading.Name == "" || e.Reading.GroupName == "" || (e.Status != "RUN" && e.Status != "WAIT" && len(e.Reading.Metrics) == 0)) {
			t.Fatal("нет результата диагностики", e)
		}
		phases[e.Phase] = true
	}
	if len(starts) != 9 {
		t.Fatal(starts)
	}
	for _, phase := range []pb.Event_Phase{pb.Event_PROGRESS, pb.Event_AWAITING, pb.Event_CANCELLED, pb.Event_REPLACED, pb.Event_COMPLETED, pb.Event_FAILED} {
		if !phases[phase] {
			t.Fatal(phase)
		}
	}
}
