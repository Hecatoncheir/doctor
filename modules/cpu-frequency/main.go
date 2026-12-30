package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "cpu.frequency", Name: "Частоты CPU", Version: "1.0.0", Category: "cpu",
		Platforms: []string{"linux"}, Requires: []string{"cpu.frequency"}, Profiles: []string{"performance", "hardware"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 3}, Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "CPU frequencies", "missing": "CPUFreq unavailable", "range": "reported range", "unit": "MHz"}},
		Run:          check,
	})
}

func check(in sdk.Input) sdk.Result {
	values, err := sdk.Fact[[]sdk.CPUFrequency](in, "cpu.frequency")
	if err != nil || len(values) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных CPUFreq"))
	}
	low, high := values[0].Current, values[0].Current
	unit := in.Text("unit", "МГц")
	r := sdk.Info("")
	for _, v := range values {
		low = min(low, v.Current)
		high = max(high, v.Current)
		if v.Min > 0 && v.Max >= v.Min && len(r.Details) < 256 {
			r.Details = append(r.Details, fmt.Sprintf("%s · %s %d–%d %s", v.Policy, in.Text("range", "диапазон"), v.Min/1000, v.Max/1000, unit))
		}
		if len(r.Metrics) < 256 {
			r.Metrics = append(r.Metrics, sdk.Metric{Key: v.Policy, Label: v.Policy, Kind: "gauge", Value: float64(v.Current) / 1000, Unit: unit})
		}
	}
	r.Message = fmt.Sprintf("CPUFreq · %d–%d %s", low/1000, high/1000, unit)
	return r
}
