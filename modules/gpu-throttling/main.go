package main

import (
	"strings"

	"github.com/Hecatoncheir/doctor/internal/gpucheck"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.throttling", Name: "Ограничения частот GPU", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"gpu.telemetry"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 3},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "GPU clock limits", "missing": "No clock event data", "none": "No active limits", "idle": "Idle", "thermal": "Thermal slowdown", "power": "Software power cap", "brake": "Hardware power brake", "hardware": "Hardware slowdown"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	return gpucheck.Readings(in, func(v sdk.GPUReading, key string) sdk.Result {
		if v.Reasons == nil {
			return sdk.Result{}
		}
		if len(v.Reasons) == 0 {
			return sdk.Info(in.Text("none", "Нет активных ограничений"))
		}
		r := sdk.Info("")
		var labels []string
		for _, reason := range v.Reasons {
			label := reason
			switch reason {
			case "gpu_idle":
				label = in.Text("idle", "Простой")
			case "sw_power_cap":
				label = in.Text("power", "Программный лимит мощности")
			case "hw_thermal_slowdown", "sw_thermal_slowdown":
				label = in.Text("thermal", "Ограничение по температуре")
				r.Status = "WARN"
			case "hw_power_brake_slowdown":
				label = in.Text("brake", "Аппаратный сигнал ограничения питания")
				r.Status = "WARN"
			case "hw_slowdown":
				label = in.Text("hardware", "Аппаратное снижение частоты")
				r.Status = "WARN"
			}
			labels = append(labels, label)
		}
		r.Message = strings.Join(labels, ", ")
		return r
	})
}
