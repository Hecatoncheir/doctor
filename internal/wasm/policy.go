package wasm

import (
	"fmt"
	"regexp"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

var tagPattern = regexp.MustCompile("^[a-z][a-z0-9_-]{0,47}$")
var metricPattern = regexp.MustCompile("^[a-z][a-z0-9_.-]{0,95}$")

func validatePolicy(m p.Manifest) error {
	if m.Category != "" && !tagPattern.MatchString(m.Category) || len(m.Profiles) > 32 {
		return fmt.Errorf("неверная категория или слишком много профилей")
	}
	seen := map[string]bool{}
	for _, id := range m.Profiles {
		if !tagPattern.MatchString(id) || seen[id] {
			return fmt.Errorf("неверный или повторный профиль %q", id)
		}
		seen[id] = true
	}
	var e p.Execution
	if m.Execution != nil {
		e = *m.Execution
	}
	if e.Cost != "" && e.Cost != "light" && e.Cost != "periodic" && e.Cost != "heavy" {
		return fmt.Errorf("неверная стоимость проверки")
	}
	w := m.Monitoring
	if w == nil {
		return nil
	}
	if !w.Supported && w.Interval != 0 {
		return fmt.Errorf("интервал без мониторинга")
	}
	if !w.Supported {
		return nil
	}
	if e.Cost == "heavy" || e.Privileged {
		return fmt.Errorf("автоматический запуск такой проверки запрещён")
	}
	if w.Interval < 1 || w.Interval > 3600 || e.Cost == "periodic" && w.Interval < 300 {
		return fmt.Errorf("недопустимый интервал мониторинга")
	}
	return nil
}

func validMetrics(metrics []p.Metric) bool {
	if len(metrics) > 256 {
		return false
	}
	seen := map[string]bool{}
	for _, v := range metrics {
		if !metricPattern.MatchString(v.Key) || seen[v.Key] || !plain(v.Label, 160) || v.Unit != "" && !plain(v.Unit, 32) {
			return false
		}
		if v.Kind != "gauge" && v.Kind != "counter" {
			return false
		}
		if (v.Min == nil) != (v.Max == nil) || v.Min != nil && (*v.Min >= *v.Max || v.Value < *v.Min || v.Value > *v.Max) {
			return false
		}
		seen[v.Key] = true
	}
	return true
}
