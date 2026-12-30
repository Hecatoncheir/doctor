package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Run:       check,
		ID:        "hardware.sensors",
		Name:      "Датчики температуры",
		Version:   "1.1.0",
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
		return sdk.Unknown("Нет показаний температуры")
	}
	peak := values[0]
	details := make([]string, 0, len(values))
	for _, v := range values {
		if v.Celsius > peak.Celsius {
			peak = v
		}
		details = append(details, reading(v))
	}
	result := sdk.Info(fmt.Sprintf("Максимум %s · всего %d", reading(peak), len(values)))
	result.Details = details
	return result
}
