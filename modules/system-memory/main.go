package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Run:         check,
		ID:          "system.memory",
		Name:        "Оперативная память",
		Version:     "1.0.0",
		Recommended: true,
		Platforms:   []string{"linux"},
		Requires:    []string{"system.memory"},
	})
}

func check(in sdk.Input) sdk.Result {
	c, err := sdk.Fact[sdk.Capacity](in, "system.memory")
	if err != nil || c.Total == 0 || c.Available > c.Total {
		return sdk.Unknown("Объём памяти недоступен")
	}
	status := "PASS"
	if c.Available < c.Total/20 {
		status = "WARN"
	}
	return sdk.Result{Status: status, Message: fmt.Sprintf("Доступно %.1f ГиБ из %.1f ГиБ", float64(c.Available)/(1<<30), float64(c.Total)/(1<<30))}
}
