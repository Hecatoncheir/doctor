package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.io", Name: "Дисковая активность", Version: "1.0.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.io"}, Profiles: []string{"storage", "performance"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 5},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"name": "Disk activity", "missing": "No comparable disk counters", "speed": "MiB/s", "delay": "ms", "read": "Read", "write": "Write"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.DiskSample](in, "storage.io")
	r := sdk.Unknown(in.Text("missing", "Нет сопоставимых счётчиков дисков"))
	if err != nil || v.Seconds <= 0 {
		return r
	}
	speed := in.Text("speed", "МиБ/с")
	delay := in.Text("delay", "мс")
	var reads, writes float64
	for _, name := range slices.Sorted(maps.Keys(v.After)) {
		a, ok := v.Before[name]
		b := v.After[name]
		if !ok || reset(a, b) {
			continue
		}
		read := float64(b.ReadSectors-a.ReadSectors) / 2048 / v.Seconds
		write := float64(b.WriteSectors-a.WriteSectors) / 2048 / v.Seconds
		reads += read
		writes += write
		record(&r, name+".read", name+" · "+in.Text("read", "Чтение"), speed, delay, read, b.Reads-a.Reads, b.ReadMS-a.ReadMS)
		record(&r, name+".write", name+" · "+in.Text("write", "Запись"), speed, delay, write, b.Writes-a.Writes, b.WriteMS-a.WriteMS)
		if len(r.Metrics) >= 252 {
			break
		}
	}
	if len(r.Metrics) > 0 {
		r.Status = "INFO"
		r.Message = fmt.Sprintf("%s %.2f · %s %.2f %s", in.Text("read", "Чтение"), reads, in.Text("write", "Запись"), writes, speed)
	}
	return r
}

func reset(a, b sdk.DiskCounters) bool {
	return b.Reads < a.Reads || b.Writes < a.Writes || b.ReadSectors < a.ReadSectors || b.WriteSectors < a.WriteSectors || b.ReadMS < a.ReadMS || b.WriteMS < a.WriteMS
}

func record(r *sdk.Result, key, label, speed, delay string, rate float64, ops, ms uint64) {
	line := fmt.Sprintf("%s %.2f %s", label, rate, speed)
	r.Metrics = append(r.Metrics, sdk.Metric{Key: "disk." + key, Label: label, Value: rate, Unit: speed, Kind: "gauge"})
	if ops > 0 {
		latency := float64(ms) / float64(ops)
		line += fmt.Sprintf(" · %.2f %s", latency, delay)
		r.Metrics = append(r.Metrics, sdk.Metric{Key: "disk." + key + ".latency", Label: label, Value: latency, Unit: delay, Kind: "gauge"})
	}
	r.Details = append(r.Details, line)
}
