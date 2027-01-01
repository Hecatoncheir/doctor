package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Hecatoncheir/doctor/internal/app"
	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
)

// В окне доступны только диагностические вызовы. Для первого экрана соблюдаем режим автозапуска.
func desktopCheck(ctx context.Context, q *pb.CheckRequest, send func(*pb.Reading) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	a, err := openApp(ctx)
	if err != nil {
		return err
	}
	defer a.Engine.Close(context.Background())
	a.Settings.History.Enabled = false
	if q.Group && (q.Live || q.Target == "") {
		return fmt.Errorf("не указана проверка категории")
	}
	if q.Live {
		return liveReadings(ctx, a, send)
	}
	target := q.Target
	var failure error
	notify := newResults(func(row app.Item) {
		if failure != nil {
			return
		}
		if failure = send(reading(row)); failure != nil {
			cancel()
		}
	})
	var report app.Report
	if target == "" {
		// Закрытый канал не принимает ручных запусков. После стартовой очереди вызов завершается.
		requests := make(chan string)
		close(requests)
		report = a.Dashboard(ctx, requests, notify)
	} else {
		report = a.RunSelection(ctx, target, q.Group, notify)
	}
	if failure != nil {
		return failure
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(report.Errors) > 0 {
		return fmt.Errorf("ошибки диагностики: %d", len(report.Errors))
	}
	return nil
}

func newResults(emit func(app.Item)) func(app.Report) {
	seen := map[string]string{}
	return func(report app.Report) {
		for _, row := range report.Results {
			if seen[row.ID] == row.DisplayStatus() {
				continue
			}
			seen[row.ID] = row.DisplayStatus()
			emit(row)
		}
	}
}

func reading(row app.Item) *pb.Reading {
	r := &pb.Reading{Id: row.ID, Name: row.Name, GroupName: row.Group, Status: row.DisplayStatus(), Message: row.Message, Details: row.Details, UsedPercent: row.UsedPercent}
	for _, m := range row.Metrics {
		r.Metrics = append(r.Metrics, &pb.Metric{Key: m.Key, Label: m.Label, Value: m.Value, Unit: m.Unit})
	}
	r.UnixMs = time.Now().UnixMilli()
	return r
}

// Для графиков переиспользуем планировщик Doctor, исключая тяжёлые и ручные проверки.
func liveReadings(ctx context.Context, a *app.App, send func(*pb.Reading) error) error {
	selected := map[string]bool{}
	for _, e := range a.Entries {
		selected[e.ID] = a.Settings.Enabled(e) && a.Settings.Automatic(e) && e.Monitoring != nil && e.Monitoring.Supported && (e.Execution == nil || e.Execution.Cost == "light" && !e.Execution.Network && !e.Execution.Privileged)
	}
	a.Settings.Selected = selected
	report := a.Stream(ctx, nil)
	schedule := a.Schedule(report, time.Now())
	var due map[string]bool
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		for _, row := range report.Results {
			if due != nil && !due[row.ID] {
				continue
			}
			r := reading(row)
			r.IntervalSeconds = int32(schedule.Interval(row.ID))
			if err := send(r); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case now := <-ticker.C:
			due = schedule.Due(now)
			if len(due) == 0 {
				continue
			}
			report, _ = schedule.Refresh(ctx, now, false)
		}
	}
}
