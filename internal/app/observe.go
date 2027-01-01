package app

import (
	"context"
	"time"

	"github.com/Hecatoncheir/doctor/internal/host"
)

type Observation struct {
	Report
	Samples   int             `json:"samples"`
	ElapsedMS int64           `json:"elapsed_ms"`
	Timeline  []ReadingStatus `json:"timeline"`
}

type ReadingStatus struct {
	AtMS   int64  `json:"at_ms"`
	Status string `json:"status"`
}

// Копия настроек и история датчиков существуют только в пределах одного запроса.
func (a App) ObserveTemperature(ctx context.Context, duration time.Duration, notify func(Report)) (Observation, error) {
	const id = "hardware.sensors"
	a.Settings.History.Enabled = false
	opt := runOptions{exact: id, thermal: &host.ThermalHistory{}, monitor: true, notify: notify}
	return observe(ctx, duration, 3*time.Second, func() Report { return a.run(ctx, id, opt) })
}

func observe(ctx context.Context, duration, interval time.Duration, read func() Report) (Observation, error) {
	var result Observation
	start := time.Now()
	var until time.Time
	for {
		if err := ctx.Err(); err != nil {
			return Observation{}, err
		}
		result.Report = read()
		if err := ctx.Err(); err != nil {
			return Observation{}, err
		}
		if until.IsZero() {
			until = time.Now().Add(duration)
		}
		elapsed := time.Since(start)
		result.ElapsedMS = elapsed.Milliseconds()
		if len(result.Results) != 1 || len(result.Errors) > 0 {
			return result, nil
		}
		status := result.Results[0].Status
		result.Timeline = append(result.Timeline, ReadingStatus{result.ElapsedMS, status})
		if status == "SKIP" || status == "ERROR" {
			return result, nil
		}
		if status != "UNKNOWN" {
			result.Samples++
		}
		remaining := time.Until(until)
		if result.Samples == 0 || remaining <= 0 {
			return result, nil
		}
		timer := time.NewTimer(min(interval, remaining))
		select {
		case <-ctx.Done():
			timer.Stop()
			return Observation{}, ctx.Err()
		case <-timer.C:
		}
	}
}
