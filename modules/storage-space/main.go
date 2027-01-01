package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Category: "storage", Profiles: []string{"storage"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 30}, Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"capacity": "Capacity", "available": "Available", "gib": "GiB", "used": "Used",
			"name":  "System partition",
			"empty": "Partition size unavailable",
			"free":  "Free {0} of {1} GiB ({2} %)",
		}},
		Run:         check,
		ID:          "storage.space",
		Name:        "Системный раздел",
		Version:     "1.2.0",
		Recommended: true,
		Requires:    []string{"storage.space"},
	})
}

func check(in sdk.Input) sdk.Result {
	c, err := sdk.Fact[sdk.Capacity](in, "storage.space")
	if err != nil || c.Total == 0 || c.Available > c.Total {
		return sdk.Unknown(in.Text("empty", "Размер раздела недоступен"))
	}
	percent := 100 * float64(c.Available) / float64(c.Total)
	status := "PASS"
	switch {
	case percent < 5:
		status = "CRITICAL"
	case percent < 10:
		status = "WARN"
	}
	used := 100 * float64(c.Total-c.Available) / float64(c.Total)
	return sdk.Result{Status: status, UsedPercent: &used, Metrics: []sdk.Metric{sdk.Percent("used", in.Text("used", "Занято"), used),
		{Key: "capacity", Label: in.Text("capacity", "Объём"), Value: float64(c.Total) / (1 << 30), Unit: in.Text("gib", "ГиБ"), Kind: "gauge"},
		{Key: "available", Label: in.Text("available", "Доступно"), Value: float64(c.Available) / (1 << 30), Unit: in.Text("gib", "ГиБ"), Kind: "gauge"}}, Message: in.Text("free", "Свободно {0} ГиБ из {1} ГиБ ({2} %)",
		fmt.Sprintf("%.1f", float64(c.Available)/(1<<30)),
		fmt.Sprintf("%.1f", float64(c.Total)/(1<<30)),
		fmt.Sprintf("%.1f", percent),
	)}
}
