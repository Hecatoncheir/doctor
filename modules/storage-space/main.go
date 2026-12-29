package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Run:         check,
		ID:          "storage.space",
		Name:        "Системный раздел",
		Version:     "1.0.0",
		Recommended: true,
		Requires:    []string{"storage.space"},
	})
}

func check(in sdk.Input) sdk.Result {
	c, err := sdk.Fact[sdk.Capacity](in, "storage.space")
	if err != nil || c.Total == 0 || c.Available > c.Total {
		return sdk.Unknown("Размер раздела недоступен")
	}
	percent := 100 * float64(c.Available) / float64(c.Total)
	status := "PASS"
	switch {
	case percent < 5:
		status = "CRITICAL"
	case percent < 10:
		status = "WARN"
	}
	return sdk.Result{Status: status, Message: fmt.Sprintf("Свободно %.1f ГиБ из %.1f ГиБ (%.1f %%)", float64(c.Available)/(1<<30), float64(c.Total)/(1<<30), percent)}
}
