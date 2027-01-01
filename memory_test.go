package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func TestMemoryAndDiskWASM(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	if len(a.Errors) > 0 {
		t.Fatal(a.Errors)
	}
	inputs, results := schema(t, "input"), schema(t, "result")
	run := func(id string, value any, want string) sdk.Result {
		t.Helper()
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		in := sdk.Input{OS: "linux", Arch: "amd64", Distro: "arch", Facts: map[string]json.RawMessage{id: raw}}
		validateJSON(t, inputs, in)
		for _, e := range a.Entries {
			if e.ID != id {
				continue
			}
			r := a.Engine.Check(t.Context(), e.Module, in)
			validateJSON(t, results, r)
			if r.Status != want {
				t.Fatalf("%s: %+v", id, r)
			}
			return r
		}
		t.Fatal(id)
		return sdk.Result{}
	}
	free := sdk.Capacity{Total: 100, Available: 1}
	ram := run("system.memory", sdk.Memory{Capacity: free, Cached: new(uint64(99))}, "WARN")
	if ram.Metrics[0].Value != 99 || len(ram.Metrics) != 4 || ram.Metrics[1].Key != "capacity" || ram.Metrics[2].Key != "available" {
		t.Fatal(ram)
	}
	sw := run("memory.swap", sdk.Swap{Capacity: free, In: new(uint64(1 << 20)), Out: new(uint64(0)), Seconds: 0.25}, "WARN")
	if sw.Metrics[1].Value != 4 || sw.Metrics[2].Value != 0 {
		t.Fatal(sw)
	}
	run("memory.swap", sdk.Swap{}, "INFO")
	full := facts.Swap{Swap: sdk.Swap{Capacity: free, In: new(uint64(0)), Out: new(uint64(0)), Seconds: 1}, RAM: &sdk.Capacity{Total: 100, Available: 10}, ZRAMOnly: new(true)}
	run("memory.swap", full, "INFO")
	full.RAM.Available = 9
	run("memory.swap", full, "WARN")
	full.RAM.Available = 50
	full.Out = new(uint64(1 << 20))
	run("memory.swap", full, "WARN")
	full.Out = new(uint64(0))
	full.ZRAMOnly = new(false)
	run("memory.swap", full, "WARN")
	full.ZRAMOnly = new(true)
	full.RAM = nil
	run("memory.swap", full, "WARN")
	run("memory.zram", []sdk.ZRAM{}, "SKIP")
	run("memory.zram", []sdk.ZRAM{{Device: "zram0", Size: 1 << 30}}, "INFO")
	run("memory.oom", sdk.OOM{}, "UNKNOWN")
	run("memory.oom", sdk.OOM{Kills: new(uint64(0))}, "PASS")
	run("memory.oom", sdk.OOM{Recent: new(1)}, "WARN")
	run("memory.ecc", []sdk.ECC{}, "UNKNOWN")
	run("memory.ecc", []sdk.ECC{{Controller: "mc0", Corrected: new(uint64(1))}}, "WARN")
	run("memory.ecc", []sdk.ECC{{Controller: "mc0", Uncorrected: new(uint64(1))}}, "CRITICAL")
	run("memory.modules", []sdk.DIMM{}, "UNKNOWN")
	run("memory.modules", []sdk.DIMM{{Slot: "17-0", Type: "DDR5", Size: 32 << 30, Speed: 6400}}, "INFO")
	g := sdk.Growth{Processes: []sdk.RSSSeries{}}
	run("memory.growth", g, "SKIP")
	g.Samples = 4
	run("memory.growth", g, "INFO")
	g.Samples = 5
	g.Seconds = 120
	g.Processes = []sdk.RSSSeries{{PID: 2, Name: "test", RSS: [5]uint64{1 << 30, 2 << 30, 3 << 30, 4 << 30, 5 << 30}}}
	run("memory.growth", g, "WARN")
	g.Processes[0].RSS[2] = 1
	run("memory.growth", g, "INFO")
	disk := sdk.DiskUsage{Bytes: 123, Count: 1, Largest: []sdk.DiskItem{{Label: "PID 1", Bytes: 123}}}
	run("storage.deleted", disk, "INFO")
	disk.Largest[0].Label = "~/test"
	run("storage.large", disk, "INFO")
}

func TestOfficialCatalog(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	files, err := filepath.Glob("modules/*/main.go")
	if err != nil || len(a.Entries) != len(files) || len(a.Errors) > 0 {
		t.Fatal(err, len(files), len(a.Entries), a.Errors)
	}
	for i, file := range files {
		expected := strings.ReplaceAll(filepath.Base(filepath.Dir(file)), "-", ".")
		if a.Entries[i].ID != expected {
			t.Errorf("%s: %s", file, a.Entries[i].ID)
		}
	}
	if a.System.OS != "linux" {
		return
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, "fixture", "child", "grandchild"), 0700); err != nil {
		t.Fatal(err)
	}
	r := a.Run(t.Context(), "storage.large")
	if len(r.Results) != 1 || r.Results[0].Status != "INFO" || !strings.Contains(strings.Join(r.Results[0].Details, " "), "~/fixture/child/grandchild") {
		t.Fatal(r)
	}
	r = a.Run(t.Context(), "memory.usage")
	if len(r.Results) != 1 || r.Results[0].ID != "system.memory" {
		t.Fatal(r)
	}
}
