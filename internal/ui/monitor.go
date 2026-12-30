package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Hecatoncheir/doctor/internal/presentation"
)

type tickMsg struct{}

type monitor struct {
	updated      time.Time
	paused, busy bool
}

func (w monitor) label(style presentation.Style) string {
	status := style.Text("monitor.schedule")
	if w.paused {
		status = style.Text("paused")
	} else if w.busy {
		status = style.Text("refresh")
	}
	return w.updated.Format("15:04:05") + " · " + status
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m menu) updateMonitor(msg tea.Msg) (tea.Model, tea.Cmd) {
	w := m.watch
	if w == nil {
		return m, nil
	}
	switch key := msg.(type) {
	case tea.KeyPressMsg:
		if key.String() == "p" {
			w.paused = !w.paused
			return m, nil
		}
		if w.busy {
			return m, nil
		}
		w.busy = true
		return m, m.feed.request("manual")
	default:
		if w.paused || w.busy {
			return m, tick()
		}
		w.busy = true
		return m, tea.Batch(tick(), m.feed.request("tick"))
	}
}
