package main

import "github.com/Hecatoncheir/doctor/sdk"

func main() {
	sdk.Register(sdk.Check{
		Run:         check,
		ID:          "packages.arch",
		Name:        "База пакетов Arch",
		Version:     "1.0.0",
		Recommended: true,
		Platforms:   []string{"arch"},
		Requires:    []string{"packages.arch"},
	})
}

func check(in sdk.Input) sdk.Result {
	a, err := sdk.Fact[sdk.ArchPackages](in, "packages.arch")
	if err != nil {
		return sdk.Unknown("Нет данных pacman")
	}
	if a.Code != 0 {
		return sdk.Fail("pacman -Dk завершился с ошибкой. Проверьте вывод pacman -Dk")
	}
	message := "pacman -Dk прошёл успешно"
	if a.Yay != "" {
		message += " · " + a.Yay
	}
	return sdk.Pass(message)
}
