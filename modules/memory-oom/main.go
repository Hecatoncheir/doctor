package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "memory.oom", Name: "Завершения из-за нехватки памяти", Version: "1.0.0", Category: "memory",
		Platforms: []string{"linux"}, Requires: []string{"memory.oom"}, Profiles: []string{"performance", "hardware"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 300},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":    "OOM kills",
			"missing": "OOM counters unavailable",
			"kills":   "OOM kills since boot",
			"recent":  "Matching sampled kernel messages",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.OOM](in, "memory.oom")
	if err != nil || v.Kills == nil && v.Recent == nil {
		return sdk.Unknown(in.Text("missing", "Нет данных OOM"))
	}
	r := sdk.Info("")
	if v.Kills != nil {
		label := in.Text("kills", "Завершений OOM с момента загрузки")
		r = sdk.Pass(fmt.Sprintf("%s · %d", label, *v.Kills))
		r.Metrics = append(r.Metrics, sdk.Metric{Key: "oom.kills", Label: label, Value: float64(*v.Kills), Kind: "counter"})
		if *v.Kills > 0 {
			r.Status = "WARN"
		}
	}
	if v.Recent != nil {
		label := in.Text("recent", "Сообщений OOM в выборке журнала")
		line := fmt.Sprintf("%s · %d", label, *v.Recent)
		if r.Message == "" {
			r.Message = line
		} else {
			r.Details = []string{line}
		}
		r.Metrics = append(r.Metrics, sdk.Metric{Key: "oom.messages", Label: label, Value: float64(*v.Recent), Kind: "gauge"})
		if *v.Recent > 0 {
			r.Status = "WARN"
		}
	}
	return r
}
