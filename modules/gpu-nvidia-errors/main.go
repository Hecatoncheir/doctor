package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.nvidia.errors", Name: "Ошибки NVIDIA Xid", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"graphics.events", "gpu.devices"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 300},
		Execution:    &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {"name": "NVIDIA Xid errors", "missing": "Kernel log unavailable", "none": "No Xid in the sampled kernel log", "skip": "NVIDIA GPU not detected"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	devices, _ := sdk.Fact[[]sdk.GPU](in, "gpu.devices")
	if len(devices) > 0 && !slices.ContainsFunc(devices, func(d sdk.GPU) bool { return d.Vendor == "NVIDIA" }) {
		return sdk.Skip(in.Text("skip", "Видеокарта NVIDIA не обнаружена"))
	}
	v, err := sdk.Fact[sdk.GraphicsEvents](in, "graphics.events")
	if err != nil || v.XID == nil {
		return sdk.Unknown(in.Text("missing", "Журнал ядра недоступен"))
	}
	r := sdk.Pass(in.Text("none", "В выборке журнала ядра нет Xid"))
	total := 0
	for _, id := range slices.Sorted(maps.Keys(v.XID)) {
		total += v.XID[id]
		r.Details = append(r.Details, fmt.Sprintf("Xid %s × %d", id, v.XID[id]))
	}
	if total > 0 {
		r.Status = "WARN"
		r.Message = fmt.Sprintf("NVIDIA Xid × %d", total)
	}
	r.Metrics = []sdk.Metric{{Key: "nvidia.xid", Label: "Xid", Kind: "gauge", Value: float64(total)}}
	return r
}
