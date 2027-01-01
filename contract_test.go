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
		{`[{"controller":"nvme0","error":"permission"},{"controller":"nvme1","smart":{"critical_warning":1}}]`, "CRITICAL", "/dev/nvme0"},
		{`[{"controller":"nvme0","error":"timeout"}]`, "UNKNOWN", "низкой нагрузке"},
		{`[{"controller":"nvme0","error":"invalid"}]`, "UNKNOWN", "JSON"},
		{`[{"controller":"nvme0","error":"missing_tool"}]`, "UNKNOWN", "nvme-cli"},
		{`[{"controller":"nvme0","smart":{"critical_warning":0}}]`, "UNKNOWN", "неполные"},
		{`[{"controller":"nvme0","smart":{"critical_warning":4}}]`, "CRITICAL", "0x04"},
		{`[{"controller":"nvme0","smart":{"media_errors":10}}]`, "WARN", "ошибок носителя 10"},
		{`[{"controller":"nvme0","smart":{"percent_used":100}}]`, "WARN", "износ 100%"},
		{`[{"controller":"nvme0","smart":{"avail_spare":2,"spare_thresh":5}}]`, "WARN", "резерв 2%"},
	} {
		check("storage.nvme", "storage.nvme.smart", test.data, test.status, test.fragment)
	}
	check("storage.nvme", "storage.nvme.smart", `[{"controller":"nvme1","udisks_age_seconds":1801,"error":"stale"}]`, "UNKNOWN", "старше 30 минут")
	check("storage.nvme", "storage.nvme.smart", `[{"controller":"nvme1","udisks_age_seconds":10,"smart":{"critical_warning":0}}]`, "UNKNOWN", "UDisks2")
	check("hardware.pcie", "hardware.pcie", `[{"name":"pci","state":"bound"}]`, "INFO", "драйвер подключён")
	check("hardware.pcie", "hardware.pcie", `[{"name":"pci","state":"probe_failed"}]`, "WARN", "драйвер не запустился")
	check("arch.pacnew", "arch.pacnew", `{"total":1,"items":["locale.gen.pacnew"],"changes":["locale"]}`, "WARN", "сохраните включённые локали")
	check("system.kernel", "system.kernel", `[{"kind":"wifi","count":1,"first":"a","last":"b","boots_compared":2}]`, "WARN", "новая группа")
	check("system.kernel", "system.kernel", `[{"kind":"wifi","count":1,"first":"a","last":"b","boots_compared":0}]`, "WARN", "недоступны")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"cpu","label":"A","celsius":30,"alarm":true}]`, "WARN", "аппаратная тревога")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"nvme-a","label":"Sensor 2","celsius":81,"series":{"disk_busy":45}}]`, "INFO", "занятость диска 45.0")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"nvme-a","label":"Sensor 2","celsius":81,"series":{"previous":[{"age_ms":6000,"celsius":81},{"age_ms":12000,"celsius":81},{"age_ms":18000,"celsius":81},{"age_ms":24000,"celsius":81},{"age_ms":30000,"celsius":81}]}}]`, "WARN", "устойчивое превышение")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"cpu","label":"A","celsius":83,"max":83,"critical":92}]`, "WARN", "порог датчика")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"cpu","label":"A","celsius":92,"max":83,"critical":92}]`, "CRITICAL", "критический порог")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"nvme-a","label":"Composite","celsius":83,"max":85},{"chip":"nvme-a","label":"Sensor 2","celsius":81,"max":65261.85}]`, "WARN", "Sensor 2")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"nvme-pci-0100","label":"A","celsius":80,"max":65261.85}]`, "WARN", "ориентир Doctor")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"nvme-pci-0100","label":"A","celsius":79,"max":79}]`, "WARN", "порог датчика")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"nvme-pci-0100","label":"A","celsius":82,"max":85}]`, "INFO", "Максимум")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"nvme-pci-0100","label":"A","celsius":88},{"chip":"nvme-pci-0200","label":"B","celsius":82,"critical":82},{"chip":"cpu","label":"CPU","celsius":92}]`, "CRITICAL", "критический порог")
	check("hardware.sensors", "hardware.sensors", "[]", "UNKNOWN", "Нет показаний")
	check("hardware.sensors", "hardware.sensors", `[{"chip":"foo","label":"A","celsius":43},{"chip":"bar","device":"SSD","label":"B","celsius":82}]`, "INFO", "Максимум 82.0 °C · SSD (bar) · B")
}

func TestPerformanceModules(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	tests := []struct {
		id, raw, status string
		count           int
		value           float64
	}{
		{"cpu.usage", `{"before":{"cpu":{"busy":0,"total":20}},"after":{"cpu":{"busy":1,"total":24}}}`, "INFO", 1, 25},
		{"cpu.usage", `{"before":{"cpu":{"busy":0,"total":20}},"after":{"cpu":{"busy":0,"total":20}}}`, "UNKNOWN", 0, 0},
		{"system.pressure", `{"cpu.some":[1,2,3]}`, "UNKNOWN", 3, 1},
		{"system.pressure", `{}`, "UNKNOWN", 0, 0},
		{"cpu.load", `{"cpus":8,"averages":[1.25,1,2]}`, "INFO", 3, 1.25},
	}
	input, result := schema(t, "input"), schema(t, "result")
	for _, tc := range tests {
		found := false
		for _, e := range a.Entries {
			if e.ID != tc.id {
				continue
			}
			found = true
			in := sdk.Input{OS: "linux", Arch: "amd64", Facts: map[string]json.RawMessage{tc.id: []byte(tc.raw)}}
			validateJSON(t, input, in)
			r := a.Engine.Check(t.Context(), e.Module, in)
			validateJSON(t, result, r)
			if r.Status != tc.status || len(r.Metrics) != tc.count || tc.count > 0 && r.Metrics[0].Value != tc.value {
				t.Fatal(tc, r)
			}
		}
		if !found {
			t.Fatal(tc.id)
		}
	}
}

func TestHardwareProfiles(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	tests := map[string]string{
		"cpu.frequency":    `[{"policy":"policy0","current":2300000,"min":500000,"max":4000000}]`,
		"cpu.microcode":    `{"cpu0":"0x32"}`,
		"cpu.governor":     `{"policy0":"powersave"}`,
		"cpu.throttling":   `{"cpu0":"0","cpu1":"2"}`,
		"system.processes": `{"cpu":[{"pid":1,"name":"init","cpu":0.1,"rss":1}],"memory":[{"pid":1,"name":"init","cpu":0.1,"rss":1}]}`,
	}
	input, result := schema(t, "input"), schema(t, "result")
	for _, e := range a.Entries {
		raw, ok := tests[e.ID]
		if !ok {
			continue
		}
		in := sdk.Input{OS: "linux", Arch: "amd64", Facts: map[string]json.RawMessage{e.ID: []byte(raw)}}
		validateJSON(t, input, in)
		r := a.Engine.Check(t.Context(), e.Module, in)
		validateJSON(t, result, r)
		if r.Status != "INFO" {
			t.Fatal(e.ID, r)
		}
		delete(tests, e.ID)
	}
	if len(tests) > 0 {
		t.Fatal(tests)
	}
}
