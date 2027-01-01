package main

import (
	"encoding/json"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func factCheck(t *testing.T) func(string, string, string) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	input, result := schema(t, "input"), schema(t, "result")
	return func(id, raw, status string) {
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
}
