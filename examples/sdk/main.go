// Пример проверки, которая читает факт хоста через SDK.
package main

import (
	_ "embed"
	"encoding/json"

	"github.com/Hecatoncheir/doctor/sdk"
)

//go:embed translations.json
var dictionary []byte

func main() {
	var translations sdk.Translations
	if err := json.Unmarshal(dictionary, &translations); err != nil {
		panic(err)
	}
	sdk.Register(sdk.Check{
		Translations: translations,
		ID:           "storage.reserve", Name: "Резерв для сборки", Version: "1.0.0",
		Requires: []string{"storage.space"},
		Run:      check,
	})
}

func check(in sdk.Input) sdk.Result {
	disk, err := sdk.Fact[sdk.Capacity](in, "storage.space")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет данных о диске"))
	}
	if disk.Available < 20<<30 {
		return sdk.Warn(in.Text("low", "Для сборки нужно 20 ГиБ"))
	}
	return sdk.Pass(in.Text("ok", "Для сборки достаточно места"))
}
