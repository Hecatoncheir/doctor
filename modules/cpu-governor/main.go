package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "cpu.governor", Name: "Политика частот CPU", Version: "1.0.0", Category: "cpu",
		Platforms: []string{"linux"}, Requires: []string{"cpu.governor"}, Profiles: []string{"hardware", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 60},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "CPU governor", "missing": "No data · cpu.governor"}},
		Run:          check,
	})
}

func check(in sdk.Input) sdk.Result {
	values, err := sdk.Fact[map[string]string](in, "cpu.governor")
	if err != nil || len(values) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных · cpu.governor"))
	}
	grouped := map[string][]string{}
	for cpu, value := range values {
		grouped[value] = append(grouped[value], cpu)
	}
	var labels []string
	for value := range grouped {
		labels = append(labels, value)
	}
	sort.Strings(labels)
	r := sdk.Info(strings.Join(labels, ", "))
	for _, label := range labels {
		sort.Strings(grouped[label])
		r.Details = append(r.Details, fmt.Sprintf("%s · %s", label, strings.Join(grouped[label], ", ")))
	}
	return r
}
