package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Run:         check,
		ID:          "storage.nvme",
		Name:        "Устройства NVMe",
		Version:     "1.1.0",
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
	devices, err := sdk.Fact[[]sdk.NVMeHealth](in, "storage.nvme.smart")
	if err != nil {
		return sdk.Unknown("Нет данных NVMe")
	}
	if len(devices) == 0 {
		return sdk.Skip("Контроллеры NVMe не обнаружены")
	}
	level := normal
	var details []string
	for _, d := range devices {
		severity, message := assess(d)
		label := strings.TrimSpace(d.Controller + " " + d.Model)
		details = append(details, label+" · "+message)
		level = max(level, severity)
	}
	n := fmt.Sprintf("NVMe · %d · ", len(devices))
	result := sdk.Pass(n + "SMART без предупреждений")
	switch level {
	case critical:
		result = sdk.Critical(n + "критическое предупреждение SMART")
	case warning:
		result = sdk.Warn(n + "проверьте показатели SMART")
	case unknown:
		result = sdk.Unknown(n + "SMART доступен не полностью")
	}
	result.Details = details
	return result
}

func assess(d sdk.NVMeHealth) (int, string) {
	switch d.Error {
	case "permission":
		return unknown, "нет прав на чтение SMART"
	case "invalid":
		return unknown, "некорректный ответ SMART"
	case "timeout":
		return unknown, "истекло время чтения SMART"
	}
	s := d.SMART
	if s == nil || d.Error != "" {
		return unknown, "SMART недоступен"
	}
	level := normal
	var fields []string
	if s.Warning != nil {
		fields = append(fields, fmt.Sprintf("флаги 0x%02x", *s.Warning))
		if *s.Warning != 0 {
			level = critical
		}
	}
	if s.Used != nil {
		fields = append(fields, fmt.Sprintf("износ %d%%", *s.Used))
		if *s.Used >= 100 {
			level = max(level, warning)
		}
	}
	if s.Spare != nil && s.Threshold != nil {
		fields = append(fields, fmt.Sprintf("резерв %d%% (порог %d%%)", *s.Spare, *s.Threshold))
		if *s.Spare < *s.Threshold {
			level = max(level, warning)
		}
	}
	if s.MediaErrors != nil {
		fields = append(fields, "ошибок носителя "+s.MediaErrors.String())
		if s.MediaErrors.String() != "0" {
			level = max(level, warning)
		}
	}
	if len(fields) != 4 {
		fields = append(fields, "неполные данные SMART")
		level = max(level, unknown)
	}
	return level, strings.Join(fields, ", ")
}
