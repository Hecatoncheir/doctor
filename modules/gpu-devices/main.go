package main

import (
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.devices", Name: "Видеокарты", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"gpu.devices"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},

		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "Graphics devices", "missing": "No PCI display devices"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	devices, _ := sdk.Fact[[]sdk.GPU](in, "gpu.devices")
	if len(devices) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных о видеокартах PCI"))
	}
	r := sdk.Info("")
	for _, d := range devices {
		name := strings.TrimSpace(d.Vendor + " " + strings.TrimPrefix(d.Model, d.Vendor+" "))
		if r.Message == "" {
			r.Message = name
		}
		r.Details = append(r.Details, d.PCI+" · "+name)
	}
	return r
}
