package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func press(m menu, code rune) menu {
	next, _ := m.Update(tea.KeyPressMsg{Code: code})
	return next.(menu)
}

func sampleReport() menu {
	m := menu{
		original: []ReportLine{
			{Text: "Сводка"},
			{ID: "hardware.sensors", Text: "Температура", Details: []string{"CPU 67 °C", "SSD 46 °C"}},
			{ID: "system.memory", Text: "Память"},
			{ID: "example.extra", Text: "Внешняя проверка", Details: []string{"Строка модуля"}},
		},
		expanded: make(map[string]bool),
		options:  []Option{{Text: "Повторить"}, {Text: "Выйти"}},
		width:    100, height: 24,
	}
	m.layout()
	return m
}

func TestIndependentSections(t *testing.T) {
	m := sampleReport()
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "› ▸ Температура") || strings.Contains(view, "SSD") || strings.Contains(view, "Строка модуля") {
		t.Fatal(view)
	}
	m = press(m, tea.KeySpace)
	if !m.expanded["hardware.sensors"] || m.accepted {
		t.Fatal("Пробел должен раскрыть проверку")
	}
	m = press(m, tea.KeyDown)
	m = press(m, 'l')
	m = press(m, 'l')
	view = ansi.Strip(m.View().Content)
	if !strings.Contains(view, "› ▾ Внешняя проверка") || !strings.Contains(view, "SSD 46 °C") || !strings.Contains(view, "Строка модуля") {
		t.Fatal(view)
	}
	m = press(m, 'k')
	m = press(m, 'h')
	m = press(m, 'h')
	if m.expanded["hardware.sensors"] || !m.expanded["example.extra"] {
		t.Fatal(m.expanded)
	}
	m = press(m, tea.KeyRight)
	m = press(m, 'j')
	m = press(m, tea.KeyLeft)
	if !m.expanded["hardware.sensors"] || m.expanded["example.extra"] {
		t.Fatal(m.expanded)
	}
	m = press(m, tea.KeySpace)
	m = press(m, tea.KeySpace)
	if m.expanded["example.extra"] || m.accepted {
		t.Fatal(m.expanded)
	}
}

func TestReportMenuNavigation(t *testing.T) {
	m := sampleReport()
	m = press(m, tea.KeyTab)
	if m.optionIndex() != 0 || !strings.Contains(ansi.Strip(m.View().Content), "› Повторить") {
		t.Fatal(m.View().Content)
	}
	m = press(m, 'l')
	m = press(m, tea.KeySpace)
	if len(m.expanded) != 0 {
		t.Fatal("команды меню изменили подробности")
	}
	m = press(m, tea.KeyUp)
	if m.cursor != 1 {
		t.Fatal(m.cursor)
	}
	m = press(m, 'j')
	m = press(m, 'j')
	if m.optionIndex() != 1 {
		t.Fatal(m.cursor)
	}
	m = press(m, tea.KeyTab)
	if m.cursor != 0 {
		t.Fatal(m.cursor)
	}
	m = press(m, tea.KeyTab)
	m = press(m, tea.KeyDown)
	m = press(m, tea.KeyEnter)
	if !m.accepted || m.optionIndex() != 1 {
		t.Fatal("неверный индекс команды")
	}
}

func TestRefreshByID(t *testing.T) {
	m := sampleReport()
	m = press(m, tea.KeySpace)
	m.original = []ReportLine{
		{ID: "example.extra", Text: "Другая проверка", Details: []string{"Закрыто"}},
		{ID: "hardware.sensors", Text: "Обновлено", Details: []string{"Новое показание"}},
	}
	m.layout()
	view := m.View().Content
	if !strings.Contains(view, "Новое показание") || strings.Contains(view, "Закрыто") || strings.Contains(view, "67 °C") {
		t.Fatal(view)
	}
}

func TestSectionsAfterScrollAndResize(t *testing.T) {
	m := sampleReport()
	m.original[1].Details = strings.Split(strings.Repeat("Длинное имя датчика температуры\n", 20)+"Последний", "\n")
	m = press(m, tea.KeyRight)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 24, Height: 15})
	m = next.(menu)
	for range 20 {
		m = press(m, tea.KeyPgDown)
	}
	if !strings.Contains(m.View().Content, "Последний") {
		t.Fatal(m.View().Content)
	}
	m = press(m, tea.KeyDown)
	if !strings.Contains(ansi.Strip(m.View().Content), "› ▸ Внешняя") {
		t.Fatal(m.View().Content)
	}
	m = press(m, tea.KeyUp)
	if !strings.Contains(ansi.Strip(m.View().Content), "› ▾ Температура") {
		t.Fatal(m.View().Content)
	}
	m = press(m, tea.KeyLeft)
	if m.offset != 0 || len(m.lines) != 4 || !strings.Contains(m.View().Content, "Память") {
		t.Fatal(m.View().Content)
	}
}

