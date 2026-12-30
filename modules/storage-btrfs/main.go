package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.btrfs", Name: "Состояние Btrfs", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.btrfs"}, Profiles: []string{"storage"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 1800},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":       "Btrfs health",
			"tool.btrfs": "Read Btrfs data",
			"missing":    "Btrfs data unavailable",
			"none":       "No mounted Btrfs",
			"partial":    "Incomplete Btrfs data",
			"ok":         "No Btrfs warnings found",
			"warn":       "Review device counters and scrub",
			"unknown":    "unavailable",
			"errors":     "device errors",
			"scrub":      "scrub errors",
		}},
		Tools: []sdk.Tool{{Binary: "btrfs", Description: "Получить сведения о Btrfs", Packages: map[string]string{"arch": "btrfs-progs"}}},
		Run:   check,
	})
}

func check(in sdk.Input) sdk.Result {
	volumes, err := sdk.Fact[[]sdk.BtrfsHealth](in, "storage.btrfs")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет данных Btrfs"))
	}
	if len(volumes) == 0 {
		return sdk.Skip(in.Text("none", "Нет смонтированных томов Btrfs"))
	}
	var details []string
	var warnings, partial bool
	for _, v := range volumes {
		missing := in.Text("unknown", "нет данных")
		status := v.Scrub
		if status == "" {
			status = missing
		}
		if v.ScrubErrors != nil && *v.ScrubErrors {
			warnings = true
			status += " · " + in.Text("scrub", "ошибки scrub")
		}
		if status == "canceled" || status == "cancelled" || status == "aborted" || status == "interrupted" {
			warnings = true
		}
		partial = partial || len(v.Errors) == 0 || v.Scrub == "" || v.ScrubErrors == nil
		var counters []string
		for _, k := range slices.Sorted(maps.Keys(v.Errors)) {
			if v.Errors[k] > 0 {
				warnings = true
			}
			counters = append(counters, fmt.Sprintf("%s %d", k, v.Errors[k]))
		}
		if len(counters) == 0 {
			counters = append(counters, missing)
		}
		details = append(details, v.Path+" · scrub · "+status, in.Text("errors", "Ошибки устройств")+" · "+strings.Join(counters, ", "))
	}
	r := sdk.Info(in.Text("ok", "Нет предупреждений Btrfs"))
	if warnings {
		r = sdk.Warn(in.Text("warn", "Проверьте счётчики устройств и scrub"))
	} else if partial {
		r = sdk.Unknown(in.Text("partial", "Данные Btrfs доступны не полностью"))
	}
	r.Details = details
	return r
}
