package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

func TestHardwareWASM(t *testing.T) {
	ctx := t.Context()
	a := newTestApp(t)
	a.Scan(ctx, bundled, "", true)
	if len(a.Errors) != 0 {
		t.Fatal(a.Errors)
	}
	normal := `{"controller":"nvme0","model":"Drive","smart":{"critical_warning":0,"avail_spare":95,"spare_thresh":5,"percent_used":2,"media_errors":0}}`
	denied := `{"controller":"nvme1","error":"permission"}`
	check := func(id, fact, data, status, fragment string) {
		t.Helper()
		in := sdk.Input{OS: "linux", Arch: "amd64", Distro: "arch", Facts: map[string]json.RawMessage{fact: []byte(data)}}
		validateJSON(t, schema(t, "input"), in)
		for _, entry := range a.Entries {
			if entry.ID != id {
				continue
			}
			r := a.Engine.Check(ctx, entry.Module, in)
			validateJSON(t, schema(t, "result"), r)
			if r.Status != status || !strings.Contains(r.Message+" "+strings.Join(r.Details, " "), fragment) {
				t.Fatalf("%s: %+v", data, r)
			}
			return
		}
		t.Fatal("не найден модуль", id)
	}
	for _, test := range []struct{ data, status, fragment string }{
		{"[]", "SKIP", "не обнаружены"},
		{"[" + normal + "]", "PASS", "износ 2%"},
		{"[" + normal + "," + denied + "]", "UNKNOWN", "нет прав"},
		{`[{"controller":"nvme0","smart":{"critical_warning":0}}]`, "UNKNOWN", "неполные"},
		{`[{"controller":"nvme0","smart":{"critical_warning":4}}]`, "CRITICAL", "0x04"},
		{`[{"controller":"nvme0","smart":{"media_errors":10}}]`, "WARN", "ошибок носителя 10"},
		{`[{"controller":"nvme0","smart":{"percent_used":100}}]`, "WARN", "износ 100%"},
		{`[{"controller":"nvme0","smart":{"avail_spare":2,"spare_thresh":5}}]`, "WARN", "резерв 2%"},
	} {
		check("storage.nvme", "storage.nvme.smart", test.data, test.status, test.fragment)
	}
	check("hardware.sensors", "hardware.sensors", "[]", "UNKNOWN", "Нет показаний")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"foo","label":"A","celsius":43},{"chip":"bar","device":"SSD","label":"B","celsius":82}]`, "INFO", "Максимум 82.0 °C · SSD (bar) · B")
}
