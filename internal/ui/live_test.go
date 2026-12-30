package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestLiveKeys(t *testing.T) {
	for _, width := range []int{76, 120} {
		m := resize(adaptive(), width, 24)
		f := &feed{ctx: t.Context(), requests: make(chan string, 1), frames: make(chan Frame, 1)}
		m.feed = f
		m.loading = true
		if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil {
			t.Fatal("ранний запуск")
		}
		rows := m.original
		rows[0].Status = "MANUAL"
		f.publish(Frame{})
		f.publish(Frame{Rows: rows})
		next, _ := m.Update(f.next())
		m = next.(menu)
		if m.loading || !strings.Contains(m.View().Content, "Enter") {
			t.Fatal(m.View().Content)
		}
		next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if cmd == nil || next.(menu).accepted || next.(menu).full() || m.expanded[rows[0].ID] {
			t.Fatal("Enter не запустил проверку")
		}
		cmd()
		if len(f.requests) != 1 || <-f.requests != rows[0].ID {
			t.Fatal("отправлен неверный ID")
		}
		rows[0].Status = "WAIT"
		next, _ = m.Update(Frame{Rows: rows})
		m = next.(menu)
		if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil {
			t.Fatal("повторный запуск")
		}
		m = press(m, tea.KeyDown)
		rows[0].Status = "INFO"
		next, _ = m.Update(Frame{Rows: rows})
		m = next.(menu)
		if m.cursor != 1 {
			t.Fatal("изменился выбор")
		}
		m = press(press(m, tea.KeyUp), tea.KeySpace)
		if !(m.full() || m.expanded[rows[0].ID]) {
			t.Fatal("нет подробностей")
		}
		m = press(press(m, tea.KeySpace), tea.KeyTab)
		next, _ = m.Update(Frame{Rows: rows})
		m = press(next.(menu), tea.KeyEnter)
		if !m.accepted || m.optionIndex() != 0 {
			t.Fatal("меню не работает")
		}
	}
}

func TestMonitorKeys(t *testing.T) {
	m := adaptive()
	m.watch = &monitor{paused: true}
	m.feed = &feed{ctx: t.Context(), requests: make(chan string, 1)}
	m.layout()
	m = press(m, tea.KeySpace)
	if !m.full() || m.watch.busy {
		t.Fatal("пробел должен показывать подробности")
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || !m.watch.busy {
		t.Fatal("нет ручного замера")
	}
	cmd()
	if len(m.feed.requests) != 1 || <-m.feed.requests != "check:"+m.checks[0].ID {
		t.Fatal("неверная проверка")
	}
	next, _ = next.Update(Frame{Done: true})
	if m.watch.busy || !m.watch.paused || !next.(menu).full() {
		t.Fatal("потеряно состояние мониторинга")
	}
}
