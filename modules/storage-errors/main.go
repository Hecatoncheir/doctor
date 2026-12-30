package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.errors", Name: "Ошибки накопителей", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.errors"}, Profiles: []string{"storage", "hardware"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 300},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":       "Storage errors",
			"missing":    "Kernel log unavailable",
			"empty":      "No storage errors in the kernel log sample",
			"io":         "I/O errors",
			"filesystem": "Filesystem errors and warnings",
			"nvme":       "NVMe timeouts and resets",
			"ata":        "ATA errors and resets",
			"events":     "Kernel messages",
		}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	counts, err := sdk.Fact[map[string]int](in, "storage.errors")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Журнал ядра недоступен"))
	}
	r := sdk.Pass(in.Text("empty", "В выборке журнала ядра нет ошибок накопителей"))
	total := 0
	for _, kind := range []struct{ id, name string }{
		{"io", "Ошибки ввода-вывода"},
		{"filesystem", "Ошибки и предупреждения файловых систем"},
		{"nvme", "Тайм-ауты и сбросы NVMe"},
		{"ata", "Ошибки и сбросы ATA"},
	} {
		n := counts[kind.id]
		total += n
		label := in.Text(kind.id, kind.name)
		if n > 0 {
			r.Details = append(r.Details, fmt.Sprintf("%s × %d", label, n))
		}
		r.Metrics = append(r.Metrics, sdk.Metric{Key: "storage." + kind.id, Kind: "gauge", Value: float64(n), Label: label})
	}
	if total > 0 {
		r.Status = "WARN"
		r.Message = fmt.Sprintf("%s · %d", in.Text("events", "Сообщения ядра"), total)
	}
	return r
}
