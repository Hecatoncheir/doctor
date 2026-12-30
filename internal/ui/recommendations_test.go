package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"github.com/charmbracelet/x/ansi"
)

func fakeInstaller(_ context.Context, id string, _ []p.Tool) ([]string, error) {
	return []string{id}, nil
}

func toTool(t *testing.T, m menu, want int) menu {
	t.Helper()
	for range len(m.lines) + 1 {
		if i, ok := m.toolAtCursor(); ok && i == want {
			return m
		}
		m = press(m, tea.KeyDown)
	}
	t.Fatalf("строка рекомендации %d недоступна\n%s", want, m.View().Content)
	return m
}

func TestRecommendationFocus(t *testing.T) {
	for _, width := range []int{78, 120} {
		for _, key := range []rune{tea.KeyRight, 'l'} {
			m := resize(adaptive(), width, 24)
			m.feed = &feed{ctx: t.Context(), requests: make(chan string, 1)}
			m.installer = fakeInstaller
			m.original[1].Tools = []p.Tool{{Binary: "glxinfo"}, {Binary: "sensors"}}
			m.layout()
			m = press(m, tea.KeyDown)
			for _, back := range []rune{tea.KeyLeft, 'h', tea.KeyEsc} {
				m = press(m, key)
				view := ansi.Strip(m.View().Content)
				if !m.inDetails() || m.detailCursor != 0 || m.offset != 0 || !strings.Contains(view, "›База пакетов Arch") || !strings.Contains(view, "Рекомендовано к установке") {
					t.Fatal(view)
				}
				if _, ok := m.toolAtCursor(); ok {
					t.Fatal("курсор сразу выбрал программу")
				}
				m = press(m, tea.KeyEnter)
				if m.accepted || m.pending != nil {
					t.Fatal("запрошена установка из заголовка")
				}
				m = toTool(t, m, 0)
				m = press(press(m, 'j'), tea.KeySpace)
				if m.cursor != 1 || !strings.Contains(ansi.Strip(m.View().Content), "›[✓] sensors") {
					t.Fatal(m.View().Content)
				}
				m = press(m, back)
				if m.inDetails() || m.picker != nil || m.accepted || m.cursor != 1 {
					t.Fatal("не удалось вернуться к проверке")
				}
			}
			m = press(toTool(t, press(m, key), 1), tea.KeyEnter)
			if m.accepted || m.pending == nil || len(m.pending.tools) != 1 || m.pending.tools[0].Binary != "sensors" {
				t.Fatal(m.pending)
			}
			err := m.pending.Run()
			next, cmd := m.Update(installedMsg{m.pending.refreshed, err})
			m = next.(menu)
			if cmd == nil || m.inDetails() || m.cursor != 1 || m.pending != nil {
				t.Fatal("не восстановлен выбор")
			}
			cmd()
			if len(m.feed.requests) != 1 || <-m.feed.requests != "packages.arch" {
				t.Fatal("ожидался только ID текущей проверки")
			}
		}
	}
}

func TestRecommendationSelectionDuringRefresh(t *testing.T) {
	m := adaptive()
	m.feed = &feed{ctx: t.Context(), requests: make(chan string, 1)}
	m.installer = fakeInstaller
	m.watch = &monitor{}
	m.options = nil
	m.original[0].Tools = []p.Tool{{Binary: "first"}, {Binary: "second"}, {Binary: "third", Packages: map[string]string{"arch": "third-tools"}}}
	m.layout()
	m = press(toTool(t, press(m, 'l'), 0), tea.KeySpace)
	m.original[0].Tools = []p.Tool{{Binary: "different"}}
	next, _ := m.Update(Frame{Rows: m.original, Done: true, Installer: fakeInstaller})
	m = resize(next.(menu), 60, 15)
	if i, ok := m.toolAtCursor(); !ok || i != 0 {
		t.Fatal("при переносе изменился выбор")
	}
	m = press(m, tea.KeyEnd)
	for _, key := range []rune{tea.KeySpace, 'k', tea.KeyEnter} {
		m = press(m, key)
	}
	if m.pending == nil {
		t.Fatal("нет запроса установки")
	}
	tools := m.pending.tools
	if m.accepted || len(tools) != 2 || tools[0].Binary != "first" || tools[1].Packages["arch"] != "third-tools" {
		t.Fatal(tools)
	}
}

