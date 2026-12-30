package main

import (
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "graphics.session", Name: "Графический сеанс", Version: "1.0.0", Category: "graphics",
		Platforms: []string{"linux"}, Requires: []string{"graphics.session"}, Profiles: []string{"hardware", "gaming"},

		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "Graphics session", "missing": "Session type unavailable"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	name, _ := sdk.Fact[string](in, "graphics.session")
	switch name {
	case "wayland":
		return sdk.Info("Wayland")
	case "x11":
		return sdk.Info("X11")
	case "tty":
		return sdk.Info("TTY")
	}
	return sdk.Unknown(in.Text("missing", "Тип сеанса неизвестен"))
}
