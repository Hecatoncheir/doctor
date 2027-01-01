package main

import (
	"encoding/json"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func TestArchWASM(t *testing.T) {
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
	for _, id := range []string{"arch.pacnew", "arch.integrity", "arch.rebuild", "arch.dkms"} {
		test(id, `{"total":0,"items":[]}`, `{"total":1,"items":["example: added"]}`)
	}
	for _, id := range []string{"arch.updates", "arch.aur", "arch.orphans", "arch.ignored", "arch.foreign"} {
		check(id, `{"total":1,"items":["test"]}`, "INFO")
		check(id, "", "UNKNOWN")
	}
	check("arch.aur", "null", "SKIP")
	check("arch.dkms", `{"total":1,"items":["example: installed"]}`, "PASS")
	check("arch.pacnew", `{"total":0,"items":[],"skipped":2}`, "UNKNOWN")
	test("arch.mirrors", `[{"position":1,"active":true,"delay_seconds":90,"completion":1}]`, `[{"position":1,"active":true,"delay_seconds":3601,"completion":0.5}]`)
	test("arch.initramfs", `[{"name":"linux","image":true,"older":false}]`, `[{"name":"linux","image":false,"older":false}]`)
	test("arch.reboot", `{"running":"1","installed":["1","2"]}`, `{"running":"1","installed":["2"]}`)
	check("arch.kernel", `{"running":"1","installed":["2"]}`, "INFO")
	check("arch.cache", `{"archives":2,"bytes":4096}`, "INFO")
	check("arch.keyring", `{"version":"20261204-1","age_days":1}`, "INFO")
	check("arch.keyring", `{"version":"20261204-1","age_days":121}`, "WARN")
	for _, id := range []string{"arch.cache", "arch.keyring", "arch.kernel"} {
		check(id, "", "UNKNOWN")
	}
}
