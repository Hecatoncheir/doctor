package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "cpu.load", Name: "Средняя нагрузка", Version: "1.0.0", Category: "cpu",
		Platforms: []string{"linux"}, Requires: []string{"cpu.load"}, Recommended: true,
		Profiles: []string{"performance"}, Execution: &sdk.Execution{Cost: "light"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 5},
		Translations: sdk.Translations{"en": {"name": "Load average", "missing": "Load average unavailable", "min": "min"}},
		Run:          check,
	})
}
func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.Load](in, "cpu.load")
	if err != nil || v.CPUs <= 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных о средней нагрузке"))
	}
	a := v.Averages
	minutes := in.Text("min", "мин")
	r := sdk.Info(fmt.Sprintf("%.2f / %.2f / %.2f · 1/5/15 %s · CPU %d", a[0], a[1], a[2], minutes, v.CPUs))
	for i, n := range []int{1, 5, 15} {
		r.Metrics = append(r.Metrics, sdk.Metric{Key: fmt.Sprintf("load.%dm", n), Label: fmt.Sprintf("%d %s", n, minutes), Value: a[i], Kind: "gauge"})
	}
	return r
}
