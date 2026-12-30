package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "system.pressure", Name: "Ожидание ресурсов PSI", Version: "1.0.0", Category: "system",
		Platforms: []string{"linux"}, Requires: []string{"system.pressure"}, Recommended: true,
		Profiles: []string{"performance"}, Execution: &sdk.Execution{Cost: "light"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 5},
		Translations: sdk.Translations{"en": {"name": "Resource pressure (PSI)", "missing": "No PSI data", "partial": "Partial PSI data", "seconds": "s", "some": "some tasks", "full": "all tasks"}},
		Run:          check,
	})
}
func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.Pressure](in, "system.pressure")
	if err != nil || len(v) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных PSI"))
	}
	sec := in.Text("seconds", "с")
	r := sdk.Info("")
	var parts []string
	for _, resource := range []string{"cpu", "memory", "io"} {
		name := map[string]string{"cpu": "CPU", "memory": "RAM", "io": "I/O"}[resource]
		for _, mode := range []string{"some", "full"} {
			key := resource + "." + mode
			data, ok := v[key]
			if !ok || key == "cpu.full" {
				continue
			}
			label := in.Text("full", "все задачи")
			if mode == "some" {
				label = in.Text("some", "часть задач")
				parts = append(parts, fmt.Sprintf("%s %.2f %%", name, data[0]))
			}
			for i, n := range []int{10, 60, 300} {
				m := sdk.Percent(fmt.Sprintf("%s.%ds", key, n), fmt.Sprintf("%s · %s · %d %s", name, label, n, sec), data[i])
				r.Metrics = append(r.Metrics, m)
			}
		}
	}
	if len(parts) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных PSI"))
	}
	r.Message = strings.Join(parts, " · ") + " · 10 " + sec
	if len(parts) < 3 {
		r.Status = "UNKNOWN"
		r.Details = []string{in.Text("partial", "Неполные данные PSI")}
	}
	return r
}
