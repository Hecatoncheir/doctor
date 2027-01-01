package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Category: "system", Profiles: []string{"system"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 60}, Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":  "System services",
			"empty": "Service data unavailable",
			"ok":    "No failed services",
			"fail":  "Failed services \u00b7 {0} \u00b7 {1}",
		}},
		Run:         check,
		ID:          "system.services",
		Name:        "Системные службы",
		Version:     "1.1.0",
		Recommended: true,
		Platforms:   []string{"linux", "windows", "darwin"},
		Requires:    []string{"system.failed"},
	})
}

func check(in sdk.Input) sdk.Result {
	names, err := sdk.Fact[[]string](in, "system.failed")
	if err != nil {
		return sdk.Unknown(in.Text("empty", "Нет данных о службах"))
	}
	if len(names) == 0 {
		return sdk.Pass(in.Text("ok", "Служб с ошибками нет"))
	}
	return sdk.Fail(in.Text("fail", "С ошибками — {0}. {1}", fmt.Sprint(len(names)), strings.Join(names[:min(len(names), 5)], ", ")))
}
