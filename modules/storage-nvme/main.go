package main

import (
	"encoding/json"
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Run:         check,
		ID:          "storage.nvme",
		Name:        "Устройства NVMe",
		Version:     "1.0.0",
		Recommended: true,
		Platforms:   []string{"linux"},
		Requires:    []string{"storage.nvme"},
		Tools: []sdk.Tool{{
			Binary:      "nvme",
			Description: "Получить список устройств NVMe",
			Packages:    map[string]string{"arch": "nvme-cli"},
		}},
	})
}

func check(in sdk.Input) sdk.Result {
	type inventory struct{ Devices []json.RawMessage }
	data, err := sdk.Fact[inventory](in, "storage.nvme")
	if err != nil || len(data.Devices) == 0 {
		return sdk.Unknown("nvme не вернул устройства. Проверьте доступ к ним")
	}
	return sdk.Info(fmt.Sprintf("Записей в списке nvme — %d", len(data.Devices)))
}
