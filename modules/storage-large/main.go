package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.large", Name: "Крупные каталоги в домашней папке", Version: "1.1.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.large"}, Profiles: []string{"storage", "deep"},

		Execution: &sdk.Execution{Cost: "heavy"},
		Translations: sdk.Translations{"en": {
			"name":    "Largest home directories",
			"missing": "Directory information unavailable",
			"summary": "Home directories",
			"skipped": "Skipped entries",
			"unit":    "GiB",
			"nested":  "Largest subdirectories by depth (included in parent totals)",
			"space":   "Allocated space",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[facts.DiskUsage](in, "storage.large")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет данных о каталогах"))
	}
	unit := in.Text("unit", "ГиБ")
	size := float64(v.Bytes) / (1 << 30)
	r := sdk.Info(fmt.Sprintf("%s · %d · %.2f %s", in.Text("summary", "Каталоги в домашней папке"), v.Count, size, unit))
	r.Metrics = []sdk.Metric{{Key: "directories", Label: in.Text("space", "Выделено"), Value: size, Unit: unit, Kind: "gauge"}}
	appendItems := func(items []sdk.DiskItem) {
		for _, item := range items {
			r.Details = append(r.Details, fmt.Sprintf("%.2f %s · %s", float64(item.Bytes)/(1<<30), unit, item.Label))
		}
	}
	appendItems(v.Largest)
	if len(v.Nested) > 0 {
		r.Details = append(r.Details, in.Text("nested", "Крупные подкаталоги по уровням (уже учтены в родительских папках)"))
		appendItems(v.Nested)
	}
	if v.Skipped > 0 {
		r.Details = append(r.Details, fmt.Sprintf("%s · %d", in.Text("skipped", "Пропущено объектов"), v.Skipped))
	}
	return r
}
