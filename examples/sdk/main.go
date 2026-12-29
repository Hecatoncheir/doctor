// Пример проверки, которая читает факт хоста через SDK.
package main

import "github.com/Hecatoncheir/doctor/sdk"

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.reserve", Name: "Резерв для сборки", Version: "1.0.0",
		Requires: []string{"storage.space"},
		Run:      check,
	})
}

func check(in sdk.Input) sdk.Result {
	disk, err := sdk.Fact[sdk.Capacity](in, "storage.space")
	if err != nil {
		return sdk.Unknown(err.Error())
	}
	if disk.Available < 20<<30 {
		return sdk.Warn("Для сборки нужно 20 ГиБ")
	}
	return sdk.Pass("Для сборки достаточно места")
}
