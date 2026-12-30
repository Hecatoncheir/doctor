// Package gpucheck объединяет результаты по видеокартам внутри WASM.
package gpucheck

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func Readings(in sdk.Input, evaluate func(sdk.GPUReading, string) sdk.Result) sdk.Result {
	values, _ := sdk.Fact[[]sdk.GPUReading](in, "gpu.telemetry")
	missing := in.Text("missing", "Нет показаний GPU")
	r := sdk.Unknown(missing)
	for _, v := range values {
		if len(r.Details) >= 200 || len(r.Metrics) >= 250 {
			break
		}
		key := "gpu." + strings.NewReplacer(":", "_", ".", "_").Replace(v.PCI)
		row := evaluate(v, key)
		if row.Message == "" {
			r.Details = append(r.Details, v.PCI+" · "+missing)
			continue
		}
		if r.Status == "UNKNOWN" || row.Status == "WARN" {
			r.Status = row.Status
			r.Message = row.Message
			if len(values) > 1 {
				r.Message = v.PCI + " · " + r.Message
			}
		}
		if len(values) > 1 {
			r.Details = append(r.Details, v.PCI+" · "+row.Message)
		}
		r.Details = append(r.Details, row.Details...)
		r.Metrics = append(r.Metrics, row.Metrics...)
	}
	return r
}

func Gauge(key, label, unit string, value float64, limit *float64) sdk.Result {
	r := sdk.Info(fmt.Sprintf("%.1f %s", value, unit))
	r.Metrics = []sdk.Metric{{Key: key, Label: label, Value: value, Unit: unit, Kind: "gauge"}}
	if limit != nil && *limit > 0 {
		r.Message = fmt.Sprintf("%.1f / %.1f %s", value, *limit, unit)
		r.Metrics = append(r.Metrics, sdk.Metric{Key: key + ".limit", Label: label + " · max", Value: *limit, Unit: unit, Kind: "gauge"})
	}
	return r
}
