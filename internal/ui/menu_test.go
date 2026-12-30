package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func press(m menu, code rune) menu {
	next, _ := m.Update(tea.KeyPressMsg{Code: code})
	return next.(menu)
}

func TestSectionKeys(t *testing.T) {
	section := &Section{Row: 1, Label: "датчики", Details: []string{"CPU 67 °C", "SSD 46 °C"}}
	m := menu{section: section, original: []string{"Сводка", "Максимум 67 °C", "Память"}, options: []Option{{Text: "Повторить"}, {Text: "Выйти"}}, width: 100, height: 24}
	m.layout()
	view := m.View().Content
	if !strings.Contains(view, "▸ Максимум") || strings.Contains(view, "SSD") || !strings.Contains(view, "Пробел раскрыть датчики") {
		t.Fatal(view)
	}
	m = press(m, tea.KeyDown)
	m = press(m, tea.KeySpace)
	view = m.View().Content
	if !strings.Contains(view, "▾ Максимум") || !strings.Contains(view, "SSD 46 °C") || !strings.Contains(view, "Пробел свернуть датчики") {
		t.Fatal(view)
	}
	m = press(m, tea.KeyRight)
	if !section.Expanded || m.accepted || m.cursor != 1 {
		t.Fatal("переключение изменило выбранную команду")
	}
	m = press(m, tea.KeySpace)
	if section.Expanded {
		t.Fatal("повторный пробел не свернул список")
	}
	m = press(m, tea.KeyRight)
	if !section.Expanded {
		t.Fatal("стрелка вправо не раскрыла список")
	}
	m = press(m, tea.KeyLeft)
	if section.Expanded || strings.Contains(m.View().Content, "SSD") {
		t.Fatal("стрелка влево не скрыла список")
	}
}

func TestSectionAfterScrollAndResize(t *testing.T) {
	section := &Section{Label: "датчики", Details: strings.Split(strings.Repeat("Длинное имя датчика температуры\n", 20)+"Последний", "\n")}
	m := menu{section: section, original: []string{"Максимум", "Память"}, width: 80, height: 15}
	m = press(m, tea.KeyRight)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 24, Height: 13})
	m = next.(menu)
	for range 20 {
		m = press(m, tea.KeyPgDown)
	}
	if !strings.Contains(m.View().Content, "Последний") {
		t.Fatal(m.View().Content)
	}
	m = press(m, tea.KeyLeft)
	if m.offset != 0 || len(m.lines) != 2 || !strings.Contains(m.View().Content, "Память") {
		t.Fatal(m.View().Content)
	}
}

func TestSpaceStillSelectsOptions(t *testing.T) {
	m := menu{multi: true, options: []Option{{Text: "Проверка"}}, width: 80, height: 24}
	m = press(m, tea.KeySpace)
	if !m.options[0].Checked || strings.Contains(m.View().Content, "раскрыть") {
		t.Fatal(m.View().Content)
	}
}
