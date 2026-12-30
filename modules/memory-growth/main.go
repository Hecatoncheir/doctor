package main

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "memory.growth", Name: "Рост памяти процессов", Version: "1.0.0", Category: "memory",
		Platforms: []string{"linux"}, Requires: []string{"memory.growth"}, Profiles: []string{"performance", "deep"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 30},
		Execution:  &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":    "Process memory growth",
			"monitor": "Requires monitor mode",
			"waiting": "Collecting samples",
			"none":    "No sustained RSS growth detected",
			"missing": "No comparable processes",
			"found":   "Sustained RSS growth, not proof of a leak",
			"unit":    "MiB",
			"limit":   "Five rising RSS samples over at least 2 minutes, +128 MiB and +25% or more",
		}},
		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	g, err := sdk.Fact[sdk.Growth](in, "memory.growth")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет сопоставимых процессов"))
	}
	if g.Samples == 0 {
		return sdk.Skip(in.Text("monitor", "Доступно в мониторинге"))
	}
	if g.Samples < 5 || g.Seconds < 120 {
		return sdk.Info(fmt.Sprintf("%s · %d/5", in.Text("waiting", "Сбор замеров"), g.Samples))
	}
	if len(g.Processes) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет сопоставимых процессов"))
	}
	r := sdk.Info(in.Text("none", "Устойчивого роста RSS не обнаружено"))
	r.Details = []string{in.Text("limit", "Пять растущих замеров RSS за две минуты или дольше, прирост от 128 МиБ и от 25 %")}
	var matches []sdk.RSSSeries
	for _, p := range g.Processes {
		if growing(p.RSS) {
			matches = append(matches, p)
		}
	}
	if len(matches) == 0 {
		return r
	}
	slices.SortStableFunc(matches, func(a, b sdk.RSSSeries) int { return cmp.Compare(b.RSS[4]-b.RSS[0], a.RSS[4]-a.RSS[0]) })
	r.Status = "WARN"
	r.Message = in.Text("found", "Устойчивый рост RSS. Для подтверждения утечки нужны дополнительные данные")
	for _, p := range matches[:min(10, len(matches))] {
		r.Details = append(r.Details, fmt.Sprintf("PID %d · %s · %d → %d %s", p.PID, p.Name, p.RSS[0]>>20, p.RSS[4]>>20, in.Text("unit", "МиБ")))
	}
	return r
}

func growing(rss [5]uint64) bool {
	for i := 1; i < len(rss); i++ {
		if rss[i] <= rss[i-1] {
			return false
		}
	}
	delta := rss[4] - rss[0]
	return delta >= 128<<20 && delta >= rss[0]/4
}
