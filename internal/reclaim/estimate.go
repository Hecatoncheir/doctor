// Package reclaim сопоставляет кандидатов на удаление с локальными разделами.
package reclaim

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/mountcheck"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type file struct {
	dev string
	ino uint64
}
type candidate struct {
	source string
	bytes  uint64
}
type Files map[file]candidate

type Forecast struct {
	Next      []string          `json:"next_steps,omitempty"`
	Path      string            `json:"path"`
	Total     uint64            `json:"total_bytes"`
	Before    uint64            `json:"available_bytes"`
	BeforePct float64           `json:"available_percent"`
	Gain      uint64            `json:"estimated_bytes"`
	After     uint64            `json:"projected_bytes"`
	AfterPct  float64           `json:"projected_percent"`
	Remaining uint64            `json:"remaining_to_ten_percent_bytes"`
	Sources   map[string]uint64 `json:"sources"`
}

func (f Forecast) Describe(style presentation.Style) string {
	gib := func(n uint64) string {
		if n > 0 && n < 1<<20 {
			return fmt.Sprintf("%d %s", n, style.Text("bytes"))
		}
		if n > 0 && n < 1<<30 {
			return fmt.Sprintf("%.2f %s", float64(n)/(1<<20), style.Text("mib"))
		}
		return fmt.Sprintf("%.2f %s", float64(n)/(1<<30), style.Text("gib"))
	}
	text := fmt.Sprintf("%s · %s %s (%.2f%%) → %s (%.2f%%) · %s %s", f.Path, style.Text("cache.available"), gib(f.Before), f.BeforePct, gib(f.After), f.AfterPct, style.Text("cache.remaining"), gib(f.Remaining))
	for _, name := range slices.Sorted(maps.Keys(f.Sources)) {
		text += " · " + name + " +" + gib(f.Sources[name])
	}
	return text
}

func (files Files) Merge(other Files) {
	for k, v := range other {
		if _, exists := files[k]; !exists {
			files[k] = v
		}
	}
}

// Используем Bavail из storage.mounts. Зарезервированные блоки не считаются свободными.
func (files Files) Project(mounts []p.Mount) ([]Forecast, bool) {
	return files.project(mounts, homeDevice(), false)
}

func (files Files) Summary(mounts []p.Mount) ([]Forecast, bool) {
	return files.project(mounts, homeDevice(), true)
}

func (files Files) project(mounts []p.Mount, home string, summary bool) ([]Forecast, bool) {
	totals := map[string]map[string]uint64{}
	if summary {
		// Даже если архивов нет, заполненному разделу нужен следующий шаг.
		for _, m := range mounts {
			if !m.ReadOnly && m.Space.Total > 0 && mountcheck.Needed(m.Space.Total, m.Space.Available) > 0 {
				totals[m.Device] = map[string]uint64{}
			}
		}
	}
	for k, v := range files {
		if totals[k.dev] == nil {
			totals[k.dev] = map[string]uint64{}
		}
		totals[k.dev][v.source] += v.bytes
	}
	var rows []Forecast
	for _, m := range mounts {
		available, total := m.Space.Available, m.Space.Total
		sources := totals[m.Device]
		if m.ReadOnly || total == 0 || available > total || sources == nil {
			continue
		}
		delete(totals, m.Device)
		row := Forecast{Path: m.Path, Total: total, Before: available, BeforePct: 100 * float64(available) / float64(total), Sources: sources}
		for _, n := range sources {
			row.Gain += min(n, total-available-row.Gain)
		}
		row.After = available + row.Gain
		row.AfterPct = 100 * float64(row.After) / float64(total)
		row.Remaining = mountcheck.Needed(total, row.After)
		if row.Remaining > 0 {
			row.Next = []string{"doctor check storage.deleted"}
			if home != "" && m.Device == home {
				row.Next = append(row.Next, "doctor check storage.large", "doctor clean shaders --dry-run")
			}
			if m.Type == "btrfs" {
				row.Next = append(row.Next, "doctor check storage.snapshots")
			}
		}
		rows = append(rows, row)
	}
	return rows, len(totals) > 0
}
