package sdk

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFact(t *testing.T) {
	input := Input{Facts: map[string]json.RawMessage{"space": []byte(`{"total":23,"available":0}`)}}
	c, err := Fact[Capacity](input, "space")
	if err != nil || c.Total != 23 || c.Available != 0 {
		t.Fatal(c, err)
	}
	if _, err := Fact[Capacity](input, "missing"); err == nil {
		t.Fatal("пропущенный факт принят за ноль")
	}
}

func TestManifestVersions(t *testing.T) {
	check := Check{ID: "example.version", Name: "Версии", Version: "3.2.1"}
	manifest := check.Manifest()
	if manifest.API != 1 || manifest.Version != "3.2.1" {
		t.Fatalf("версия проверки и версия протокола должны быть независимыми: %+v", manifest)
	}
}

func TestOptionalDetails(t *testing.T) {
	r := Info("тест")
	data, err := json.Marshal(r)
	if err != nil || string(data) != `{"status":"INFO","message":"тест"}` {
		t.Fatal(string(data), err)
	}
	r.Details = []string{"строка"}
	data, err = json.Marshal(r)
	if err != nil || !strings.Contains(string(data), `"details":["строка"]`) {
		t.Fatal(string(data), err)
	}
}

func TestMessages(t *testing.T) {
	in := Input{Messages: map[string]string{"test": "{1} · {0} · 100%"}}
	if got := in.Text("test", "", "{1}", "hello"); got != "hello · {1} · 100%" {
		t.Fatal(got)
	}
	if got := in.Text("missing", "Всего {0}", "19"); got != "Всего 19" {
		t.Fatal(got)
	}
}

func TestScheduleMetadata(t *testing.T) {
	c := Check{Category: "cpu", Profiles: []string{"performance"}, Monitoring: &Monitoring{Supported: true, Interval: 2}, Execution: &Execution{Cost: "light"}}
	m := c.Manifest()
	if m.API != 1 || m.Category != "cpu" || m.Profiles[0] != "performance" || m.Monitoring.Interval != 2 || m.Execution.Cost != "light" {
		t.Fatal(m)
	}
	v := Percent("cpu", "CPU", 0)
	if *v.Min != 0 || *v.Max != 100 || v.Value != 0 || v.Kind != "gauge" {
		t.Fatal(v)
	}
}

func TestMetricValue(t *testing.T) {
	var v Metric
	for _, input := range []string{`{"value":null}`, `{}`} {
		if json.Unmarshal([]byte(input), &v) == nil {
			t.Fatal(input)
		}
	}
	if err := json.Unmarshal([]byte(`{"key":"v","value":0,"kind":"gauge"}`), &v); err != nil || v.Key != "v" || v.Value != 0 {
		t.Fatal(v, err)
	}
}
