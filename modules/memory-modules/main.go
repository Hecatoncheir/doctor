package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "memory.modules", Name: "Модули памяти", Version: "1.0.0", Category: "memory",
		Platforms: []string{"linux"}, Requires: []string{"memory.modules"}, Profiles: []string{"hardware"},

		Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":       "Memory modules",
			"missing":    "SMBIOS memory data unavailable",
			"unit":       "GiB",
			"speed":      "MT/s",
			"configured": "Configured",
			"rated":      "Rated",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[[]sdk.DIMM](in, "memory.modules")
	if err != nil || len(v) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет доступа к SMBIOS или данным модулей памяти"))
	}
	r := sdk.Info("")
	var total uint64
	unit, speed := in.Text("unit", "ГиБ"), in.Text("speed", "МТ/с")
	for _, d := range v {
		total += d.Size
		line := fmt.Sprintf("%s · %s %.1f %s", d.Slot, d.Type, float64(d.Size)/(1<<30), unit)
		if d.Speed > 0 {
			line += fmt.Sprintf(" · %s %d %s", in.Text("rated", "Номинал"), d.Speed, speed)
		}
		if d.Configured > 0 {
			line += fmt.Sprintf(" · %s %d %s", in.Text("configured", "Настроено"), d.Configured, speed)
		}
		r.Details = append(r.Details, line)
	}
	r.Message = fmt.Sprintf("DIMM · %d · %.1f %s", len(v), float64(total)/(1<<30), unit)
	return r
}