func TestNoDetailsAndMultiSelect(t *testing.T) {
	m := menu{original: []ReportLine{{ID: "empty", Text: "Без подробностей"}}, multi: true, options: []Option{{Text: "Проверка"}}, width: 80, height: 24}
	m.layout()
	m = press(m, tea.KeySpace)
	if !m.options[0].Checked || m.optionIndex() != 0 || strings.Contains(m.View().Content, "▸") {
		t.Fatal(m.View().Content)
	}
}

func TestFocusWhileScrolling(t *testing.T) {
	m := sampleReport()
	m.height = 13
	m.original[1].Details = strings.Split(strings.Repeat("данные\n", 20), "\n")
	m = press(m, tea.KeyRight)
	m = press(m, tea.KeyPgDown)
	if !strings.Contains(m.View().Content, "› hardware.sensors") {
		t.Fatal(m.View().Content)
	}
	m = press(m, 'h')
	if m.expanded["hardware.sensors"] || !strings.Contains(ansi.Strip(m.View().Content), "› ▸ Температура") {
		t.Fatal(m.View().Content)
	}
}

func TestReportColumnWrap(t *testing.T) {
	row := ReportLine{
		ID: "hardware.sensors", Status: "INFO", Name: "Датчики температуры",
		Text:    "Максимум 78.8 °C · Samsung SSD 980 PRO 1TB (nvme-pci-0100) · Sensor 2 · всего 19",
		Details: []string{"Показание датчика"},
	}
	m := menu{original: []ReportLine{row}, expanded: make(map[string]bool), width: 110, height: 24}
	m.layout()
	t.Log("\n" + ansi.Strip(m.View().Content))
	for _, key := range []rune{tea.KeyRight, tea.KeyLeft} {
		m = press(m, key)
		first := ansi.Strip(m.lines[0])
		prefix, _, ok := strings.Cut(first, "Максимум")
		if !ok || len(m.lines) < 2 || m.lines[1] != strings.Repeat(" ", ansi.StringWidth(prefix))+"всего 19" {
			t.Fatalf("перенос результата: %q", m.lines)
		}
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 24})
	m = next.(menu)
	if len(m.lines) != 1 || !strings.Contains(m.lines[0], row.Text) {
		t.Fatal(m.lines)
	}
}

func TestReportColumnWidths(t *testing.T) {
	m := menu{original: []ReportLine{
		{ID: "example.long", Status: "UNKNOWN", Name: "温度 с очень длинным названием проверки", Text: strings.Repeat("Показание ", 8) + "последнее", Details: []string{strings.Repeat("датчик ", 10) + "конец"}},
		{ID: "system.memory", Status: "PASS", Name: "Память", Text: "Доступно"},
	}, expanded: map[string]bool{"example.long": true}, height: 40}
	for _, width := range []int{14, 24, 40, 54, 55, 80, 120} {
		m.width = width
		m.layout()
		for _, line := range m.lines {
			if ansi.StringWidth(line) > width-4 {
				t.Fatalf("ширина %d, строка %q", width, line)
			}
		}
		if width < 55 {
			continue
		}
		first, _, ok := strings.Cut(ansi.Strip(m.lines[0]), "Показание")
		last, _, found := strings.Cut(ansi.Strip(m.lines[len(m.lines)-1]), "Доступно")
		if !ok || !found || ansi.StringWidth(first) != ansi.StringWidth(last) {
			t.Fatal(m.lines)
		}
		for _, line := range m.lines {
			if strings.HasSuffix(line, "конец") && !strings.HasPrefix(line, "    ") {
				t.Fatal(line)
			}
		}
	}
}

func TestSearchNavigation(t *testing.T) {
	m := sampleReport()
	m.report = true
	m.layout()
	for _, k := range "/Память" {
		m = press(m, k)
	}
	if !m.search.editing || !strings.Contains(m.View().Content, "Память") {
		t.Fatal(m.search)
	}
	m = press(m, tea.KeyEnter)
	if m.cursor != 1 || m.accepted {
		t.Fatal(m.cursor)
	}
	for _, k := range "/ОдулЯ" {
		m = press(m, k)
	}
	m = press(m, tea.KeyEnter)
	if m.cursor != 2 {
		t.Fatal(m.cursor)
	}
	for _, k := range "/e" {
		m = press(m, k)
	}
	m = press(m, tea.KeyEnter)
	if m.cursor != 0 {
		t.Fatal(m.cursor)
	}
	m = press(m, 'n')
	if m.cursor != 1 {
		t.Fatal(m.cursor)
	}
	m = press(m, 'N')
	if m.cursor != 0 {
		t.Fatal(m.cursor)
	}
	for _, k := range "/q" {
		m = press(m, k)
	}
	m = press(m, tea.KeyEsc)
	if m.search.editing || m.search.query != "e" {
		t.Fatal(m.search)
	}
}
