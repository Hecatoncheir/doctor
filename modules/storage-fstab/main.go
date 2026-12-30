package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.fstab", Name: "Монтирование из fstab", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.fstab"}, Profiles: []string{"storage"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 900},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":      "fstab mounts",
			"missing":   "Cannot read fstab or mountinfo",
			"empty":     "No local automatic mounts in fstab",
			"ok":        "Local mount entries verified",
			"unknown":   "Device identity unavailable",
			"mismatch":  "Different device mounted",
			"absent":    "Device not found",
			"invalid":   "Invalid entry",
			"unmounted": "Not mounted",
			"mounted":   "Mounted",
			"optional":  "Optional mount",
			"warn":      "Check local mount entries",
		}},

		Run: check,
	})
}

const (
	normal = iota
	optional
	unknown
	warning
)

func check(in sdk.Input) sdk.Result {
	rows, err := sdk.Fact[[]sdk.FstabEntry](in, "storage.fstab")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Не удалось прочитать fstab или mountinfo"))
	}
	if len(rows) == 0 {
		return sdk.Skip(in.Text("empty", "Нет локальных записей для автоматического монтирования"))
	}
	level := normal
	var details []string
	for _, v := range rows {
		severity, msg := assess(in, v)
		level = max(level, severity)
		if len(details) < 200 {
			details = append(details, fmt.Sprintf("#%d · %s · %s", v.Line, v.Path, msg))
		}
	}
	r := sdk.Pass(in.Text("ok", "Локальные записи соответствуют монтированиям"))
	switch level {
	case optional:
		r = sdk.Info(in.Text("optional", "Есть необязательные монтирования"))
	case unknown:
		r = sdk.Unknown(in.Text("unknown", "Не удалось сверить устройства"))
	case warning:
		r = sdk.Warn(in.Text("warn", "Проверьте локальные записи fstab"))
	}
	r.Details = details
	return r
}

func assess(in sdk.Input, v sdk.FstabEntry) (int, string) {
	switch {
	case v.Invalid:
		return warning, in.Text("invalid", "Некорректная запись")
	case v.Optional && !v.Mounted:
		return optional, in.Text("optional", "Необязательное монтирование")
	case v.Present == nil:
		return unknown, in.Text("unknown", "Не удалось сверить устройства")
	case !*v.Present:
		return warning, in.Text("absent", "Устройство не найдено")
	case !v.Mounted:
		return warning, in.Text("unmounted", "Не смонтировано")
	case v.Matches == nil:
		return unknown, in.Text("unknown", "Не удалось сверить устройства")
	case !*v.Matches:
		return warning, in.Text("mismatch", "Смонтировано другое устройство")
	default:
		return normal, in.Text("mounted", "Смонтировано")
	}
}
