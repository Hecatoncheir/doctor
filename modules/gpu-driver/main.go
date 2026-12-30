package main

import (
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.driver", Name: "Драйвер GPU", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"gpu.devices"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},

		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "GPU driver", "missing": "Driver unavailable", "mismatch": "NVIDIA kernel and NVML versions differ", "unverified": "NVML version comparison unavailable"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	devices, _ := sdk.Fact[[]sdk.GPU](in, "gpu.devices")
	r := sdk.Info("")
	for _, d := range devices {
		line := d.Driver
		switch {
		case d.Driver == "":
			line = in.Text("missing", "Драйвер недоступен")
			if r.Status != "WARN" {
				r = summarize(r, "UNKNOWN", line)
			}
		case d.Driver == "nvidia":
			line += " " + d.Kernel + " · NVML " + d.NVML
			if d.Kernel == "" || d.NVML == "" {
				line += " · " + in.Text("unverified", "Нельзя сверить версии с NVML")
				if r.Status != "WARN" {
					r = summarize(r, "UNKNOWN", line)
				}
			} else if d.Kernel != d.NVML {
				r = summarize(r, "WARN", in.Text("mismatch", "Версии модуля NVIDIA и NVML не совпадают"))
			}
		}
		if r.Message == "" {
			r.Message = line
		}
		r.Details = append(r.Details, d.PCI+" · "+line)
	}
	if len(devices) == 0 {
		return sdk.Unknown(in.Text("missing", "Драйвер недоступен"))
	}
	return r
}

func summarize(r sdk.Result, status, message string) sdk.Result {
	r.Status = status
	r.Message = message
	return r
}
