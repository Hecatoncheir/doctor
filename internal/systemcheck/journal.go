package systemcheck

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func countMetric(key, label string, n int) sdk.Metric {
	return sdk.Metric{Key: key, Label: label, Kind: "gauge", Value: float64(n)}
}

// Для сопоставления нужны точные группы событий, а не локализованные строки.
func kernelMetrics(in sdk.Input, groups []facts.EventGroup, alerts int) []sdk.Metric {
	var flips, crc int
	for _, g := range groups {
		switch {
		case g.Kind == "NVIDIA DRM Flip timeout":
			flips += g.Count
		case strings.HasPrefix(g.Kind, "DualSense CRC"):
			crc += g.Count
		}
	}
	if flips+crc == 0 {
		return nil
	}
	metrics := []sdk.Metric{countMetric("kernel.alerts", in.Text("alerts", "События ядра, требующие внимания"), alerts)}
	if flips > 0 {
		metrics = append(metrics, countMetric("kernel.flip", "NVIDIA DRM Flip timeout", flips))
	}
	if crc > 0 {
		metrics = append(metrics, countMetric("kernel.dualsense", "DualSense CRC", crc))
	}
	return metrics
}

func dualSense(in sdk.Input) sdk.Result {
	groups, err := sdk.Fact[[]facts.EventGroup](in, "system.kernel")
	if err != nil || groups == nil {
		return missing(in)
	}
	var crc, bluetooth int
	var events []facts.EventGroup
	for _, g := range groups {
		if g.Kind == "bluetooth" {
			bluetooth += g.Count
		}
		if !strings.HasPrefix(g.Kind, "DualSense CRC") {
			continue
		}
		if g.Kind == "DualSense CRC" {
			g.Kind = in.Text("transport", "DualSense CRC (тип подключения неизвестен)")
		}
		events = append(events, g)
		crc += g.Count
	}
	r := eventReport(in, "hardware.dualsense", events)
	if r.Status == "UNKNOWN" {
		return r
	}
	r.Message = fmt.Sprintf("DualSense CRC × %d", crc)
	r.Metrics = []sdk.Metric{countMetric("dualsense.crc", "DualSense CRC", crc)}
	if bluetooth > 0 {
		r.Details = append(r.Details, in.Text("context", "Другие ошибки Bluetooth в той же выборке (связь не установлена) · {0}", fmt.Sprint(bluetooth)))
		if crc == 0 {
			r.Status = "INFO"
		}
	}
	if crc > 0 {
		r.Details = append(r.Details, in.Text("compare", "Сравните работу по USB и Bluetooth в одинаковых условиях. Одной ошибки CRC недостаточно для вывода о сбое беспроводной связи."))
	}
	return r
}
