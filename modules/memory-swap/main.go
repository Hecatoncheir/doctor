package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "memory.swap", Name: "Подкачка", Version: "1.1.0", Category: "memory",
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
			"ram":         "Available RAM",
			"zram":        "Swap uses ZRAM only",
			"quiet":       "Enough available RAM and low swap activity",
			"busy":        "High swap activity",
			"low":         "Less than 10% of RAM available",
			"full":        "At least 95% of swap used",
			"incomplete":  "Incomplete RAM, swap device or activity data",
			"unavailable": "Activity data unavailable",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[facts.Swap](in, "memory.swap")
	if err != nil || v.Available > v.Total {
		return sdk.Unknown(in.Text("missing", "Данные подкачки недоступны"))
	}
	if v.Total == 0 {
		return sdk.Info(in.Text("disabled", "Подкачка отключена"))
	}
	used := v.Total - v.Available
	pct := 100 * float64(used) / float64(v.Total)
	r := sdk.Info(fmt.Sprintf("%d / %d %s · %.2f %%", used>>20, v.Total>>20, in.Text("unit", "МиБ"), pct))
	if v.ZRAMOnly != nil && *v.ZRAMOnly {
		r.Details = append(r.Details, in.Text("zram", "Подкачка только в ZRAM"))
	}
	if hasRAM(v) {
		r.Details = append(r.Details, fmt.Sprintf("%s · %.1f %%", in.Text("ram", "Доступно RAM"), 100*float64(v.RAM.Available)/float64(v.RAM.Total)))
	}
	if pct >= 95 {
		status, reason := highUsage(in, v)
		r.Status = status
		r.Details = append(r.Details, reason)
	}
	r.Metrics = []sdk.Metric{sdk.Percent("swap.used", in.Text("used", "Занято"), pct)}
	if !hasActivity(v) {
		r.Details = append(r.Details, in.Text("unavailable", "Нет данных об активности подкачки"))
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

func hasRAM(v facts.Swap) bool {
	return v.RAM != nil && v.RAM.Total > 0 && v.RAM.Available <= v.RAM.Total
}

func hasActivity(v facts.Swap) bool {
	return v.In != nil && v.Out != nil && v.Seconds > 0
}

func highUsage(in sdk.Input, v facts.Swap) (string, string) {
	if v.ZRAMOnly == nil || !hasRAM(v) || !hasActivity(v) {
		return "WARN", in.Text("incomplete", "Неполные данные о RAM, устройствах или активности подкачки")
	}
	if float64(v.RAM.Available)/float64(v.RAM.Total) < 0.1 {
		return "WARN", in.Text("low", "Доступно менее 10 % RAM")
	}
	if (float64(*v.In)+float64(*v.Out))/v.Seconds >= 1<<20 {
		return "WARN", in.Text("busy", "Высокая активность подкачки")
	}
	if !*v.ZRAMOnly {
		return "WARN", in.Text("full", "Занято не менее 95 % подкачки")
	}
	return "INFO", in.Text("quiet", "Достаточно доступной RAM, активность подкачки низкая")
}
