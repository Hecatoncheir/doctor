package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
	"github.com/google/jsonschema-go/jsonschema"
)

func schema(t *testing.T, name string) *jsonschema.Resolved {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("schemas", "v1", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec jsonschema.Schema
	if err = json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	resolved, err := spec.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}
func validateJSON(t *testing.T, s *jsonschema.Resolved, v any) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var value any
	if err = json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	if err = s.Validate(value); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
}

func TestWASIContract(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	if len(a.Errors) != 0 {
		t.Fatal(a.Errors)
	}
	describe := schema(t, "manifest")
	input := schema(t, "input")
	result := schema(t, "result")
	in := sdk.Input{OS: "linux", Arch: "amd64", Distro: "arch", Facts: map[string]json.RawMessage{
		"storage.space":         []byte(`{"total":100,"available":50}`),
		"system.memory":         []byte(`{"total":100,"available":90}`),
		"storage.nvme":          []byte(`{"Devices":[{}]}`),
		"system.failed":         []byte("[]"),
		"packages.arch":         []byte(`{"code":0,"yay":""}`),
		"hardware.temperatures": []byte("[35]"),
	}}
	validateJSON(t, input, in)
	for _, entry := range a.Entries {
		validateJSON(t, describe, entry.Manifest)
		validateJSON(t, result, a.Engine.Check(t.Context(), entry.Module, in))
	}
	if result.Validate(map[string]any{"status": "ERROR", "message": "ошибка"}) == nil {
		t.Fatal("ERROR зарезервирован для хоста")
	}
	if describe.Validate(map[string]any{"api": 2, "name": "x", "id": "x.y", "version": "1"}) == nil {
		t.Fatal("несовместимая версия API")
	}
}