func TestRecommendationScroll(t *testing.T) {
	m := resize(adaptive(), 44, 12)
	m.feed = &feed{ctx: t.Context()}
	m.installer = fakeInstaller
	for i := range 20 {
		m.original[0].Tools = append(m.original[0].Tools, p.Tool{Binary: fmt.Sprintf("tool-%02d", i), Description: strings.Repeat("слово ", 15)})
	}
	m.layout()
	m = press(press(m, 'l'), tea.KeyEnd)
	if i, ok := m.toolAtCursor(); !ok || i != 19 {
		t.Fatal(i, ok)
	}
	m = press(m, tea.KeySpace)
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "[✓] tool-19") {
		t.Fatal(view)
	}
	for _, line := range strings.Split(view, "\n") {
		if ansi.StringWidth(line) > 44 {
			t.Fatal(line)
		}
	}
	m = press(m, tea.KeyEnter)
	if m.pending == nil || len(m.pending.tools) != 1 || m.pending.tools[0].Binary != "tool-19" {
		t.Fatal(m.pending)
	}
}

func TestDetailReentryResetsScroll(t *testing.T) {
	for _, watching := range []bool{false, true} {
		m := resize(adaptive(), 120, 14)
		if watching {
			m.watch = &monitor{}
			m.options = nil
		}
		m.original[0].Tools = []p.Tool{{Binary: "sensors"}}
		m.layout()
		m = press(press(m, 'l'), tea.KeyEnd)
		if m.offset == 0 {
			t.Fatal("нет прокрутки")
		}
		m = press(press(m, 'h'), tea.KeyRight)
		if m.offset != 0 || m.detailCursor != 0 || !strings.Contains(ansi.Strip(m.View().Content), "›Датчики температуры") {
			t.Fatal(m.View().Content)
		}
	}
}

func TestCancelledInstallKeepsDetails(t *testing.T) {
	m := adaptive()
	m.feed = &feed{ctx: t.Context(), requests: make(chan string, 1)}
	m.installer = fakeInstaller
	m.original[2].Tools = []p.Tool{{Binary: "nvme"}}
	m.layout()
	for _, key := range []rune{'j', 'j', 'l', tea.KeyEnd, tea.KeyEnter} {
		m = press(m, key)
	}
	if m.pending == nil {
		t.Fatal("нет запроса установки")
	}
	line := m.detailCursor
	next, cmd := m.Update(installedMsg{err: context.Canceled})
	m = next.(menu)
	if cmd != nil || m.pending != nil || m.cursor != 2 || !m.inDetails() || m.detailCursor != line || len(m.feed.requests) != 0 {
		t.Fatal("при отмене изменился выбор или повторилась проверка")
	}
}

func TestInstalledFromMonitor(t *testing.T) {
	m := adaptive()
	m.feed = &feed{ctx: t.Context(), requests: make(chan string, 1)}
	m.watch = &monitor{paused: true}
	m.options = nil
	m.layout()
	next, cmd := m.Update(installedMsg{ids: []string{"packages.arch"}})
	m = next.(menu)
	if cmd == nil || !m.watch.paused || !m.watch.busy || m.checks[m.cursor].ID != "packages.arch" {
		t.Fatal("фокус или пауза потеряны")
	}
	cmd()
	if len(m.feed.requests) != 1 || <-m.feed.requests != "check:packages.arch" {
		t.Fatal("замер мониторинга запрошен неверно")
	}
}
