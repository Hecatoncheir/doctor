package host

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSensors(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "nvme0")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{"address": "0000:01:00.0\n", "model": "Test SSD  "} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	data := []byte(`{"nvme-pci-0100":{"Adapter":"PCI","Sensor 2":{"temp3_input":72.5,"temp3_crit":95,"other":"x"}},
 "cpu":{"Sensor 2":{"temp2_input":0,"temp1_input":null,"fan1_input":3000,"temp2_max":100}}}`)
	values, err := parseSensors(data, chipModels(root))
	if err != nil || len(values) != 2 || values[0].Chip != "cpu" || values[0].Celsius != 0 || values[1].Device != "Test SSD" || values[1].Label != "Sensor 2" || values[1].Celsius != 72.5 {
		t.Fatal(values, err)
	}
	if values[1].Max != nil || values[1].Critical == nil || *values[1].Critical != 95 || values[0].Max == nil || *values[0].Max != 100 {
		t.Fatal(values, err)
	}
	if _, err = parseSensors([]byte("{"), nil); err == nil {
		t.Fatal("неверный JSON")
	}
}

func TestSMARTData(t *testing.T) {
	for data, want := range map[string]string{`{"error":"Permission denied"}`: "permission", `{"media_errors":-1}`: "invalid", "{": "invalid", "null": "invalid", "{}": "invalid"} {
		if _, code := decodeSMART([]byte(data)); code != want {
			t.Fatal(data, code)
		}
	}
	log, code := decodeSMART([]byte(`{"critical_warning":0,"percent_used":23,"media_errors":18446744073709551616}`))
	if code != "" || *log.Warning != 0 || *log.Used != 23 || log.MediaErrors.String() != "18446744073709551616" || log.Spare != nil {
		t.Fatal(log, code)
	}
}
