package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Для свёрнутых категорий оставляем одну выбираемую строку.
// Исходные результаты нужны для поиска и общей статистики.
func (m menu) grouped() []ReportLine {
	if !m.report || m.watch != nil {
		return m.original
	}
	var out []ReportLine
	for rows := m.original; len(rows) > 0; {
		start := rows[0]
		if start.Group == "" {
			out = append(out, start)
			rows = rows[1:]
			continue
		}
		n := 1
		for n < len(rows) && rows[n].Group == start.Group {
			n++
		}
		open := m.opened[start.Group]
		out = append(out, m.category(rows[:n], open))
		if open {
			out = append(out, rows[:n]...)
		}
		rows = rows[n:]
	}
	return out
}

var priorities = map[string]int{"RUN": 11, "WAIT": 10, "CRITICAL": 9, "FAIL": 8, "ERROR": 7, "WARN": 6, "UNKNOWN": 5, "PASS": 4, "INFO": 3, "SKIP": 2, "MANUAL": 1}

func (m menu) category(rows []ReportLine, open bool) ReportLine {
	first := rows[0]
	arrow := "▸ "
	if open {
		arrow = "▾ "
	}
	header := ReportLine{ID: "group:" + first.ID, Group: first.Group, header: true, Name: arrow + first.Group, Text: m.style.Text("hint.group")}
	done, total := 0, 0
	for _, r := range rows {
		header.Details = append(header.Details, m.statusText(r.Status)+"  "+r.Name)
		if priorities[r.Status] > priorities[header.Status] {
			header.Status = r.Status
		}
		if r.Status == "MANUAL" {
			continue
		}
		total++
		if !busy(r.Status) {
			done++
		}
	}
	if total != 0 {
		header.Name += fmt.Sprintf("  %d/%d", done, total)
	}
	return header
}

func (m *menu) categoryKey(key string) bool {
	if m.inDetails() || m.cursor >= len(m.checks) || !m.checks[m.cursor].header {
		return false
	}
	group := m.checks[m.cursor].Group
	if m.opened == nil {
		m.opened = map[string]bool{}
	}
	switch key {
	case "space", " ":
		m.opened[group] = !m.opened[group]
	case "right", "l":
		m.opened[group] = true
	case "left", "h":
		delete(m.opened, group)
	default:
		return false
	}
	m.layout()
	return true
}

func (m *menu) collapseGroups() {
	if len(m.opened) == 0 {
		return
	}
	option := m.optionIndex()
	selected := m.cursor
	if option >= 0 {
		selected = m.previous
	}
	index, count := 0, 0
	for i, r := range m.checks {
		if !r.header {
			continue
		}
		if i <= selected {
			index = count
		}
		count++
	}
	m.opened = nil
	m.pane = checksPane
	m.cursor = index
	m.previous = index
	if option >= 0 {
		m.cursor = count + option
	}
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
