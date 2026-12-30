package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Category: "hardware", Profiles: []string{"hardware", "performance"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 3}, Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":         "Temperature sensors",
			"tool.sensors": "Read temperature sensors",
			"empty":        "No temperature readings",
			"peak":         "Maximum {0} \u00b7 total {1}",
		}},
		Run:       check,
		ID:        "hardware.sensors",
		Name:      "Датчики температуры",
		Version:   "1.2.0",
		Platforms: []string{"linux"},
		Requires:  []string{"hardware.sensors"},
		Tools: []sdk.Tool{{
			Binary:      "sensors",
			Description: "Читать показания температурных датчиков",
			Packages:    map[string]string{"arch": "lm_sensors"},
		}},
	})
}

func reading(t sdk.Temperature) string {
	device := t.Chip
	if t.Device != "" {
		device = t.Device + " (" + t.Chip + ")"
	}
	return fmt.Sprintf("%.1f °C · %s · %s", t.Celsius, device, t.Label)
}

func check(in sdk.Input) sdk.Result {
	values, err := sdk.Fact[[]sdk.Temperature](in, "hardware.sensors")
	if err != nil || len(values) == 0 {
		return sdk.Unknown(in.Text("empty", "Нет показаний температуры"))
	}
	peak := values[0]
	details := make([]string, 0, len(values))
	for _, v := range values {
		if v.Celsius > peak.Celsius {
			peak = v
		}
		details = append(details, reading(v))
	}
	result := sdk.Info(in.Text("peak", "Максимум {0} · всего {1}", reading(peak), fmt.Sprint(len(values))))
	result.Details = details
	return result
}
