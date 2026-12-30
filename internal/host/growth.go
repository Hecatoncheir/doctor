package host

import (
	"context"
	"maps"
	"slices"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// RSSHistory принадлежит одному сеансу мониторинга. Ручные обновления не ускоряют выборку.
type RSSHistory struct {
	frames []rssFrame
}
type rssFrame struct {
	at        time.Time
	processes map[int]procSample
}

func (h *RSSHistory) measure(ctx context.Context) (p.Growth, error) {
	now := time.Now()
	if len(h.frames) == 0 || now.Sub(h.frames[len(h.frames)-1].at) >= 30*time.Second {
		values, err := procSnapshot(ctx)
		if err != nil {
			return p.Growth{}, err
		}
		h.add(rssFrame{now, values})
	}
	return h.series(), nil
}

func (h *RSSHistory) add(f rssFrame) {
	if len(h.frames) == 5 {
		h.frames = slices.Delete(h.frames, 0, 1)
	}
	h.frames = append(h.frames, f)
}

func (h *RSSHistory) series() p.Growth {
	r := p.Growth{Samples: len(h.frames), Processes: []p.RSSSeries{}}
	if len(h.frames) != 5 {
		return r
	}
	last := h.frames[4]
	r.Seconds = last.at.Sub(h.frames[0].at).Seconds()
	for _, pid := range slices.Sorted(maps.Keys(last.processes)) {
		v := last.processes[pid]
		if row, ok := h.match(v); ok {
			r.Processes = append(r.Processes, row)
		}
	}
	return r
}

func (h *RSSHistory) match(v procSample) (p.RSSSeries, bool) {
	row := p.RSSSeries{PID: v.pid, Name: v.name}
	for i, sample := range h.frames {
		prev, ok := sample.processes[v.pid]
		if !ok || prev.started != v.started || prev.name != v.name {
			return row, false
		}
		row.RSS[i] = prev.rss
	}
	return row, true
}
