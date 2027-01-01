package main

import (
	"encoding/json"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func TestSystemWASM(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	input, result := schema(t, "input"), schema(t, "result")
	check := func(id, raw, status string) {
		t.Helper()
		in := sdk.Input{OS: "linux", Arch: "amd64", Distro: "arch", Facts: map[string]json.RawMessage{}}
		if raw != "" {
			in.Facts[id] = []byte(raw)
		}
		validateJSON(t, input, in)
		for _, e := range a.Entries {
			if e.ID != id {
				continue
			}
			r := a.Engine.Check(t.Context(), e.Module, in)
			validateJSON(t, result, r)
			if r.Status != status {
				t.Fatalf("%s %s: %+v", id, raw, r)
			}
			return
		}
		t.Fatal(id)
	}
	test := func(id, good, bad string) {
		check(id, good, "PASS")
		check(id, bad, "WARN")
		check(id, "", "UNKNOWN")
	}
	for _, id := range []string{"system.kernel", "system.journal", "system.watchdog", "system.coredumps"} {
		test(id, "[]", `[{"kind":"err","count":2,"first":"2027-01-01T00:00:01Z","last":"2027-01-01T00:00:02Z"}]`)
	}
	for _, id := range []string{"system.services.user", "system.timers"} {
		test(id, `{"total":2,"failed":[]}`, `{"total":1,"failed":["unit"]}`)
	}
	for _, id := range []string{"system.restart", "system.zombies"} {
		test(id, `{"checked":2,"count":0,"skipped":0}`, `{"checked":2,"count":1,"skipped":0,"pids":[12]}`)
		check(id, `{"checked":2,"count":0,"skipped":1}`, "UNKNOWN")
	}
	test("system.time", "true", "false")
	test("system.limits", `{"files":{"used":1,"max":100},"threads":{"used":5,"max":100}}`, `{"files":{"used":90,"max":100},"threads":{"used":5,"max":100}}`)
	check("system.boot", `{"total_seconds":13,"userspace_seconds":10}`, "INFO")
	check("system.boot", `{"total_seconds":13,"userspace_seconds":15}`, "UNKNOWN")
	check("system.boot", "", "UNKNOWN")
	check("system.boot.slow", `[{"name":"test.service","seconds":3}]`, "INFO")
	check("system.boot.slow", `[{"name":"test.service","seconds":30}]`, "WARN")
	check("system.boot.slow", "", "UNKNOWN")
}
