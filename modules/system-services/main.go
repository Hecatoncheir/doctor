package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Run:         check,
		ID:          "system.services",
		Name:        "Системные службы",
		Version:     "1.0.0",
		Recommended: true,
		Platforms:   []string{"linux"},
		Requires:    []string{"system.failed"},
	})
}

func check(in sdk.Input) sdk.Result {
	names, err := sdk.Fact[[]string](in, "system.failed")
	if err != nil {
		return sdk.Unknown("Нет данных systemd")
	}
	if len(names) == 0 {
		return sdk.Pass("Служб в состоянии failed нет")
	}
	return sdk.Fail(fmt.Sprintf("С ошибками — %d. %s", len(names), strings.Join(names[:min(len(names), 5)], ", ")))
}
