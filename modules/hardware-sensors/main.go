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
			"composite":    "overall NVMe temperature",
			"channel":      "additional NVMe channel",
			"alarm":        "hardware alarm",
			"single":       "single reading, duration unknown",
			"short":        "observing for {0} s",
			"sustained":    "sustained for at least {0} s",
			"cooled":       "below threshold again",
			"cpu":          "CPU usage",
			"io":           "disk busy",
			"trend":        "{0} °C over {1} s",
			"cooling":      "cooling after disk activity decreased",
			"low.busy":     "above threshold with disk busy at most 10% for 30 s",
			"unknown":      "threshold unavailable",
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
		Version:   "1.7.0",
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

// Для вывода об устойчивом нагреве требуются соседние замеры без пропусков.
func hotDuration(series *facts.ThermalSeries, limit float64) int64 {
	var age int64
	for _, p := range series.Previous {
		if p.AgeMS <= age || p.AgeMS-age > 7000 || p.Celsius < limit {
			break
		}
		age = p.AgeMS
	}
	return age / 1000
}

func loadText(in sdk.Input, s *facts.ThermalSeries) string {
	if s == nil {
		return ""
	}
	if s.DiskBusy != nil {
		return fmt.Sprintf(" · %s %.1f %%", in.Text("io", "занятость диска"), *s.DiskBusy)
	}
	if s.CPUBusy != nil {
		return fmt.Sprintf(" · %s %.1f %%", in.Text("cpu", "нагрузка CPU"), *s.CPUBusy)
	}
	return ""
}

func threshold(t facts.Temperature) (float64, bool) {
	if validLimit(t.Max) && (!validLimit(t.Critical) || *t.Max <= *t.Critical) {
		return *t.Max, false
	}
	if strings.HasPrefix(t.Chip, "nvme-") && !validLimit(t.Critical) {
		return advisoryLimit, true
	}
	return 0, false
}

func assess(in sdk.Input, t facts.Temperature) sdk.Result {
	line := reading(t)
	if strings.HasPrefix(t.Chip, "nvme-") {
		role := in.Text("channel", "дополнительный канал NVMe")
		if strings.EqualFold(t.Label, "Composite") {
			role = in.Text("composite", "сводная температура NVMe")
		}
		line += " · " + role
	}
	limit, advisory := threshold(t)
	if limit > 0 {
		source := in.Text("limit", "порог датчика")
		if advisory {
			source = in.Text("estimate", "ориентир Doctor")
		}
		line += fmt.Sprintf(" · %s %.2f °C", source, limit)
	}
	critical := validLimit(t.Critical)
	if critical {
		line += fmt.Sprintf(" · %s %.2f °C", in.Text("critical", "критический порог датчика"), *t.Critical)
	} else if limit == 0 {
		line += " · " + in.Text("unknown", "порог неизвестен")
	}
	line += loadText(in, t.Series)
	if strings.HasPrefix(t.Chip, "nvme-") {
		line += diskTrend(in, t, limit)
	}
	if t.Alarm {
		line += " · " + in.Text("alarm", "аппаратная тревога")
	}
	if critical && t.Celsius >= *t.Critical {
		return sdk.Result{Status: "CRITICAL", Message: line}
	}
	if t.Alarm {
		return sdk.Warn(line)
	}
	if limit == 0 {
		return sdk.Info(line)
	}
	if t.Celsius < limit {
		if t.Series != nil && len(t.Series.Previous) > 0 && t.Series.Previous[0].Celsius >= limit {
			line += " · " + in.Text("cooled", "снова ниже порога")
		}
		return sdk.Info(line)
	}
	if t.Series == nil {
		return sdk.Warn(line + " · " + in.Text("single", "разовый замер, длительность неизвестна"))
	}
	seconds := hotDuration(t.Series, limit)
	if seconds >= 30 {
		return sdk.Warn(line + " · " + in.Text("sustained", "устойчивое превышение не менее {0} с", fmt.Sprint(seconds)))
	}
	line += " · " + in.Text("short", "наблюдение {0} с", fmt.Sprint(seconds))
	if advisory {
		return sdk.Info(line)
	}
	return sdk.Warn(line)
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
	if limit, advisory := threshold(t); advisory {
		add(".advisory", limit)
	} else if limit > 0 {
		add(".limit", limit)
	}
	if validLimit(t.Critical) {
		add(".critical", *t.Critical)
	}
	return values
}

// Нагрузка точки описывает интервал между этой и предыдущей точкой.
func diskTrend(in sdk.Input, t facts.Temperature, limit float64) string {
	s := t.Series
	if s == nil || len(s.Previous) == 0 {
		return ""
	}
	var last facts.ThermalPoint
	quiet := true
	busy := s.DiskBusy
	var high *facts.ThermalPoint
	for i, p := range s.Previous {
		if p.AgeMS <= last.AgeMS || p.AgeMS-last.AgeMS > 7000 {
			break
		}
		if busy == nil || *busy > 10 {
			quiet = false
		}
		last = p
		if p.DiskBusy != nil && *p.DiskBusy >= 50 && high == nil {
			high = &s.Previous[i]
		}
		if p.AgeMS >= 30000 {
			break
		}
		busy = p.DiskBusy
	}
	if last.AgeMS < 1000 {
		return ""
	}
	trend := " · " + in.Text("trend", "{0} °C за {1} с", fmt.Sprintf("%+.1f", t.Celsius-last.Celsius), fmt.Sprint(last.AgeMS/1000))
	if high != nil && s.DiskBusy != nil && *s.DiskBusy <= 10 && t.Celsius < high.Celsius {
		trend += " · " + in.Text("cooling", "температура снижается после уменьшения нагрузки")
	}
	if quiet && limit > 0 && t.Celsius >= limit && hotDuration(s, limit) >= 30 {
		trend += " · " + in.Text("low.busy", "превышение при занятости диска не выше 10% за 30 с")
	}
	return trend
}
