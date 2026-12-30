package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/internal/gpucheck"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.usage", Name: "Загрузка GPU", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"gpu.telemetry"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 3},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "GPU usage", "missing": "No GPU utilization data"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	return gpucheck.Readings(in, func(v sdk.GPUReading, key string) sdk.Result {
		if v.Usage == nil || *v.Usage < 0 || *v.Usage > 100 {
			return sdk.Result{}
		}
		r := sdk.Info(fmt.Sprintf("%.0f %%", *v.Usage))
		r.Metrics = []sdk.Metric{sdk.Percent(key+".usage", v.PCI, *v.Usage)}
		return r
	})
}
