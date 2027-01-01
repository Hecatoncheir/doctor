package ui

import (
	"fmt"
	"math"
	"strings"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"github.com/charmbracelet/x/ansi"
)

const splitWidth = 100

func (m menu) panels() bool {
	return m.report && len(m.checks) > 0 && (m.watch != nil || m.width >= splitWidth || m.pane == detailsPane)
}

func (m menu) grid() bool { return m.watch != nil && !m.full() && len(m.checks) > 0 }

func (m menu) leftWidth() int {
	if m.full() {
		return 0
	}
	return min(48, m.contentWidth()*39/100)
}

func wrap(s string, width int) []string {
	return strings.Split(ansi.Wrap(Clean(s), max(1, width), ""), "\n")
}

func (m menu) metricLines(r ReportLine, width int, compact bool) []string {
	if len(r.Metrics) == 0 {
		if r.UsedPercent == nil {
			return nil
		}
		label := fmt.Sprintf("%s %.1f %%", m.style.Text("used"), *r.UsedPercent)
		return []string{m.meter(label, *r.UsedPercent, width)}
	}
	var lines []string
	for _, v := range r.Metrics {
		label := metricLabel(v)
		if compact && v.Min == nil {
			continue
		}
		if v.Min != nil && v.Max != nil && ansi.StringWidth(label)+6 <= width {
			percent := (v.Value - *v.Min) / (*v.Max - *v.Min) * 100
			lines = append(lines, m.meter(label, percent, width))
		} else if !compact {
			lines = append(lines, wrap(label, width)...)
		}
		if compact {
			break
		}
	}
	return lines
}

func metricLabel(v p.Metric) string {
	return strings.TrimSpace(fmt.Sprintf("%s %.2f %s", v.Label, v.Value, v.Unit))
}

func (m menu) meter(label string, n float64, width int) string {
	if math.IsNaN(n) || n < 0 || n > 100 {
		return label
	}
	w := max(0, width-ansi.StringWidth(label)-2)
	filled := int(float64(w)*n/100 + .5)
	return m.paint("meter", strings.Repeat("█", filled)) + m.paint("border", strings.Repeat("░", w-filled)) + "  " + label
}

func (m menu) detailWidth() int {
	if m.full() {
		return m.contentWidth() - 4
	}
	return m.contentWidth() - m.leftWidth() - 6
}

func (m *menu) layoutPanels() {
	for _, r := range m.checks {
		m.sections = append(m.sections, section{id: r.ID})
	}
	if m.grid() {
		m.layoutGrid()
		return
	}
	width := m.detailWidth()
	i := m.cursor
	if i >= len(m.checks) {
		i = m.previous
	}
	r := m.checks[i]
	m.lines = wrap(r.Name+"  ·  "+r.ID, width)
	for i := range m.lines {
		m.lines[i] = m.paint("muted", m.lines[i])
	}
	m.lines = append(m.lines, "")
	for _, line := range wrap(r.Text, width) {
		m.lines = append(m.lines, m.paint("accent", line))
	}
	if metrics := m.metricLines(r, width, false); len(metrics) > 0 {
		m.lines = append(m.lines, "")
		m.lines = append(m.lines, metrics...)
	}
	if len(r.Details) > 0 {
		m.lines = append(m.lines, "")
	}
	for _, d := range r.Details {
		m.lines = append(m.lines, wrap(d, width)...)
	}
	if len(m.notices) > 0 {
		var notes []string
		for _, n := range m.notices {
			notes = append(notes, wrap(n, width)...)
		}
		m.lines = append(m.lines, "")
		m.lines = append(m.lines, notes...)
	}
	m.appendTools(r.Tools, width)
	m.offset = min(m.offset, max(0, len(m.lines)-m.page()))
	if m.inDetails() {
		m.pointAt(m.detailCursor)
	}
}

func (m menu) frame(title string, body []string, width, height int, active bool) []string {
	role := "border"
	if active {
		role = "accent"
	}
	label := "─ " + ansi.Truncate(title, max(1, width-5), "…") + " "
	tail := strings.Repeat("─", max(0, width-2-ansi.StringWidth(label)))
	heading := "text"
	if active {
		heading = "accent"
	}
	lines := []string{m.paint(role, "┌") + m.paint(heading, label) + m.paint(role, tail+"┐")}
	bar := m.paint(role, "│")
	for i := range height {
		text := ""
		if i < len(body) {
			text = body[i]
		}
		marker := " "
		if active && m.inDetails() && m.offset+i == m.detailCursor {
			marker = m.paint("accent", "›")
			text = m.highlight(ansi.Strip(text), width-4)
		}
		lines = append(lines, bar+marker+pad(text, width-4)+" "+bar)
	}
	return append(lines, m.paint(role, "└"+strings.Repeat("─", max(0, width-2))+"┘"))
}

func beside(left, right []string) []string {
	for i := range left {
		left[i] += "  " + right[i]
	}
	return left
}

func (m menu) split(body []string) []string {
	w, h := m.contentWidth(), m.page()
	r := m.checks[m.cursor]
	label := m.style.Text("details") + " · " + m.statusText(r.Status)
	active := m.inDetails()
	if m.full() {
		return m.frame(label, body, w, h, true)
	}
	left := m.leftWidth()
	selected := 0
	var rows []string
	for i := range m.checks {
		if title := m.groupTitle(i); title != "" {
			rows = append(rows, title)
		}
		if i == m.cursor {
			selected = len(rows)
		}
		row := m.checks[i]
		n := left - 6 - ansi.StringWidth(m.statusText(row.Status))
		name := pad(row.Name, n-1) + " "
		if i == m.cursor && !active {
			rows = append(rows, m.highlight("› "+name+m.statusText(row.Status), left-4))
		} else if i == m.cursor {
			rows = append(rows, m.paint("muted", "› "+name+m.statusText(row.Status)))
		} else {
			rows = append(rows, "  "+name+m.status(row.Status))
		}
	}
	rows = rows[max(0, selected-h+1):]
	if m.cache != "" && len(rows)+3 <= h {
		for len(rows) < h-3 {
			rows = append(rows, "")
		}
		rows = append(rows, m.paint("border", strings.Repeat("─", left-4)), m.paint("muted", m.style.Text("archives")), m.style.Text("cache.free")+"  "+m.paint("meter", m.cache))
	}
	return beside(m.frame(m.style.Text("checks"), rows, left, h, !active), m.frame(label, body, w-left-2, h, active))
}
