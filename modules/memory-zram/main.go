package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "memory.zram", Name: "Сжатая память ZRAM", Version: "1.0.0", Category: "memory",
		Platforms: []string{"linux"}, Requires: []string{"memory.zram"}, Profiles: []string{"performance"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 5},
		Execution:  &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":       "ZRAM compression",
			"missing":    "ZRAM counters unavailable",
			"disabled":   "No active ZRAM devices",
			"unit":       "MiB",
			"allocated":  "RAM allocated",
			"compressed": "Compressed",
			"original":   "Original",
			"size":       "Virtual size",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	devices, err := sdk.Fact[[]sdk.ZRAM](in, "memory.zram")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Счётчики ZRAM недоступны"))
	}
	if len(devices) == 0 {
		return sdk.Skip(in.Text("disabled", "Нет активных устройств ZRAM"))
	}
	r := sdk.Info("")
	var total, allocated uint64
	unit := in.Text("unit", "МиБ")
	for _, d := range devices {
		total += d.Original
		allocated += d.Allocated
		if len(r.Metrics) >= 252 {
			continue
		}
		r.Details = append(r.Details, strings.TrimSpace(d.Device+" "+d.Algorithm))
		for _, v := range []struct {
			key, ru string
			bytes   uint64
		}{
			{"size", "Виртуальный объём", d.Size}, {"original", "До сжатия", d.Original}, {"compressed", "После сжатия", d.Compressed}, {"allocated", "Занято в RAM", d.Allocated},
		} {
			label := in.Text(v.key, v.ru)
			value := float64(v.bytes) / (1 << 20)
			r.Details = append(r.Details, fmt.Sprintf("%s · %.1f %s", label, value, unit))
			r.Metrics = append(r.Metrics, sdk.Metric{Key: d.Device + "." + v.key, Label: d.Device + " · " + label, Value: value, Unit: unit, Kind: "gauge"})
		}
	}
	r.Message = fmt.Sprintf("%d %s → %d %s RAM", total>>20, unit, allocated>>20, unit)
	if total > 0 && allocated > 0 {
		r.Message += fmt.Sprintf(" · %.2f×", float64(total)/float64(allocated))
	}
	return r
}
