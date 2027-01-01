package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLegacySelectionsRoundTrip(t *testing.T) {
	for _, raw := range []string{
		`{"all":true,"selected":{"cpu.usage":false}}`,
		`{"selected":{"system.memory":true,"cpu.usage":false}}`,
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.json")
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		a := App{Config: path}
		for pass := range 2 {
			if err := a.Read(); err != nil {
				t.Fatal(err)
			}
			if a.Settings.Enabled(testEntry("cpu.usage", 0)) || !a.Settings.Enabled(testEntry("system.memory", 0)) || a.Settings.Network {
				t.Fatalf("потеряны настройки: %+v", a.Settings)
			}
			if pass == 0 {
				data, err := os.ReadFile(path)
				if err != nil || string(data) != raw {
					t.Fatal("чтение изменило файл")
				}
				s := a.Settings
				s.Language = "en"
				if err := a.Save(s); err != nil {
					t.Fatal(err)
				}
				a = App{Config: path}
			} else if a.Settings.Language != "en" {
				t.Fatal("настройки языка потеряны")
			}
		}
	}
}
