package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "memory.ecc", Name: "Ошибки ECC", Version: "1.0.0", Category: "memory",
		Platforms: []string{"linux"}, Requires: []string{"memory.ecc"}, Profiles: []string{"hardware", "deep"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 300},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":        "ECC errors",
			"missing":     "EDAC counters unavailable",
			"partial":     "Incomplete EDAC counters",
			"corrected":   "Corrected",
			"uncorrected": "Uncorrected",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	devices, err := sdk.Fact[[]sdk.ECC](in, "memory.ecc")
	if err != nil || len(devices) == 0 {
		return sdk.Unknown(in.Text("missing", "Счётчики EDAC недоступны"))
	}
	var ce, ue uint64
	partial := false
	r := sdk.Pass("")
	for _, d := range devices {
		for _, v := range []struct {
			key, ru string
			value   *uint64
			total   *uint64
		}{
			{"corrected", "Исправлено", d.Corrected, &ce}, {"uncorrected", "Не исправлено", d.Uncorrected, &ue},
		} {
			if v.value == nil {
				partial = true
				continue
			}
			*v.total += *v.value
			if len(r.Metrics) >= 250 {
				continue
			}
			label := d.Controller + " · " + in.Text(v.key, v.ru)
			r.Details = append(r.Details, fmt.Sprintf("%s · %d", label, *v.value))
			r.Metrics = append(r.Metrics, sdk.Metric{Key: d.Controller + "." + v.key, Label: label, Value: float64(*v.value), Kind: "counter"})
		}
	}
	r.Message = fmt.Sprintf("CE · %d · UE · %d", ce, ue)
	if partial {
		r.Status = "UNKNOWN"
		r.Message = in.Text("partial", "Неполные счётчики EDAC")
	}
	if ce > 0 {
		r.Status = "WARN"
	}
	if ue > 0 {
		r.Status = "CRITICAL"
	}
	return r
}
