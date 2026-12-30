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
