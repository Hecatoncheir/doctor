package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Category: "storage", Profiles: []string{"storage", "hardware"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 300}, Execution: &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name": "NVMe devices", "cached": "UDisks2 · {0} s ago", "stale": "SMART data older than 30 minutes",
			"tool.nvme":    "Read NVMe SMART data",
			"empty":        "No NVMe data",
			"none":         "No NVMe controllers detected",
			"ok":           "No SMART warnings",
			"critical":     "Critical NVMe warning",
			"warn":         "Review NVMe metrics",
			"unknown":      "Incomplete SMART access",
			"tool_missing": "nvme is missing. Install nvme-cli",
			"permission":   "SMART access denied. Check read permissions for /dev/{0}",
			"invalid":      "Invalid SMART data. Check nvme-cli JSON support",
			"timeout":      "SMART read timed out. Retry when the drive is idle",
			"missing":      "SMART read failed. Check the controller state and nvme-cli version",
			"flags":        "flags {0}",
			"wear":         "wear {0}%",
			"spare":        "spare {0}% (threshold {1}%)",
			"errors":       "media errors {0}",
			"partial":      "incomplete SMART data",
			"state":        "controller state",
			"temp":         "Composite temperature",
			"wear.label":   "Wear", "spare.label": "Spare", "errors.label": "Media errors",
			"high":        "temperature threshold reached",
			"spare_low":   "spare below threshold",
			"temp_flag":   "temperature outside limits",
			"reliability": "reliability degraded",
			"readonly":    "media read-only",
			"backup":      "volatile memory backup failed",
			"pmr":         "persistent memory region unreliable or read-only",
		}},
		Run:         check,
		ID:          "storage.nvme",
		Name:        "Устройства NVMe",
		Version:     "1.5.0",
		Recommended: true,
		Platforms:   []string{"linux"},
		Requires:    []string{"storage.nvme.smart"},
		Tools: []sdk.Tool{{
			Binary:      "nvme",
			Description: "Читать SMART контроллеров NVMe",
			Packages:    map[string]string{"arch": "nvme-cli"},
		}},
	})
}

const (
	normal = iota
	unknown
	warning
	critical
)

func check(in sdk.Input) sdk.Result {
	devices, err := sdk.Fact[[]facts.NVMe](in, "storage.nvme.smart")
	if err != nil {
		return sdk.Unknown(in.Text("empty", "Нет данных NVMe"))
	}
	if len(devices) == 0 {
		return sdk.Skip(in.Text("none", "Контроллеры NVMe не обнаружены"))
	}
	level := normal
	var details []string
	var metrics []sdk.Metric
	for _, d := range devices {
		severity, message := assess(in, d.NVMeHealth)
		state, summary := controllerStatus(in, d.NVMeHealth)
		if d.CacheAge != nil {
			message = in.Text("cached", "UDisks2 · {0} с назад", fmt.Sprint(*d.CacheAge)) + " · " + message
		}
		if summary != "" {
			message = summary + " · " + message
		}
		severity = max(severity, state)
		if len(metrics) <= 250 {
			metrics = append(metrics, controllerMetrics(in, d.NVMeHealth)...)
		}
		label := strings.TrimSpace(d.Controller + " " + d.Model)
		details = append(details, label+" · "+message)
		level = max(level, severity)
	}
	n := fmt.Sprintf("NVMe · %d · ", len(devices))
	result := sdk.Pass(n + in.Text("ok", "SMART без предупреждений"))
	switch level {
	case critical:
		result = sdk.Critical(n + in.Text("critical", "критическое предупреждение NVMe"))
	case warning:
		result = sdk.Warn(n + in.Text("warn", "проверьте показатели NVMe"))
	case unknown:
		result = sdk.Unknown(n + in.Text("unknown", "SMART доступен не полностью"))
	}
	result.Details = details
	result.Metrics = metrics
	return result
}

