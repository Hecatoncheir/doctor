package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func TestStorageWASM(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	input, result := schema(t, "input"), schema(t, "result")
	run := func(id, key string, fact any, status string, count int) sdk.Result {
		t.Helper()
		raw, err := json.Marshal(fact)
		if err != nil {
			t.Fatal(err)
		}
		in := sdk.Input{OS: "linux", Arch: "amd64", Distro: "arch", Facts: map[string]json.RawMessage{key: raw}}
		validateJSON(t, input, in)
		for _, entry := range a.Entries {
			if entry.ID != id {
				continue
			}
			r := a.Engine.Check(t.Context(), entry.Module, in)
			validateJSON(t, result, r)
			if r.Status != status || len(r.Metrics) != count {
				t.Fatalf("%s: %+v", id, r)
			}
			return r
		}
		t.Fatal(id)
		return sdk.Result{}
	}
	{
		smart := func(d sdk.ATAHealth, status string, count int) {
			t.Helper()
			d.Device = "sda"
			run("storage.smart", "storage.smart", []sdk.ATAHealth{d}, status, count)
		}
		smart(sdk.ATAHealth{Passed: new(true), Pending: new(uint64(0))}, "PASS", 1)
		smart(sdk.ATAHealth{Passed: new(true), Pending: new(uint64(1))}, "WARN", 1)
		smart(sdk.ATAHealth{Passed: new(true), ExitCode: 4}, "UNKNOWN", 0)
		smart(sdk.ATAHealth{Passed: new(false)}, "CRITICAL", 0)
		smart(sdk.ATAHealth{ExitCode: 8}, "CRITICAL", 0)
		smart(sdk.ATAHealth{Error: "permission"}, "UNKNOWN", 0)
		mixed := run("storage.smart", "storage.smart", []sdk.ATAHealth{{Device: "sda", Error: "permission"}, {Device: "sdb", Passed: new(false)}}, "CRITICAL", 0)
		if !strings.Contains(mixed.Details[0], "/dev/sda") {
			t.Fatal(mixed)
		}
		smart(sdk.ATAHealth{Error: "standby"}, "SKIP", 0)
		run("storage.smart", "storage.smart", []sdk.ATAHealth{}, "SKIP", 0)
		d := sdk.NVMeHealth{Controller: "nvme0", State: "live", Temperature: new(60.), Max: new(75.), Critical: new(87.), Error: "permission"}
		nvme := func(status string, n int) sdk.Result {
			return run("storage.nvme", "storage.nvme.smart", []sdk.NVMeHealth{d}, status, n)
		}
		nvme("UNKNOWN", 1)
		d.Temperature = new(75.)
		nvme("WARN", 1)
		d.Temperature = new(88.)
		nvme("CRITICAL", 1)
		d.Error = ""
		d.Temperature = nil
		d.SMART = &sdk.SMART{Warning: new(uint8(12)), Used: new(uint8(102)), MediaErrors: new(json.Number("18446744073709551616"))}
		r := nvme("CRITICAL", 1)
		if !strings.Contains(r.Details[0], "только для чтения") || !strings.Contains(r.Details[0], "снижена надёжность") || r.Metrics[0].Value != 102 {
			t.Fatal(r)
		}
	}
	{
		f := sdk.Trim{Volumes: []sdk.TrimVolume{{Device: "8:1", Path: "/", DiscardMax: new(uint64(256))}}}
		trim := func(status string) { run("storage.trim", "storage.trim", f, status, 0) }
		trim("UNKNOWN")
		f.Timer = "inactive"
		trim("WARN")
		f.Volumes[0].Online = true
		trim("INFO")
		f.Timer = "active"
		f.Volumes[0].Online = false
		trim("INFO")
		f.ServiceResult = "exit-code"
		trim("WARN")
		f.ServiceResult = ""
		f.Volumes[0].DiscardMax = new(uint64(0))
		trim("SKIP")
		f.Volumes[0].DiscardMax = nil
		trim("UNKNOWN")
	}
	{
		run("storage.errors", "storage.errors", nil, "UNKNOWN", 0)
		run("storage.errors", "storage.errors", map[string]int{}, "PASS", 4)
		run("storage.errors", "storage.errors", map[string]int{"io": 3}, "WARN", 4)
		v := sdk.FstabEntry{Line: 1, Path: "/", Present: new(true), Mounted: true, Matches: new(true)}
		check := func(status string) { run("storage.fstab", "storage.fstab", []sdk.FstabEntry{v}, status, 0) }
		check("PASS")
		v.Matches = new(false)
		check("WARN")
		v.Present = nil
		check("UNKNOWN")
		v.Optional = true
		v.Mounted = false
		check("INFO")
	}
	b := sdk.BtrfsHealth{Path: "/", Errors: map[string]uint64{"read_io_errs": 0}, Scrub: "finished", ScrubErrors: new(false)}
	run("storage.btrfs", "storage.btrfs", []sdk.BtrfsHealth{b}, "INFO", 0)
	b.Errors["read_io_errs"] = 10
	run("storage.btrfs", "storage.btrfs", []sdk.BtrfsHealth{b}, "WARN", 0)
	b.Errors = nil
	run("storage.btrfs", "storage.btrfs", []sdk.BtrfsHealth{b}, "UNKNOWN", 0)
	b.ScrubErrors = new(true)
	run("storage.btrfs", "storage.btrfs", []sdk.BtrfsHealth{b}, "WARN", 0)
	snap := sdk.Snapshots{Path: "/", Count: new(3), Exclusive: new(uint64(1 << 30))}
	run("storage.snapshots", "storage.snapshots", []sdk.Snapshots{snap}, "INFO", 1)
	snap.Exclusive = nil
	partial := run("storage.snapshots", "storage.snapshots", []sdk.Snapshots{snap}, "INFO", 1)
	if !strings.Contains(partial.Details[0], "Нет данных") {
		t.Fatal(partial)
	}
	snap.Count = nil
	run("storage.snapshots", "storage.snapshots", []sdk.Snapshots{snap}, "UNKNOWN", 0)
	mounts := []sdk.Mount{
		{Device: "8:1", Path: "/", Type: "ext4", Space: sdk.Capacity{Total: 100, Available: 10}, Inodes: sdk.Capacity{Total: 100, Available: 5}},
		{Device: "8:2", Path: "/home", Type: "ext4", Space: sdk.Capacity{Total: 100, Available: 2}},
	}
	run("storage.mounts", "storage.mounts", mounts, "CRITICAL", 2)
	run("storage.inodes", "storage.mounts", mounts, "WARN", 1)
	run("storage.inodes", "storage.mounts", mounts[1:], "UNKNOWN", 0)
	mounts[1].ReadOnly = true
	run("storage.mounts", "storage.mounts", mounts, "PASS", 1)
	run("storage.mounts", "storage.mounts", []sdk.Mount{}, "UNKNOWN", 0)
	io := sdk.DiskSample{Before: map[string]sdk.DiskCounters{"sda": {}}, After: map[string]sdk.DiskCounters{"sda": {Reads: 2, ReadSectors: 2048, ReadMS: 5}}, Seconds: 0.5}
	r := run("storage.io", "storage.io", io, "INFO", 3)
	if r.Metrics[0].Value != 2 || r.Metrics[1].Value != 2.5 {
		t.Fatal(r)
	}
	io.Before, io.After = io.After, io.Before
	run("storage.io", "storage.io", io, "UNKNOWN", 0)
	io.Before = io.After
	run("storage.io", "storage.io", io, "INFO", 2)
}
