package ui

import tea "charm.land/bubbletea/v2"

type paneMode uint8

const (
	checksPane paneMode = iota
	detailsPane
	fullDetails
)

func (m menu) full() bool      { return m.pane == fullDetails || m.inDetails() && m.width < splitWidth }
func (m menu) inDetails() bool { return m.pane != checksPane }

func (m *menu) panelKey(key string) bool {
	if m.inDetails() && m.navigateDetails(key) {
		return true
	}
	wasDetails := m.inDetails()
	switch key {
	case "space", " ":
		if m.full() {
			m.pane = checksPane
		} else {
			m.pane = fullDetails
		}
	case "right", "l":
		if m.inDetails() {
			return true
		}
		m.pane = detailsPane
		if m.watch != nil {
			m.pane = fullDetails
		}
	case "left", "h", "esc":
		if !m.inDetails() {
			return false
		}
		m.pane = checksPane
	default:
		return false
	}
	if m.watch != nil || m.inDetails() && !wasDetails {
		m.offset = 0
		m.detailCursor = 0
	}
	m.layout()
	m.reveal()
	return true
}

func (m *menu) navigateDetails(key string) bool {
	target := m.detailCursor
	switch key {
	case "up", "k":
		target--
		for target > 0 && m.lines[target] == "" {
			target--
		}
	case "down", "j":
		target++
		for target < len(m.lines)-1 && m.lines[target] == "" {
			target++
		}
	case "pgup":
		target -= m.page()
		m.offset = max(0, m.offset-m.page())
	case "pgdown":
		target += m.page()
		m.offset = min(m.offset+m.page(), max(0, len(m.lines)-m.page()))
	case "home":
		target = 0
	case "end":
		target = len(m.lines) - 1
	default:
		return false
	}
	m.pointAt(target)
	return true
}

// Положение курсора в подробностях не меняет выбранную проверку.
func (m *menu) pointAt(line int) {
	m.detailCursor = max(0, min(line, len(m.lines)-1))
	m.offset = min(m.detailCursor, max(m.offset, m.detailCursor-m.page()+1))
}

func (m *menu) wheel(msg tea.MouseWheelMsg) {
	if !m.report || m.optionIndex() >= 0 {
		return
	}
	delta := 1
	switch msg.Button {
	case tea.MouseWheelUp:
		delta = -1
	case tea.MouseWheelDown:
	default:
		return
	}
	if m.panels() && !m.grid() && !m.full() && msg.X < m.leftWidth()+3 {
		m.pane = checksPane
		m.move(delta)
		return
	}
	m.offset = max(0, min(m.offset+3*delta, len(m.lines)-m.page()))
	if m.inDetails() {
		m.detailCursor = max(m.offset, min(m.detailCursor, m.offset+m.page()-1))
	}
}
