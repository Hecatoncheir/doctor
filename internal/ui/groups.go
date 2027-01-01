package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Заголовки не участвуют в навигации. Индекс курсора всегда указывает на проверку.
func (m menu) groupTitle(i int) string {
	rows := m.checks
	if rows[i].Group == "" || i > 0 && rows[i-1].Group == rows[i].Group {
		return ""
	}
	done, total := 0, 0
	for _, r := range rows[i:] {
		if r.Group != rows[i].Group {
			break
		}
		if r.Status == "MANUAL" {
			continue
		}
		total++
		if !busy(r.Status) {
			done++
		}
	}
	if total == 0 {
		return m.paint("accent", "─ "+rows[i].Group)
	}
	return m.paint("accent", fmt.Sprintf("─ %s  %d/%d", rows[i].Group, done, total))
}

func busy(status string) bool { return status == "WAIT" || status == "RUN" }

type spinMsg struct{}

func spin() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return spinMsg{} })
}

func (m menu) hasRunning() bool {
	for _, r := range m.checks {
		if r.Status == "RUN" {
			return true
		}
	}
	return false
}

func (m menu) animate() (tea.Model, tea.Cmd) {
	if !m.hasRunning() {
		m.spinning = false
		return m, nil
	}
	m.step = (m.step + 1) % len(spinner)
	if !m.panels() {
		offset := m.offset
		m.layout()
		m.offset = offset
	}
	return m, spin()
}

var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func (m menu) statusText(status string) string {
	switch status {
	case "WAIT":
		return "○"
	case "RUN":
		return spinner[m.step]
	case "MANUAL":
		return "▷ Enter"
	case "PASS":
		return "✓ PASS"
	case "SKIP":
		return "⊘ SKIP"
	case "INFO":
		return "ⓘ INFO"
	case "WARN", "UNKNOWN":
		return "! " + status
	case "ERROR", "CRITICAL", "FAIL":
		return "× " + status
	default:
		return status
	}
}
