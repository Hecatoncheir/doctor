package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"github.com/charmbracelet/x/ansi"
)

func TestDetailPaneNavigation(t *testing.T) {
	m := resize(adaptive(), 120, 15)
	m.feed = &feed{ctx: t.Context()}
	m = press(m, tea.KeyRight)
	if !m.inDetails() || m.full() || !strings.Contains(m.View().Content, "Системные службы") {
		t.Fatal(m.View().Content)
	}
	m = press(m, 'j')
	if m.cursor != 0 || !strings.Contains(ansi.Strip(m.View().Content), "›Максимум") {
		t.Fatal(m.View().Content)
	}
	m = press(m, tea.KeyPgDown)
	if m.offset != m.page() {
		t.Fatal(m.offset)
	}
	before := m.detailCursor
	next, _ := m.Update(Frame{Rows: m.original})
	m = next.(menu)
	if m.detailCursor != before || m.offset != m.page() {
		t.Fatal("обновление сбросило прокрутку")
	}
	m = press(m, tea.KeyEnd)
	if !strings.Contains(ansi.Strip(m.View().Content), "›Последний") {
		t.Fatal(m.View().Content)
	}
	m = press(m, tea.KeyHome)
	if m.offset != 0 || m.detailCursor != 0 {
		t.Fatal(m.offset, m.detailCursor)
	}
	for range 30 {
		m = press(m, tea.KeyDown)
	}
	if m.cursor != 0 || m.offset == 0 || m.detailCursor != len(m.lines)-1 {
		t.Fatal(m.cursor, m.offset, m.detailCursor)
	}
	m = press(m, 'k')
	if m.detailCursor != len(m.lines)-2 {
		t.Fatal(m.detailCursor)
	}
	m = press(press(m, 'h'), 'j')
	if m.inDetails() || m.cursor != 1 || m.offset != 0 {
		t.Fatal(m.cursor, m.offset)
	}
}

func TestDetailWheel(t *testing.T) {
	m := resize(adaptive(), 115, 16)
	next, _ := m.Update(tea.MouseWheelMsg{X: 90, Button: tea.MouseWheelDown})
	m = next.(menu)
	if m.cursor != 0 || m.offset != 3 {
		t.Fatal(m.offset, m.cursor)
	}
	m = press(m, 'l')
	next, _ = m.Update(tea.MouseWheelMsg{X: 90, Button: tea.MouseWheelUp})
	m = next.(menu)
	if m.offset != 0 || m.cursor != 0 {
		t.Fatal(m.offset, m.cursor)
	}
	next, _ = m.Update(tea.MouseWheelMsg{X: 8, Button: tea.MouseWheelDown})
	m = next.(menu)
	if m.cursor != 1 || m.inDetails() {
		t.Fatal(m.cursor)
	}
}

func TestRecommendationsFollowCheck(t *testing.T) {
	m := adaptive()
	m.original[1].Tools = []p.Tool{{Binary: "first-tool"}}
	m.original[2].Tools = []p.Tool{{Binary: "another-tool"}}
	m.layout()
	if strings.Contains(m.View().Content, "Рекомендовано к установке") {
		t.Fatal(m.View().Content)
	}
	m = press(m, 'j')
	if !strings.Contains(m.View().Content, "first-tool") || strings.Contains(m.View().Content, "another-tool") {
		t.Fatal(m.View().Content)
	}
	m = press(press(m, 'j'), 'l')
	m = press(m, tea.KeyEnd)
	if i, ok := m.toolAtCursor(); !ok || i != 0 || len(m.picker.tools) != 1 || m.picker.tools[i].Binary != "another-tool" {
		t.Fatal(m.View().Content)
	}
}
