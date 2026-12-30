package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "graphics.displays", Name: "Дисплеи", Version: "1.0.0", Category: "graphics",
		Platforms: []string{"linux"}, Requires: []string{"graphics.displays"}, Profiles: []string{"hardware", "gaming"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 300},
		Execution:    &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {"name": "Displays", "missing": "No display data", "virtual": "Logical XWayland modes may differ from physical modes", "drm": "Connected ports only"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, _ := sdk.Fact[sdk.Displays](in, "graphics.displays")
	if len(v.Outputs) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных о дисплеях"))
	}
	r := sdk.Info(fmt.Sprintf("%s · %d", v.Source, len(v.Outputs)))
	r.Details = v.Outputs
	switch v.Source {
	case "XWayland":
		r.Details = append(r.Details, in.Text("virtual", "Режимы XWayland могут отличаться от физических"))
	case "DRM":
		r.Details = append(r.Details, in.Text("drm", "Показаны только подключённые разъёмы"))
	}
	return r
}
