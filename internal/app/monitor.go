package app

import (
	"context"
	"time"

	"github.com/Hecatoncheir/doctor/internal/host"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Schedule принадлежит одной сессии. Время следующего запуска отсчитывается от начала замера.
type Schedule struct {
	app       *App
	last      Report
	history   host.RSSHistory
	thermal   host.ThermalHistory
	next      map[string]time.Time
	intervals map[string]int
}

func (a *App) Schedule(initial Report, now time.Time) *Schedule {
	s := &Schedule{app: a, last: initial, next: map[string]time.Time{}, intervals: map[string]int{}}
	for _, e := range a.Entries {
		if e.Monitoring != nil && e.Monitoring.Supported && a.Settings.Enabled(e) && a.System.Applies(e.Manifest) && a.blocked(e, "") == "" {
			s.intervals[e.ID] = e.Monitoring.Interval
			s.next[e.ID] = now.Add(time.Duration(e.Monitoring.Interval) * time.Second)
		}
	}
	return s
}

// StartMonitor сохраняет первый замер в той же сессии, что и последующие.
func (a *App) StartMonitor(ctx context.Context, notify func(Report)) (Report, *Schedule) {
	var thermal host.ThermalHistory
	r := a.run(ctx, "", runOptions{monitor: true, notify: notify, thermal: &thermal})
	schedule := a.Schedule(r, time.Now())
	schedule.thermal = thermal
	return r, schedule
}

// Refresh запускается последовательно. Ручной замер обновляет также разовые лёгкие проверки.
func (s *Schedule) Refresh(ctx context.Context, now time.Time, manual bool) (Report, bool) {
	return s.RefreshProgress(ctx, now, manual, nil)
}

func (s *Schedule) RefreshProgress(ctx context.Context, now time.Time, manual bool, notify func(Report)) (Report, bool) {
	return s.refresh(ctx, now, manual, "", notify)
}

// RefreshOne обновляет выбранную строку, сохраняя интервалы остальных проверок.
func (s *Schedule) RefreshOne(ctx context.Context, now time.Time, id string) (Report, bool) {
	return s.refresh(ctx, now, false, id, nil)
}

func (s *Schedule) refresh(ctx context.Context, now time.Time, manual bool, target string, notify func(Report)) (Report, bool) {
	cached := map[string]p.Result{}
	for _, it := range s.last.Results {
		due, scheduled := s.next[it.ID]
		keep := !manual && (!scheduled || now.Before(due))
		if target != "" {
			keep = it.ID != target
		}
		if keep {
			cached[it.ID] = it.Result
		}
	}
	if !manual && len(cached) == len(s.last.Results) {
		return s.last, false
	}
	var progress func(Report)
	if notify != nil {
		progress = func(r Report) {
			// Пока новый замер не пришёл, оставляем предыдущее показание.
			for i, item := range r.Results {
				if item.Status == Waiting && i < len(s.last.Results) && s.last.Results[i].ID == item.ID {
					r.Results[i] = s.last.Results[i]
				}
			}
			notify(r)
		}
	}
	r := s.app.run(ctx, "", runOptions{monitor: true, target: target, cached: cached, history: &s.history, thermal: &s.thermal, notify: progress})
	if ctx.Err() != nil {
		return s.last, false
	}
	for id, seconds := range s.intervals {
		if _, kept := cached[id]; !kept {
			s.next[id] = now.Add(time.Duration(seconds) * time.Second)
		}
	}
	s.last = r
	return r, true
}

func (s *Schedule) Interval(id string) int { return s.intervals[id] }

// Due показывает, какие результаты следующего Refresh будут новыми.
func (s *Schedule) Due(now time.Time) map[string]bool {
	due := make(map[string]bool)
	for id, next := range s.next {
		if !now.Before(next) {
			due[id] = true
		}
	}
	return due
}
