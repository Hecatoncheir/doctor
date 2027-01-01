package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const reset = "\x1b[0m"

func (m menu) color(role string, bg bool) string {
	hex := m.style.WithDefaults().Colors[role]
	rgb, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 24)
	code := 38
	if bg {
		code = 48
	}
	return fmt.Sprintf("\x1b[%d;2;%d;%d;%dm", code, rgb>>16, rgb>>8&255, rgb&255)
}

func (m menu) paint(role, text string) string { return m.color(role, false) + text + reset }
func (m menu) highlight(text string, width int) string {
	return m.color("selection", true) + m.color("accent", false) + pad(text, width) + reset
}

func statusText(status string) string {
	switch status {
	case "WAIT":
		return "…"
	case "MANUAL":
		return "Enter"
	default:
		return status
	}
}

func (m menu) status(status string) string {
	role := "muted"
	switch status {
	case "PASS":
		role = "success"
	case "INFO":
		role = "accent"
	case "WARN", "UNKNOWN":
		role = "warning"
	case "CRITICAL", "FAIL", "ERROR":
		role = "error"
	}
	return m.paint(role, statusText(status))
}

func pad(s string, n int) string {
	s = ansi.Truncate(s, max(1, n), "…")
	return s + strings.Repeat(" ", max(0, n-ansi.StringWidth(s)))
}

func (m menu) header() string {
	return m.color("accent", true) + m.color("background", false) + "\x1b[1m DOCTOR " + reset + "   " + Clean(m.title)
}
func (m menu) rule() string { return m.paint("border", strings.Repeat("─", m.contentWidth())) }

func (m menu) screen(lines []string, selected int) tea.View {
	width := m.contentWidth()
	lines = lines[:min(len(lines), max(0, m.height-2))]
	for len(lines) < m.height-2 {
		lines = append(lines, "")
	}
	lines = append(lines, m.rule(), m.paint("muted", m.hint(width)))
	base := m.color("background", true) + m.color("text", false)
	for i, line := range lines {
		prefix := "  "
		if i == selected {
			prefix = m.paint("accent", "› ")
		}
		s := pad(prefix+pad(line, width), m.width)
		lines[i] = base + strings.ReplaceAll(s, reset, reset+base) + reset
	}
	view := tea.NewView(strings.Join(lines[:min(len(lines), max(1, m.height))], "\n"))
	view.AltScreen = true
	if m.report && m.optionIndex() < 0 {
		view.MouseMode = tea.MouseModeCellMotion
	}
	return view
}

func (m menu) summary() string {
	counts := map[string]int{}
	for _, r := range m.checks {
		counts[r.Status]++
	}
	total := len(m.checks) - counts["MANUAL"]
	parts := []string{fmt.Sprintf("%s · %d", m.style.Text("checks"), len(m.checks))}
	if counts["WAIT"] > 0 {
		parts = []string{fmt.Sprintf("%s · %d/%d", m.style.Text("run.progress"), total-counts["WAIT"], total)}
	}
	if counts["MANUAL"] > 0 {
		parts = append(parts, fmt.Sprintf("%s %d", m.style.Text("run.deferred"), counts["MANUAL"]))
	}
	for _, status := range []string{"ERROR", "CRITICAL", "FAIL", "WARN", "UNKNOWN", "SKIP", "PASS", "INFO"} {
		if counts[status] > 0 {
			parts = append(parts, m.status(status)+" "+strconv.Itoa(counts[status]))
		}
	}
	return strings.Join(parts, "   ")
}

func (m menu) reportView() tea.View {
	header := m.header()
	if m.watch != nil {
		header += "   " + m.watch.label(m.style)
	}
	note := ""
	if m.search.editing {
		note = m.paint("accent", "/"+m.search.draft+"▏")
	} else if m.installNote != "" {
		note = m.paint("warning", Clean(m.installNote))
	}
	lines := []string{header, m.summary(), note}
	count := min(m.page(), len(m.lines))
	start := min(m.offset, len(m.lines)-count)
	body := m.lines[start : start+count]
	selected := -1
	if m.panels() && !m.grid() {
		lines = append(lines, m.split(body)...)
	} else {
		if !m.grid() && m.optionIndex() < 0 {
			pos := m.sections[m.cursor].start - start
			if pos >= 0 && pos < count {
				selected = len(lines) + pos
			}
		}
		lines = append(lines, body...)
	}
	if count < len(m.lines) {
		lines = append(lines, m.paint("muted", m.position(start, count)))
	}
	return m.screen(lines, selected)
}
