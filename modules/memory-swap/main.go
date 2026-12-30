package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "memory.swap", Name: "Подкачка", Version: "1.0.0", Category: "memory",
		Platforms: []string{"linux"}, Requires: []string{"memory.swap"}, Profiles: []string{"performance"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 5},
		Execution:  &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":        "Swap",
			"missing":     "Swap data unavailable",
			"disabled":    "Swap disabled",
			"used":        "Used",
			"unit":        "MiB",
			"speed":       "MiB/s",
			"in":          "Swap in",
			"out":         "Swap out",
			"unavailable": "Activity data unavailable",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.Swap](in, "memory.swap")
	if err != nil || v.Available > v.Total {
		return sdk.Unknown(in.Text("missing", "Данные подкачки недоступны"))
	}
	if v.Total == 0 {
		return sdk.Info(in.Text("disabled", "Подкачка отключена"))
	}
	used := v.Total - v.Available
	pct := 100 * float64(used) / float64(v.Total)
	r := sdk.Info(fmt.Sprintf("%d / %d %s · %.2f %%", used>>20, v.Total>>20, in.Text("unit", "МиБ"), pct))
	if pct >= 95 {
		r.Status = "WARN"
	}
	r.Metrics = []sdk.Metric{sdk.Percent("swap.used", in.Text("used", "Занято"), pct)}
	if v.In == nil || v.Out == nil || v.Seconds <= 0 {
		r.Details = []string{in.Text("unavailable", "Нет данных об активности подкачки")}
		return r
	}
	for _, item := range []struct {
		key, label string
		bytes      uint64
	}{
		{"in", in.Text("in", "Чтение из подкачки"), *v.In}, {"out", in.Text("out", "Запись в подкачку"), *v.Out},
	} {
		speed := float64(item.bytes) / (1 << 20) / v.Seconds
		unit := in.Text("speed", "МиБ/с")
		r.Metrics = append(r.Metrics, sdk.Metric{Key: "swap." + item.key, Label: item.label, Unit: unit, Value: speed, Kind: "gauge"})
		r.Details = append(r.Details, fmt.Sprintf("%s · %.2f %s", item.label, speed, unit))
	}
	return r
}
