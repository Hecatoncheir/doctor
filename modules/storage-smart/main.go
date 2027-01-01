package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.smart", Name: "SMART дисков SATA", Version: "1.1.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.smart"}, Profiles: []string{"storage", "hardware"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 1800},
		Execution:  &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name":          "SATA drive SMART",
			"tool.smartctl": "Read SATA SMART status",
			"missing":       "No SMART data",
			"none":          "No direct SATA devices",
			"sleep":         "Standby",
			"unknown":       "SMART access incomplete",
			"ok":            "No SMART warnings",
			"warn":          "Review SMART attributes",
			"critical":      "SMART failure",
			"tool_missing":  "smartctl is missing. Install smartmontools",
			"read":          "SMART read failed. Check drive support in smartctl",
			"permission":    "SMART access denied. Check read permissions for /dev/{0}",
			"invalid":       "Invalid SMART data. Check smartctl JSON support",
			"timeout":       "SMART read timed out. Retry when the drive is idle",
			"power":         "Unknown power state. Retry when the drive is active",
			"partial":       "Incomplete data. Check which fields smartctl reports",
			"reallocated":   "Reallocated sectors",
			"pending":       "Pending sectors",
			"uncorrectable": "Offline uncorrectable",
			"crc":           "CRC errors",
			"temp":          "Temperature",
			"past":          "Previous threshold or log warning",
		}},
		Tools: []sdk.Tool{{Binary: "smartctl", Description: "Прочитать SMART дисков SATA", Packages: map[string]string{"arch": "smartmontools"}}},
		Run:   check,
	})
}

const (
	sleep = iota
	normal
	unknown
	warning
	critical
)

func check(in sdk.Input) sdk.Result {
	devices, err := sdk.Fact[[]sdk.ATAHealth](in, "storage.smart")
	if err != nil {
		return sdk.Unknown(in.Text("missing", "Нет данных SMART"))
	}
	if len(devices) == 0 {
		return sdk.Skip(in.Text("none", "Нет дисков с прямым подключением SATA"))
	}
	level := sleep
	var details []string
	var metrics []sdk.Metric
	for _, v := range devices {
		state, text, values := assess(in, v)
		level = max(level, state)
		label := v.Device
		if v.Rotational != nil {
			if *v.Rotational {
				label += " HDD"
			} else {
				label += " SSD"
			}
		}
		if v.Model != "" {
			label += " " + v.Model
		}
		details = append(details, label+" · "+text)
		if len(metrics)+len(values) <= 256 {
			metrics = append(metrics, values...)
		}
	}
	r := summary(in, level)
	r.Message = fmt.Sprintf("SATA · %d · %s", len(devices), r.Message)
	r.Details = details
	r.Metrics = metrics
	return r
}

func summary(in sdk.Input, level int) sdk.Result {
	switch level {
	case critical:
		return sdk.Critical(in.Text("critical", "SMART сообщает о неисправности"))
	case warning:
		return sdk.Warn(in.Text("warn", "Проверьте показатели SMART"))
	case unknown:
		return sdk.Unknown(in.Text("unknown", "SMART доступен не полностью"))
	case sleep:
		return sdk.Skip(in.Text("sleep", "Режим ожидания"))
	default:
		return sdk.Pass(in.Text("ok", "SMART без предупреждений"))
	}
}

func accessError(in sdk.Input, code, device string) string {
	switch code {
	case "timeout":
		return in.Text("timeout", "Истекло время чтения SMART. Повторите проверку при низкой нагрузке")
	case "missing_tool":
		return in.Text("tool_missing", "Утилита smartctl не найдена. Установите smartmontools")
	case "permission":
		return in.Text("permission", "Нет прав на чтение SMART. Проверьте доступ к /dev/{0}", device)
	case "invalid":
		return in.Text("invalid", "Некорректный ответ SMART. Проверьте поддержку JSON в smartctl")
	case "power_unknown":
		return in.Text("power", "Режим питания неизвестен. Повторите проверку после пробуждения диска")
	default:
		return in.Text("read", "Не удалось прочитать SMART. Проверьте поддержку диска в smartctl")
	}
}

func assess(in sdk.Input, v sdk.ATAHealth) (int, string, []sdk.Metric) {
	if v.Error == "standby" {
		return sleep, in.Text("sleep", "Режим ожидания"), nil
	}
	if v.Error != "" {
		return unknown, accessError(in, v.Error, v.Device), nil
	}
	level := normal
	var fields []string
	var metrics []sdk.Metric
	if v.Passed == nil || v.ExitCode&7 != 0 {
		level = unknown
		fields = append(fields, in.Text("partial", "Неполные данные. Проверьте доступные поля в отчёте smartctl"))
	}
	if v.ExitCode&0xe0 != 0 {
		level = warning
		fields = append(fields, in.Text("past", "Есть записи об ошибках или прошлых превышениях порогов"))
	}
	if v.ExitCode&0x18 != 0 || v.Passed != nil && !*v.Passed {
		level = critical
		fields = append(fields, in.Text("critical", "SMART сообщает о неисправности"))
	}
	if v.Temperature != nil {
		fields = append(fields, fmt.Sprintf("%d °C", *v.Temperature))
		metrics = append(metrics, sdk.Metric{Key: v.Device + ".temperature", Label: v.Device + " · " + in.Text("temp", "Температура"), Kind: "gauge", Value: float64(*v.Temperature), Unit: "°C"})
	}
	for _, a := range []struct {
		key, ru string
		value   *uint64
	}{
		{"reallocated", "Переназначенные секторы", v.Reallocated},
		{"pending", "Нестабильные секторы", v.Pending},
		{"uncorrectable", "Неисправимые ошибки", v.Uncorrectable},
		{"crc", "Ошибки CRC", v.CRC},
	} {
		if a.value == nil {
			continue
		}
		label := in.Text(a.key, a.ru)
		if *a.value > 0 {
			level = max(level, warning)
		}
		fields = append(fields, fmt.Sprintf("%s %d", label, *a.value))
		metrics = append(metrics, sdk.Metric{Key: v.Device + "." + a.key, Label: v.Device + " · " + label, Kind: "gauge", Value: float64(*a.value)})
	}
	if level == normal {
		fields = append(fields, "SMART OK")
	}
	return level, strings.Join(fields, ", "), metrics
}
