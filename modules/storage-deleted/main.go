package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.deleted", Name: "Открытые удалённые файлы", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.deleted"}, Profiles: []string{"storage"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 300},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":    "Open deleted files",
			"missing": "Descriptor data unavailable",
			"summary": "Open deleted files",
			"skipped": "Processes not inspected",
			"unit":    "MiB",
			"space":   "Allocated space",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.DiskUsage](in, "storage.deleted")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет данных о дескрипторах"))
	}
	size := float64(v.Bytes) / (1 << 20)
	unit := in.Text("unit", "МиБ")
	r := sdk.Info(fmt.Sprintf("%s · %d · %.1f %s", in.Text("summary", "Открытых удалённых файлов"), v.Count, size, unit))
	r.Metrics = []sdk.Metric{{Key: "deleted", Label: in.Text("space", "Выделено"), Value: size, Unit: unit, Kind: "gauge"}}
	for _, item := range v.Largest {
		r.Details = append(r.Details, fmt.Sprintf("%s · %.2f %s", item.Label, float64(item.Bytes)/(1<<20), unit))
	}
	if v.Skipped > 0 {
		r.Details = append(r.Details, fmt.Sprintf("%s · %d", in.Text("skipped", "Недоступных процессов"), v.Skipped))
	}
	return r
}
