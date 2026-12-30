package main

import "github.com/Hecatoncheir/doctor/sdk"

func main() {
	sdk.Register(sdk.Check{
		Category: "packages", Profiles: []string{"arch"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 900}, Execution: &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":  "Arch package database",
			"empty": "No pacman data",
			"fail":  "pacman -Dk failed. Check its output",
			"ok":    "pacman -Dk succeeded",
		}},
		Run:         check,
		ID:          "packages.arch",
		Name:        "База пакетов Arch",
		Version:     "1.1.0",
		Recommended: true,
		Platforms:   []string{"arch"},
		Requires:    []string{"packages.arch"},
	})
}

func check(in sdk.Input) sdk.Result {
	a, err := sdk.Fact[sdk.ArchPackages](in, "packages.arch")
	if err != nil {
		return sdk.Unknown(in.Text("empty", "Нет данных pacman"))
	}
	if a.Code != 0 {
		return sdk.Fail(in.Text("fail", "pacman -Dk завершился с ошибкой. Проверьте вывод pacman -Dk"))
	}
	message := in.Text("ok", "pacman -Dk прошёл успешно")
	if a.Yay != "" {
		message += " · " + a.Yay
	}
	return sdk.Pass(message)
}
