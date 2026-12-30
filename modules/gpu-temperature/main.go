package main

import (
	"github.com/Hecatoncheir/doctor/internal/gpucheck"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.temperature", Name: "Температура GPU", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"gpu.telemetry"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 3},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "GPU temperature", "missing": "No GPU temperature", "limit": "Slowdown threshold reached"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	return gpucheck.Readings(in, func(v sdk.GPUReading, key string) sdk.Result {
		if v.Temperature == nil {
			return sdk.Result{}
		}
		r := gpucheck.Gauge(key+".temperature", v.PCI, "°C", *v.Temperature, v.Slowdown)
		if v.Slowdown != nil && *v.Slowdown > 0 && *v.Temperature >= *v.Slowdown {
			r.Status = "WARN"
			r.Message += " · " + in.Text("limit", "Достигнут порог снижения частоты")
		}
		return r
	})
}
