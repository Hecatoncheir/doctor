package ui

import (
	tea "charm.land/bubbletea/v2"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// До выхода из подробностей сохраняем набор программ, даже если пришёл новый замер.
type toolPicker struct {
	tools   []p.Tool
	checked []bool
	rows    map[int]int
}

func (s *toolPicker) selected(current int) []p.Tool {
	var tools []p.Tool
	for i, checked := range s.checked {
		if checked {
			tools = append(tools, s.tools[i])
		}
	}
	if len(tools) == 0 {
		return []p.Tool{s.tools[current]}
	}
	return tools
}

// Все строки перенесённого описания относятся к одной программе.
func (m *menu) appendTools(tools []p.Tool, width int) {
	if m.picker != nil {
		tools = m.picker.tools
	}
	if len(tools) == 0 {
		return
	}
	m.lines = append(m.lines, "")
	m.lines = append(m.lines, wrap(m.style.Text("suggested"), width)...)
	if m.inDetails() && m.picker == nil {
		m.picker = &toolPicker{tools: tools, checked: make([]bool, len(tools))}
	}
	current, selected := m.toolAtCursor()
	if m.picker != nil {
		m.picker.rows = make(map[int]int)
	}
	for i, t := range tools {
		start := len(m.lines)
		m.appendTool(t, i, width)
		// После переноса строк курсор остаётся на той же программе.
		if selected && i == current {
			m.detailCursor = max(start, min(m.detailCursor, len(m.lines)-1))
		}
	}
}

func (m *menu) appendTool(tool p.Tool, index, width int) {
	prefix := "[ ] "
	if m.picker != nil && m.picker.checked[index] {
		prefix = "[✓] "
	}
	for _, part := range wrap(tool.Binary+" · "+tool.Description, width-4) {
		if m.picker != nil {
			m.picker.rows[len(m.lines)] = index
		}
		m.lines = append(m.lines, prefix+part)
		prefix = "    "
	}
}

func (m menu) toolAtCursor() (int, bool) {
	if m.picker == nil || m.optionIndex() >= 0 {
		return 0, false
	}
	index, ok := m.picker.rows[m.detailCursor]
	return index, ok
}

func (m menu) pickTool(index int, key string) (tea.Model, tea.Cmd) {
	if key == "enter" {
		return m.beginInstall(m.checks[m.cursor].ID, m.picker.selected(index))
	}
	m.picker.checked[index] = !m.picker.checked[index]
	m.layout()
	return m, nil
}
