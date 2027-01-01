package main

import (
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "graphics.opengl", Name: "Рендерер OpenGL", Version: "1.1.0", Category: "graphics",
		Platforms: []string{"linux"}, Requires: []string{"graphics.opengl", "graphics.display"}, Profiles: []string{"hardware", "gaming"},

		Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":         "OpenGL renderer",
			"missing":      "GLX renderer unavailable. Check access to the X11 display",
			"display":      "DISPLAY is unset. Run Doctor from a graphical terminal for GLX",
			"tool.glxinfo": "Identify the OpenGL renderer via GLX",
			"software":     "Software rendering",
		}},
		Tools: []sdk.Tool{{Binary: "glxinfo", Description: "Определить рендерер OpenGL через GLX", Packages: map[string]string{"arch": "mesa-utils"}}},
		Run:   check,
	})
}

func check(in sdk.Input) sdk.Result {
	values, _ := sdk.Fact[[]string](in, "graphics.opengl")
	if len(values) == 0 {
		if display, err := sdk.Fact[map[string]bool](in, "graphics.display"); err == nil && !display["x11"] {
			return sdk.Unknown(in.Text("display", "DISPLAY не задан. Для проверки GLX запустите Doctor из графического терминала"))
		}
		return sdk.Unknown(in.Text("missing", "Рендерер GLX недоступен. Проверьте доступ к дисплею X11"))
	}
	name := strings.ToLower(values[0])
	if strings.Contains(name, "llvmpipe") || strings.Contains(name, "softpipe") {
		return sdk.Warn(in.Text("software", "Программный рендеринг") + " · " + values[0])
	}
	return sdk.Info("GLX · " + values[0])
}
