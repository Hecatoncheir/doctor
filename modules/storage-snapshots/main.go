package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.snapshots", Name: "Снимки Btrfs", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.snapshots"}, Profiles: []string{"storage"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 1800},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":       "Btrfs snapshots",
			"tool.btrfs": "Read Btrfs data",
			"missing":    "Snapshot list unavailable",
			"none":       "No mounted Btrfs",
			"partial":    "Incomplete snapshot list",
			"count":      "Snapshots",
			"exclusive":  "Exclusive per snapshot, summed",
			"unknown":    "Exclusive size unavailable",
			"unit":       "GiB",
		}},
		Tools: []sdk.Tool{{Binary: "btrfs", Description: "Получить сведения о Btrfs", Packages: map[string]string{"arch": "btrfs-progs"}}},
		Run:   check,
	})
}

func check(in sdk.Input) sdk.Result {
	volumes, err := sdk.Fact[[]sdk.Snapshots](in, "storage.snapshots")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Список снимков недоступен"))
	}
	if len(volumes) == 0 {
		return sdk.Skip(in.Text("none", "Нет смонтированных томов Btrfs"))
	}
	var details []string
	total, known := 0, 0
	for _, v := range volumes {
		if v.Count == nil {
			details = append(details, v.Path+" · "+in.Text("missing", "Список снимков недоступен"))
			continue
		}
		known++
		total += *v.Count
		size := in.Text("unknown", "Нет данных об эксклюзивном объёме")
		if v.Exclusive != nil {
			size = fmt.Sprintf("%s %.2f %s", in.Text("exclusive", "Сумма эксклюзивных объёмов"), float64(*v.Exclusive)/(1<<30), in.Text("unit", "ГиБ"))
		}
		details = append(details, fmt.Sprintf("%s · %d · %s", v.Path, *v.Count, size))
	}
	label := in.Text("count", "Снимки")
	r := sdk.Unknown(in.Text("partial", "Список снимков доступен не полностью"))
	if known == len(volumes) {
		r = sdk.Info(fmt.Sprintf("%s · %d", label, total))
		r.Metrics = []sdk.Metric{{Key: "snapshots.count", Label: label, Kind: "gauge", Value: float64(total)}}
	}
	r.Details = details
	return r
}
