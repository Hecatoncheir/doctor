package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.large", Name: "Крупные каталоги в домашней папке", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.large"}, Profiles: []string{"storage", "deep"},

		Execution: &sdk.Execution{Cost: "heavy"},
		Translations: sdk.Translations{"en": {
			"name":    "Largest home directories",
			"missing": "Directory information unavailable",
			"summary": "Home directories",
			"skipped": "Skipped entries",
			"unit":    "GiB",
			"space":   "Allocated space",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.DiskUsage](in, "storage.large")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет данных о каталогах"))
	}
	unit := in.Text("unit", "ГиБ")
	size := float64(v.Bytes) / (1 << 30)
	r := sdk.Info(fmt.Sprintf("%s · %d · %.2f %s", in.Text("summary", "Каталоги в домашней папке"), v.Count, size, unit))
	r.Metrics = []sdk.Metric{{Key: "directories", Label: in.Text("space", "Выделено"), Value: size, Unit: unit, Kind: "gauge"}}
	for _, item := range v.Largest {
		r.Details = append(r.Details, fmt.Sprintf("%.2f %s · %s", float64(item.Bytes)/(1<<30), unit, item.Label))
	}
	if v.Skipped > 0 {
		r.Details = append(r.Details, fmt.Sprintf("%s · %d", in.Text("skipped", "Пропущено объектов"), v.Skipped))
	}
	return r
}
