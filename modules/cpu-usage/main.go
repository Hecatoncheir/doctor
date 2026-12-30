package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "cpu.usage", Name: "Загрузка CPU", Version: "1.0.0", Category: "cpu",
		Platforms: []string{"linux"}, Requires: []string{"cpu.usage"}, Recommended: true,
		Profiles: []string{"hardware", "performance"}, Execution: &sdk.Execution{Cost: "light"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 2},
		Translations: sdk.Translations{"en": {"name": "CPU usage", "total": "Total", "missing": "CPU counters unavailable", "cores": "Logical CPUs", "partial": "Some CPU samples are unavailable"}},
		Run:          check,
	})
}

func usage(a, b sdk.CPUTime) (float64, bool) {
	if b.Total <= a.Total || b.Busy < a.Busy || b.Busy-a.Busy > b.Total-a.Total {
		return 0, false
	}
	return 100 * float64(b.Busy-a.Busy) / float64(b.Total-a.Total), true
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.CPUUsage](in, "cpu.usage")
	before, first := v.Before["cpu"]
	after, last := v.After["cpu"]
	total, ok := usage(before, after)
	if err != nil || !ok || !first || !last {
		return sdk.Unknown(in.Text("missing", "Нет данных о загрузке CPU"))
	}
	ids := []int{}
	for key := range v.After {
		id, err := strconv.Atoi(strings.TrimPrefix(key, "cpu"))
		if err == nil && id >= 0 {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	r := sdk.Info(fmt.Sprintf("%.1f %% · %s %d", total, in.Text("cores", "Логических CPU"), len(ids)))
	r.Metrics = []sdk.Metric{sdk.Percent("total", in.Text("total", "Всего"), total)}
	partial := false
	for _, id := range ids {
		key := "cpu" + strconv.Itoa(id)
		a, found := v.Before[key]
		value, ok := usage(a, v.After[key])
		if !ok || !found || len(r.Metrics) >= 256 {
			partial = true
			continue
		}
		r.Metrics = append(r.Metrics, sdk.Percent(key, fmt.Sprintf("CPU %d", id), value))
	}
	if partial {
		r.Details = []string{in.Text("partial", "Доступны не все показания CPU")}
	}
	return r
}