func assess(in sdk.Input, d sdk.NVMeHealth) (int, string) {
	switch d.Error {
	case "stale":
		return unknown, in.Text("stale", "данные SMART старше 30 минут")
	case "missing_tool":
		return unknown, in.Text("tool_missing", "Утилита nvme не найдена. Установите nvme-cli")
	case "permission":
		return unknown, in.Text("permission", "нет прав на чтение SMART. Проверьте доступ к /dev/{0}", d.Controller)
	case "invalid":
		return unknown, in.Text("invalid", "некорректный ответ SMART. Проверьте поддержку JSON в nvme-cli")
	case "timeout":
		return unknown, in.Text("timeout", "истекло время чтения SMART. Повторите проверку при низкой нагрузке")
	}
	s := d.SMART
	if s == nil || d.Error != "" {
		return unknown, in.Text("missing", "не удалось прочитать SMART. Проверьте состояние контроллера и версию nvme-cli")
	}
	level := normal
	var fields []string
	if s.Warning != nil {
		fields = append(fields, in.Text("flags", "флаги {0}", fmt.Sprintf("0x%02x", *s.Warning)))
		if *s.Warning != 0 {
			level = critical
			fields = append(fields, warningNames(in, *s.Warning)...)
		}
	}
	if s.Used != nil {
		fields = append(fields, in.Text("wear", "износ {0}%", fmt.Sprint(*s.Used)))
		if *s.Used >= 100 {
			level = max(level, warning)
		}
	}
	if s.Spare != nil && s.Threshold != nil {
		fields = append(fields, in.Text("spare", "резерв {0}% (порог {1}%)", fmt.Sprint(*s.Spare), fmt.Sprint(*s.Threshold)))
		if *s.Spare < *s.Threshold {
			level = max(level, warning)
		}
	}
	if s.MediaErrors != nil {
		fields = append(fields, in.Text("errors", "ошибок носителя {0}", s.MediaErrors.String()))
		if s.MediaErrors.String() != "0" {
			level = max(level, warning)
		}
	}
	if s.Warning == nil || s.Used == nil || s.Spare == nil || s.Threshold == nil || s.MediaErrors == nil {
		fields = append(fields, in.Text("partial", "неполные данные SMART"))
		level = max(level, unknown)
	}
	return level, strings.Join(fields, ", ")
}

func warningNames(in sdk.Input, flags uint8) []string {
	var names []string
	for bit, entry := range []struct{ key, ru string }{
		{"spare_low", "резерв ниже порога"},
		{"temp_flag", "температура за пределами нормы"},
		{"reliability", "снижена надёжность"},
		{"readonly", "носитель доступен только для чтения"},
		{"backup", "сбой резервного питания памяти"},
		{"pmr", "область постоянной памяти ненадёжна или доступна только для чтения"},
	} {
		if flags&(1<<bit) != 0 {
			names = append(names, in.Text(entry.key, entry.ru))
		}
	}
	return names
}

func controllerStatus(in sdk.Input, d sdk.NVMeHealth) (int, string) {
	var parts []string
	level := normal
	if d.State != "" {
		parts = append(parts, in.Text("state", "состояние контроллера")+" "+d.State)
		if d.State != "live" {
			level = warning
		}
	}
	if d.Temperature == nil {
		return level, strings.Join(parts, ", ")
	}
	parts = append(parts, fmt.Sprintf("%.1f °C", *d.Temperature))
	switch {
	case d.Critical != nil && *d.Critical > 0 && *d.Temperature >= *d.Critical:
		level = critical
	case d.Max != nil && *d.Max > 0 && *d.Temperature >= *d.Max:
		level = warning
	default:
		return level, strings.Join(parts, ", ")
	}
	parts = append(parts, in.Text("high", "достигнут температурный порог"))
	return level, strings.Join(parts, ", ")
}

func controllerMetrics(in sdk.Input, d sdk.NVMeHealth) []sdk.Metric {
	var values []sdk.Metric
	add := func(key, label, unit string, value float64) {
		values = append(values, sdk.Metric{Key: d.Controller + "." + key, Label: d.Controller + " · " + label, Value: value, Kind: "gauge", Unit: unit})
	}
	if d.Temperature != nil {
		add("temperature", in.Text("temp", "Температура контроллера"), "°C", *d.Temperature)
	}
	if d.SMART == nil || d.Error != "" {
		return values
	}
	s := d.SMART
	// Оценка износа может превышать 100 %.
	if s.Used != nil {
		add("wear", in.Text("wear.label", "Износ"), "%", float64(*s.Used))
	}
	if s.Spare != nil {
		add("spare", in.Text("spare.label", "Резерв"), "%", float64(*s.Spare))
	}
	if s.MediaErrors != nil {
		if n, err := s.MediaErrors.Int64(); err == nil && n >= 0 && n <= 1<<53 {
			values = append(values, sdk.Metric{Key: d.Controller + ".media_errors", Label: d.Controller + " · " + in.Text("errors.label", "Ошибки носителя"), Value: float64(n), Kind: "counter"})
		}
	}
	return values
}
