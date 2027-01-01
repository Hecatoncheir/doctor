package main

import (
	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "graphics.vulkan", Name: "Устройства Vulkan", Version: "1.1.0", Category: "graphics",
		Platforms: []string{"linux"}, Requires: []string{"graphics.vulkan", "graphics.display"}, Profiles: []string{"hardware", "gaming"},

		Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":    "Vulkan devices",
			"tool":    "vulkaninfo not found (vulkan-tools)",
			"query":   "vulkaninfo --summary failed",
			"display": "DISPLAY and WAYLAND_DISPLAY are unset. Window system integration may be unavailable",
			"missing": "No devices reported by vulkaninfo --summary",
		}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, _ := sdk.Fact[facts.Vulkan](in, "graphics.vulkan")
	r := sdk.Unknown(in.Text("missing", "Нет данных об устройствах от vulkaninfo --summary"))
	switch v.Error {
	case "missing":
		r = sdk.Unknown(in.Text("tool", "Не найдена утилита vulkaninfo (пакет vulkan-tools)"))
	case "query":
		r = sdk.Unknown(in.Text("query", "Не удалось выполнить vulkaninfo --summary"))
	}
	if len(v.Devices) > 0 {
		r = sdk.Info(v.Devices[0])
		r.Details = v.Devices
	} else if display, err := sdk.Fact[map[string]bool](in, "graphics.display"); err == nil && !display["x11"] && !display["wayland"] {
		r.Details = append(r.Details, in.Text("display", "DISPLAY и WAYLAND_DISPLAY не заданы. Вывод на экран может быть недоступен"))
	}
	for _, name := range v.ICDs {
		r.Details = append(r.Details, "ICD · "+name)
	}
	return r
}
