package ui

import (
	"cmp"
	"slices"
	"strconv"
)

func group(id string) int {
	switch id {
	case "hardware.sensors":
		return 0
	case "storage.nvme":
		return 1
	case "system.memory", "storage.space":
		return 2
	case "packages.arch", "system.services":
		return 3
	default:
		return 4
	}
}

func sortBlocks(rows []ReportLine) {
	slices.SortStableFunc(rows, func(a, b ReportLine) int { return cmp.Compare(group(a.ID), group(b.ID)) })
}

type block struct {
	title      string
	body       []string
	start, end int
	active     bool
}

// Штатные проверки объединены по назначению. У сторонних модулей свой блок.
func (m menu) blocks(width int) []block {
	var blocks []block
	for i, r := range m.checks {
		g := group(r.ID)
		merged := g == 2 || g == 3
		if !merged || i == 0 || group(m.checks[i-1].ID) != g {
			title := r.Name
			if g == 2 {
				title = m.style.Text("resources")
			}
			if g == 3 {
				title = m.style.Text("system")
			}
			blocks = append(blocks, block{title: title, start: i})
		}
		b := &blocks[len(blocks)-1]
		b.end = i + 1
		if len(b.body) > 0 {
			b.body = append(b.body, "")
		}
		marker := "  "
		if i == m.cursor {
			marker = m.paint("accent", "› ")
			b.active = true
		}
		label := marker + m.status(r.Status)
		if merged {
			label += "  " + r.Name
		}
		if r.Interval > 0 {
			label += m.paint("muted", " · "+strconv.Itoa(r.Interval)+" "+m.style.Text("seconds"))
		} else {
			label += m.paint("muted", " · "+m.style.Text("monitor.once"))
		}
		b.body = append(b.body, label)
		b.body = append(b.body, wrap(r.Text, width)...)
		b.body = append(b.body, m.metricLines(r, width, true)...)
	}
	return blocks
}

func (m *menu) layoutGrid() {
	cols := 1
	if m.contentWidth() >= 76 {
		cols = 2
	}
	w := (m.contentWidth() - 2*(cols-1)) / cols
	blocks := m.blocks(w - 4)
	for i := 0; i < len(blocks); i += cols {
		pair := blocks[i:min(len(blocks), i+cols)]
		height := max(len(pair[0].body), len(pair[len(pair)-1].body))
		var row []string
		for _, b := range pair {
			lines := m.frame(b.title, b.body, w, height, b.active)
			if row == nil {
				row = lines
			} else {
				row = beside(row, lines)
			}
			for j := b.start; j < b.end; j++ {
				m.sections[j].start = len(m.lines)
				m.sections[j].end = len(m.lines) + len(lines)
			}
		}
		m.lines = append(m.lines, row...)
	}
	for _, n := range m.notices {
		m.lines = append(m.lines, wrap(n, m.contentWidth())...)
	}
	m.offset = min(m.offset, max(0, len(m.lines)-m.page()))
}
