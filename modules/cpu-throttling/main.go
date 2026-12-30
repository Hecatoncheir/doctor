package main

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "cpu.throttling", Name: "Троттлинг CPU", Version: "1.0.0", Category: "cpu",
		Platforms: []string{"linux"}, Requires: []string{"cpu.throttling"}, Profiles: []string{"hardware", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 30},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "CPU throttling", "max": "Highest recorded count", "missingInfo": "Thermal throttling counters unavailable", "missing": "No data · cpu.throttling"}},
		Run:          check,
	})
}

func check(in sdk.Input) sdk.Result {
	values, err := sdk.Fact[map[string]string](in, "cpu.throttling")
	if err != nil || len(values) == 0 {
		return sdk.Unknown(in.Text("missingInfo", "Счётчики теплового троттлинга недоступны"))
	}
	var peak uint64
	r := sdk.Info("")
	for cpu, value := range values {
		n, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return sdk.Unknown(in.Text("missing", "Нет данных · cpu.throttling"))
		}
		peak = max(peak, n)
		r.Details = append(r.Details, cpu+" · "+value)
	}
	sort.Strings(r.Details)
	r.Message = fmt.Sprintf("%s · %d", in.Text("max", "Максимум событий по счётчикам"), peak)
	return r
}
