package main

import (
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "graphics.vulkan", Name: "Устройства Vulkan", Version: "1.0.0", Category: "graphics",
		Platforms: []string{"linux"}, Requires: []string{"graphics.vulkan"}, Profiles: []string{"hardware", "gaming"},

		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "Vulkan devices", "missing": "No devices reported by vulkaninfo --summary"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, _ := sdk.Fact[sdk.Vulkan](in, "graphics.vulkan")
	r := sdk.Unknown(in.Text("missing", "Нет данных об устройствах от vulkaninfo --summary"))
	if len(v.Devices) > 0 {
		r = sdk.Info(v.Devices[0])
		r.Details = v.Devices
	}
	for _, name := range v.ICDs {
		r.Details = append(r.Details, "ICD · "+name)
	}
	return r
}
