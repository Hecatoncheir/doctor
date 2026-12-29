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
		Version:   "1.0.0",
		Platforms: []string{"linux"},
		Requires:  []string{"hardware.temperatures"},
		Tools: []sdk.Tool{{
			Binary:      "sensors",
			Description: "Читать показания температурных датчиков",
			Packages:    map[string]string{"arch": "lm_sensors"},
		}},
	})
}

func check(in sdk.Input) sdk.Result {
	values, err := sdk.Fact[[]float64](in, "hardware.temperatures")
	if err != nil || len(values) == 0 {
		return sdk.Unknown("Нет показаний температуры")
	}
	peak := values[0]
	for _, v := range values {
		peak = max(peak, v)
	}
	return sdk.Info(fmt.Sprintf("Максимум %.1f °C, всего показаний — %d", peak, len(values)))
}
