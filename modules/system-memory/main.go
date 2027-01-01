package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Category: "system", Profiles: []string{"performance", "hardware"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 2}, Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"capacity": "Capacity", "available": "Available", "gib": "GiB", "used": "Used", "cached": "Cached", "buffers": "Buffers", "reclaimable": "Reclaimable slab", "unit": "MiB",
			"name":  "Memory",
			"empty": "Memory size unavailable",
			"free":  "Available {0} of {1} GiB",
		}},
		Run:         check,
		ID:          "system.memory",
		Name:        "Оперативная память",
		Version:     "1.3.0",
		Recommended: true,
		Platforms:   []string{"linux", "windows", "darwin"},
		Requires:    []string{"system.memory"},
	})
}

func check(in sdk.Input) sdk.Result {
	c, err := sdk.Fact[sdk.Memory](in, "system.memory")
	if err != nil || c.Total == 0 || c.Available > c.Total {
		return sdk.Unknown(in.Text("empty", "Объём памяти недоступен"))
	}
	status := "PASS"
	if c.Available < c.Total/20 {
		status = "WARN"
	}
	used := 100 * float64(c.Total-c.Available) / float64(c.Total)
	r := sdk.Result{Status: status, UsedPercent: &used, Metrics: []sdk.Metric{sdk.Percent("used", in.Text("used", "Занято"), used),
		{Key: "capacity", Label: in.Text("capacity", "Объём"), Value: float64(c.Total) / (1 << 30), Unit: in.Text("gib", "ГиБ"), Kind: "gauge"},
		{Key: "available", Label: in.Text("available", "Доступно"), Value: float64(c.Available) / (1 << 30), Unit: in.Text("gib", "ГиБ"), Kind: "gauge"}}, Message: in.Text("free", "Доступно {0} ГиБ из {1} ГиБ",
		fmt.Sprintf("%.1f", float64(c.Available)/(1<<30)),
		fmt.Sprintf("%.1f", float64(c.Total)/(1<<30)),
	)}

	for _, item := range []struct {
		key, ru string
		bytes   *uint64
	}{
		{"cached", "Кеш", c.Cached}, {"buffers", "Буферы", c.Buffers}, {"reclaimable", "Освобождаемые структуры ядра", c.Reclaimable},
	} {
		if item.bytes == nil {
			continue
		}
		label := in.Text(item.key, item.ru)
		unit := in.Text("unit", "МиБ")
		value := float64(*item.bytes) / (1 << 20)
		r.Metrics = append(r.Metrics, sdk.Metric{Key: item.key, Label: label, Value: value, Unit: unit, Kind: "gauge"})
		r.Details = append(r.Details, fmt.Sprintf("%s · %.1f %s", label, value, unit))
	}
	return r
}
