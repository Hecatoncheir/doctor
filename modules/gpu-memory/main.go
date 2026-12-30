package main

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/gpucheck"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "gpu.memory", Name: "Видеопамять", Version: "1.0.0", Category: "gpu",
		Platforms: []string{"linux"}, Requires: []string{"gpu.telemetry", "gpu.processes"}, Profiles: []string{"hardware", "gaming", "ai", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 3},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "GPU memory", "missing": "No VRAM data", "unit": "MiB"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	procs, _ := sdk.Fact[[]sdk.VRAMProcess](in, "gpu.processes")
	slices.SortFunc(procs, func(a, b sdk.VRAMProcess) int { return cmp.Compare(b.Bytes, a.Bytes) })
	unit := in.Text("unit", "МиБ")
	return gpucheck.Readings(in, func(v sdk.GPUReading, key string) sdk.Result {
		if v.Used == nil || v.Total == nil || *v.Total == 0 || *v.Used > *v.Total {
			return sdk.Result{}
		}
		total := float64(*v.Total) / (1 << 20)
		r := gpucheck.Gauge(key+".vram", v.PCI, unit, float64(*v.Used)/(1<<20), &total)
		r.Metrics = append(r.Metrics, sdk.Percent(key+".percent", v.PCI, 100*float64(*v.Used)/float64(*v.Total)))
		for _, p := range procs {
			if p.PCI == v.PCI && len(r.Details) < 10 {
				r.Details = append(r.Details, fmt.Sprintf("PID %d · %d %s", p.PID, p.Bytes>>20, unit))
			}
		}
		return r
	})
}
