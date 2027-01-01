package main

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		Category: "hardware", Profiles: []string{"hardware", "performance"},
		Monitoring: &sdk.Monitoring{Supported: true, Interval: 3}, Execution: &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {
			"name":         "Temperature sensors",
			"tool.sensors": "Read temperature sensors",
			"empty":        "No temperature readings",
			"critical":     "critical sensor limit",
			"limit":        "sensor limit",
			"estimate":     "Doctor advisory threshold",
			"peak":         "Maximum {0} \u00b7 total {1}",
		}},
		Run:       check,
		ID:        "hardware.sensors",
		Name:      "Датчики температуры",
		Version:   "1.5.0",
		Platforms: []string{"linux"},
		Requires:  []string{"hardware.sensors"},
		Tools: []sdk.Tool{{
			Binary:      "sensors",
			Description: "Читать показания температурных датчиков",
			Packages:    map[string]string{"arch": "lm_sensors"},
		}},
	})
}

func reading(t facts.Temperature) string {
	device := t.Chip
	if t.Device != "" {
		device = t.Device + " (" + t.Chip + ")"
	}
	return fmt.Sprintf("%.1f °C · %s · %s", t.Celsius, device, t.Label)
}

const advisoryLimit = 80

// Для отдельных датчиков NVMe встречаются фиктивные пределы выше 65000 °C.
func validLimit(limit *float64) bool {
	return limit != nil && *limit > 0 && *limit <= 200
}

func assess(in sdk.Input, t facts.Temperature) sdk.Result {
	line := reading(t)
	status := "INFO"
	if validLimit(t.Max) && (!validLimit(t.Critical) || *t.Max <= *t.Critical) {
		line += fmt.Sprintf(" · %s %.2f °C", in.Text("limit", "порог датчика"), *t.Max)
		if t.Celsius >= *t.Max {
			status = "WARN"
		}
	} else if strings.HasPrefix(t.Chip, "nvme-") && !validLimit(t.Critical) {
		line += fmt.Sprintf(" · %s %.2f °C", in.Text("estimate", "ориентир Doctor"), float64(advisoryLimit))
		if t.Celsius >= advisoryLimit {
			status = "WARN"
		}
	}
	if validLimit(t.Critical) {
		line += fmt.Sprintf(" · %s %.2f °C", in.Text("critical", "критический порог датчика"), *t.Critical)
		if t.Celsius >= *t.Critical {
			status = "CRITICAL"
		}
	}
	return sdk.Result{Status: status, Message: line}
}

func check(in sdk.Input) sdk.Result {
	values, err := sdk.Fact[[]facts.Temperature](in, "hardware.sensors")
	if err != nil || len(values) == 0 {
		return sdk.Unknown(in.Text("empty", "Нет показаний температуры"))
	}
	peak := values[0]
	worst := sdk.Info("")
	details := make([]string, 0, len(values))
	var metrics []sdk.Metric
	for i, v := range values {
		if i < 85 {
			metrics = append(metrics, sensorMetrics(i, v)...)
		}
		if v.Celsius > peak.Celsius {
			peak = v
		}
		alert := assess(in, v)
		if alert.Status == "INFO" {
			details = append(details, alert.Message)
			continue
		}
		details = append(details, alert.Status+" · "+alert.Message)
		if worst.Status == "INFO" || alert.Status == "CRITICAL" {
			worst = alert
		}
	}
	summary := in.Text("peak", "Максимум {0} · всего {1}", reading(peak), fmt.Sprint(len(values)))
	if worst.Status == "INFO" {
		worst.Message = summary
	} else {
		details = append([]string{summary}, details...)
	}
	worst.Details = details
	worst.Metrics = metrics
	return worst
}

// Порог датчика и ориентир Doctor имеют разное происхождение.
func sensorMetrics(i int, t facts.Temperature) []sdk.Metric {
	key := fmt.Sprintf("sensor.%d", i)
	name := t.Label + " · " + t.Chip
	if len(name) > 160 {
		name = fmt.Sprintf("№ %d", i+1)
	}
	var values []sdk.Metric
	add := func(suffix string, value float64) {
		values = append(values, sdk.Metric{Key: key + suffix, Label: name, Value: value, Unit: "°C", Kind: "gauge"})
	}
	add("", t.Celsius)
	if validLimit(t.Max) && (!validLimit(t.Critical) || *t.Max <= *t.Critical) {
		add(".limit", *t.Max)
	} else if strings.HasPrefix(t.Chip, "nvme-") && !validLimit(t.Critical) {
		add(".advisory", advisoryLimit)
	}
	if validLimit(t.Critical) {
		add(".critical", *t.Critical)
	}
	return values
}
