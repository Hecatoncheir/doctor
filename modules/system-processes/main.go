package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "system.processes", Name: "Процессы", Version: "1.0.0", Category: "system",
		Platforms: []string{"linux"}, Requires: []string{"system.processes"}, Profiles: []string{"performance"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 5}, Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "Processes", "missing": "Process data unavailable", "unit": "MiB", "cpu": "Share of total CPU time", "ram": "Resident memory"}},
		Run:          check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.Processes](in, "system.processes")
	if err != nil || len(v.CPU) == 0 || len(v.Memory) == 0 {
		return sdk.Unknown(in.Text("missing", "Нет данных процессов"))
	}
	unit := in.Text("unit", "МиБ")
	r := sdk.Info(fmt.Sprintf("CPU · %s %.1f %% · RSS · %s %d %s", v.CPU[0].Name, v.CPU[0].CPU, v.Memory[0].Name, v.Memory[0].RSS>>20, unit))
	r.Details = append(r.Details, in.Text("cpu", "Доля общего времени CPU"))
	for _, v := range v.CPU {
		r.Details = append(r.Details, fmt.Sprintf("%.2f %% · %s · PID %d", v.CPU, v.Name, v.PID))
	}
	r.Details = append(r.Details, in.Text("ram", "Резидентная память"))
	for _, v := range v.Memory {
		r.Details = append(r.Details, fmt.Sprintf("%d %s · %s · PID %d", v.RSS>>20, unit, v.Name, v.PID))
	}
	return r
}
