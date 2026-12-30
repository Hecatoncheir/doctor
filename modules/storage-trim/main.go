package main

import (
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.trim", Name: "TRIM и fstrim.timer", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.trim"}, Profiles: []string{"storage"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 900},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":       "TRIM and fstrim.timer",
			"missing":    "TRIM data unavailable",
			"none":       "No mounted writable volumes",
			"na":         "Discard unavailable on these block devices",
			"active":     "Periodic TRIM scheduled",
			"failed":     "fstrim.service failure",
			"inactive":   "No active fstrim.timer or online discard detected",
			"online":     "Online discard enabled",
			"timer":      "Cannot read fstrim.timer status",
			"last":       "Last trigger",
			"next":       "Next trigger",
			"yes":        "Discard supported",
			"no":         "Discard unavailable",
			"unverified": "Discard support unknown",
		}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	f, err := sdk.Fact[sdk.Trim](in, "storage.trim")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет данных TRIM"))
	}
	if len(f.Volumes) == 0 {
		return sdk.Skip(in.Text("none", "Нет локальных разделов для записи"))
	}
	var details []string
	supported, online, unknown := 0, 0, 0
	for _, v := range f.Volumes {
		text := in.Text("no", "Discard недоступен")
		switch {
		case v.DiscardMax == nil:
			unknown++
			text = in.Text("unverified", "Поддержка discard неизвестна")
		case *v.DiscardMax > 0:
			supported++
			text = in.Text("yes", "Есть поддержка discard")
			if v.Online {
				online++
				text += " · " + in.Text("online", "Включён discard при работе")
			}
		}
		details = append(details, v.Path+" · "+v.Device+" · "+text)
	}
	r := assess(in, f, supported, online, unknown)
	r.Details = append(details, timerDetails(in, f)...)
	return r
}

func assess(in sdk.Input, f sdk.Trim, supported, online, unknown int) sdk.Result {
	switch {
	case f.ServiceResult != "" && f.ServiceResult != "success":
		return sdk.Warn(in.Text("failed", "Ошибка fstrim.service"))
	case supported == 0 && unknown > 0:
		return sdk.Unknown(in.Text("unverified", "Поддержка discard неизвестна"))
	case supported == 0:
		return sdk.Skip(in.Text("na", "На этих устройствах discard недоступен"))
	case f.Timer == "active":
		return sdk.Info(in.Text("active", "Настроен периодический TRIM"))
	case online == supported:
		return sdk.Info(in.Text("online", "Включён discard при работе"))
	case f.Timer == "":
		return sdk.Unknown(in.Text("timer", "Не удалось прочитать состояние fstrim.timer"))
	default:
		return sdk.Warn(in.Text("inactive", "Не обнаружен активный fstrim.timer или discard для всех поддерживаемых томов"))
	}
}

func timerDetails(in sdk.Input, f sdk.Trim) []string {
	var details []string
	if f.Timer != "" {
		details = append(details, strings.TrimSpace("fstrim.timer · "+f.Timer+" "+f.Enabled))
	}
	if f.Last != "" {
		details = append(details, in.Text("last", "Последнее срабатывание")+" · "+f.Last)
	}
	if f.Next != "" {
		details = append(details, in.Text("next", "Следующее срабатывание")+" · "+f.Next)
	}
	if f.ServiceResult != "" {
		details = append(details, "fstrim.service · "+f.ServiceResult)
	}
	return details
}
