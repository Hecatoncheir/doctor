package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func resize(m menu, width, height int) menu {
	next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return next.(menu)
}

func adaptive() menu {
	used := 62.0
	m := menu{report: true, expanded: map[string]bool{}, width: 120, height: 24,
		options: []Option{{Text: "Повторить"}, {Text: "Выйти"}},
		original: []ReportLine{
			{ID: "hardware.sensors", Name: "Датчики температуры", Status: "INFO", Text: "Максимум 78.8 °C · Samsung SSD 980 PRO 1TB (nvme-pci-0100) · Sensor 2 · всего 19", Details: strings.Split(strings.Repeat("48 °C · чип · датчик\n", 18)+"Последний", "\n")},
			{ID: "packages.arch", Name: "База пакетов Arch", Status: "PASS", Text: "pacman -Dk прошёл успешно"},
			{ID: "storage.nvme", Name: "Устройства NVMe", Status: "UNKNOWN", Text: "Нет доступа к SMART", Details: []string{"nvme0", "nvme1"}},
			{ID: "storage.space", Name: "Системный раздел", Status: "PASS", Text: "Свободно 13,0 ГиБ", UsedPercent: &used},
			{ID: "system.memory", Name: "Оперативная память", Status: "PASS", Text: "Доступно 12,0 ГиБ", UsedPercent: &used},
			{ID: "system.services", Name: "Системные службы", Status: "PASS", Text: "Сбоев нет"},
			{ID: "test.extra", Name: "Сторонняя проверка", Status: "INFO", Text: "Из WASM"},
		}}
	m.layout()
	return m
}

func TestAdaptiveReport(t *testing.T) {
	m := adaptive()
	view := func() string { return ansi.Strip(m.View().Content) }
	t.Log("\n" + view())
	if !strings.Contains(view(), "Подробности") || !strings.Contains(view(), "48 °C") {
		t.Fatal(view())
	}
	for range 4 {
		m = press(m, tea.KeyPgDown)
	}
	if !strings.Contains(view(), "Последний") || !strings.Contains(view(), "Датчики температуры") {
		t.Fatal(view())
	}
	m = press(press(m, 'j'), 'j')
	if !strings.Contains(view(), "nvme1") {
		t.Fatal(view())
	}
	m = press(press(press(m, 'm'), 'j'), tea.KeyEsc)
	if !strings.Contains(view(), "nvme1") || m.cursor != 2 {
		t.Fatal(view())
	}
	m = resize(m, splitWidth-1, 24)
	if strings.Contains(view(), "Подробности") || strings.Contains(view(), "nvme1") {
		t.Fatal(view())
	}
	m = press(m, 'l')
	if !strings.Contains(view(), "nvme1") {
		t.Fatal(view())
	}
	m = resize(m, splitWidth, 24)
	m = press(m, tea.KeySpace)
	if !m.full() || strings.Contains(view(), "Системные службы") {
		t.Fatal(view())
	}
	m = resize(m, 80, 24)
	if !strings.Contains(view(), "nvme1") || m.full() {
		t.Fatal(view())
	}
	m = press(m, 'h')
	if strings.Contains(view(), "nvme1") {
		t.Fatal(view())
	}
}

func TestMonitor(t *testing.T) {
	m := adaptive()
	m.options = nil
	m.watch = &monitor{}
	m.feed = &feed{ctx: t.Context(), requests: make(chan string, 1)}
	m.layout()
	view := ansi.Strip(m.View().Content)
	t.Log("\n" + view)
	for _, text := range []string{"Сторонняя проверка", "Ресурсы", "62.0 %", "Система", "UNKNOWN"} {
		if !strings.Contains(view, text) {
			t.Fatal(view)
		}
	}
	m = press(m, 'p')
	if !m.watch.paused {
		t.Fatal("нет паузы")
	}
	next, _ := m.Update(tickMsg{})
	m = next.(menu)
	if m.watch.busy {
		t.Fatal("замер начался на паузе")
	}
	m = press(m, 'l')
	next, read := m.Update(tea.KeyPressMsg{Code: 'r'})
	m = next.(menu)
	if !m.watch.busy || read == nil {
		t.Fatal("нет замера")
	}
	if _, again := m.Update(tea.KeyPressMsg{Code: 'r'}); again != nil {
		t.Fatal("запущен параллельный замер")
	}
	read()
	if len(m.feed.requests) != 1 || <-m.feed.requests != "manual" {
		t.Fatal("нет запроса обновления")
	}
	rows := m.original
	rows[0].Text = "Новый замер"
	next, _ = m.Update(Frame{Rows: rows, Done: true})
	m = next.(menu)
	if !m.full() || m.watch.busy || !strings.Contains(m.View().Content, "Новый замер") {
		t.Fatal(m.View().Content)
	}
}

func TestTerminalBounds(t *testing.T) {
	for _, monitoring := range []bool{false, true} {
		m := adaptive()
		if monitoring {
			m.watch = &monitor{}
			m.options = nil
		}
		for _, w := range []int{14, 24, 44, 55, 80, 99, 100, 121, 160} {
			for _, h := range []int{6, 12, 24} {
				m = resize(m, w, h)
				for _, k := range []rune{'j', 'j', 'l', tea.KeyPgDown, 'h', tea.KeyTab, 'j', tea.KeyTab} {
					m = press(m, k)
					lines := strings.Split(m.View().Content, "\n")
					if len(lines) > h {
						t.Fatal(len(lines))
					}
					for _, line := range lines {
						if ansi.StringWidth(line) > w {
							t.Fatalf("%dx%d %s", w, h, ansi.Strip(line))
						}
					}
				}
			}
		}
	}
}

func TestCursorDoesNotShiftResult(t *testing.T) {
	m := resize(adaptive(), 84, 24)
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	first, _, ok := strings.Cut(lines[3], "Максимум")
	if !ok || len(lines[4]) == 0 || strings.TrimSpace(lines[4]) == "" {
		t.Fatal(lines)
	}
	indent := len(lines[4]) - len(strings.TrimLeft(lines[4], " "))
	if ansi.StringWidth(first) != indent {
		t.Fatal(lines)
	}
}
