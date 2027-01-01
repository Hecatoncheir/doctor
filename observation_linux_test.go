package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Hecatoncheir/doctor/internal/app"
	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestTemperatureActivity(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("DOCTOR_CHECKS", t.TempDir())
	t.Setenv("PATH", dir)
	script := "#!/bin/sh\necho '{\"cpu\":{\"Core\":{\"temp1_input\":45}}}'\n"
	if err := os.WriteFile(filepath.Join(dir, "sensors"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	events := make(chan *pb.Event, 32)
	session := activitySession(t, func(e *pb.Event) { events <- e })
	params := func(duration int) *mcp.CallToolParams {
		return &mcp.CallToolParams{Name: "doctor_check", Arguments: map[string]any{"target": "hardware.sensors", "duration_seconds": duration}}
	}
	ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
	defer stop()
	res, err := session.CallTool(ctx, params(3))
	if err != nil || res.IsError {
		t.Fatal(err, res)
	}
	var result app.Observation
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &result); err != nil || result.Samples != 2 || len(result.Timeline) != 2 {
		t.Fatal(err, result)
	}
	await := func(phase pb.Event_Phase) int {
		t.Helper()
		count := 0
		for {
			select {
			case e := <-events:
				if e.Target != "hardware.sensors" {
					t.Fatal(e)
				}
				if e.Phase == pb.Event_PROGRESS && e.Reading != nil && e.Status == "INFO" {
					count++
				}
				if e.Phase == phase {
					return count
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
	}
	if count := await(pb.Event_COMPLETED); count != 2 {
		t.Fatalf("В Desktop передано замеров · %d", count)
	}
	request, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := session.CallTool(request, params(120)); done <- err }()
	await(pb.Event_PROGRESS)
	cancel()
	await(pb.Event_CANCELLED)
	if err := <-done; err == nil {
		t.Fatal("Ожидалась отмена")
	}
}
