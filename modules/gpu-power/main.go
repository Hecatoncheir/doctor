package main

import (
	"github.com/Hecatoncheir/doctor/internal/gpucheck"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.power", Name: "Потребление GPU", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"gpu.telemetry"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 3},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "GPU power", "missing": "No GPU power readings", "unit": "W"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	return gpucheck.Readings(in, func(v sdk.GPUReading, key string) sdk.Result {
		if v.Power == nil || *v.Power < 0 {
			return sdk.Result{}
		}
		return gpucheck.Gauge(key+".power", v.PCI, in.Text("unit", "Вт"), *v.Power, v.Limit)
	})
}
