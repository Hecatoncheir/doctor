// Package ui отображает интерактивные меню. Изменения применяются только по Enter.
package ui

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

func Interactive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, s)
}

type Option struct {
	Text    string
	Checked bool
}

// ReportLine хранит строку отчёта и подробности, если их вернул модуль.
type ReportLine struct {
	ID, Status, Name, Text string
	Details                []string
}

// Позиции в отчёте после переноса строк, включая раскрытые подробности.
type section struct {
	id         string
	start, end int
}

type menu struct {
	title    string
	options  []Option
	original []ReportLine
	lines    []string
	sections []section
	expanded map[string]bool
	// Сначала идут проверки с подробностями, затем команды меню.
	cursor, width, height, offset int
	multi, accepted               bool
}

func Choose(title string, lines []string, options []Option, multi bool) ([]int, error) {
	rows := make([]ReportLine, len(lines))
	for i, text := range lines {
		rows[i].Text = text
	}
	return choose(menu{title: title, original: rows, options: options, multi: multi})
}

func ChooseReport(title string, rows []ReportLine, options []Option, expanded map[string]bool) ([]int, error) {
	if expanded == nil {
		expanded = make(map[string]bool)
	}
	return choose(menu{title: title, original: rows, options: options, expanded: expanded})
}

func choose(m menu) ([]int, error) {
	if !Interactive() {
		return nil, fmt.Errorf("нужен терминал. Для скриптов используйте doctor check --json")
	}
	m.width, m.height = 80, 24
	m.layout()
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return nil, err
	}
	m = final.(menu)
	if !m.accepted {
		return nil, nil
	}
	if !m.multi {
		return []int{m.optionIndex()}, nil
	}
	picked := []int{}
	for i, o := range m.options {
		if o.Checked {
			picked = append(picked, i)
		}
	}
	return picked, nil
}

func (m menu) Init() tea.Cmd { return nil }

func (m menu) optionIndex() int { return m.cursor - len(m.sections) }

func (m menu) contentWidth() int { return max(10, m.width-4) }

// В каждой колонке переносим текст отдельно, в экранных ячейках терминала.
func (m *menu) addBlock(prefix, text string) {
	indent := ansi.StringWidth(prefix)
	wrapped := ansi.Wrap(text, m.contentWidth()-indent, "")
	continuation := strings.Repeat(" ", indent)
	for _, line := range strings.Split(wrapped, "\n") {
		m.lines = append(m.lines, prefix+line)
		prefix = continuation
	}
}

func (m *menu) addRow(marker string, row ReportLine) {
	if row.Status == "" {
		m.addBlock(marker, row.Text)
		return
	}
	const nameWidth = 22
	const minResultWidth = 16
	colors := map[string]int{"PASS": 32, "INFO": 36, "WARN": 33, "CRITICAL": 31, "FAIL": 31, "ERROR": 31}
	status := fmt.Sprintf("\033[%dm%s\033[0m", colors[row.Status], row.Status)
	prefix := marker + status + strings.Repeat(" ", max(1, 10-ansi.StringWidth(status)))
	width := m.contentWidth()
	nameStart := ansi.StringWidth(prefix)
	resultStart := nameStart + nameWidth + 1
	if width-resultStart < minResultWidth {
		// В узком окне для результата выделяем всю ширину под заголовком.
		if width-nameStart < 8 {
			m.addBlock(marker, status)
			prefix = "  "
		}
		m.addBlock(prefix, row.Name)
		m.addBlock("    ", row.Text)
		return
	}
	names := strings.Split(ansi.Wrap(row.Name, nameWidth, ""), "\n")
	results := strings.Split(ansi.Wrap(row.Text, width-resultStart, ""), "\n")
	for i := range max(len(names), len(results)) {
		line := prefix
		if i < len(names) {
			line += names[i]
		}
		if i < len(results) {
			line += strings.Repeat(" ", max(1, resultStart-ansi.StringWidth(line))) + results[i]
		}
		m.lines = append(m.lines, line)
		prefix = strings.Repeat(" ", nameStart)
	}
}

func (m *menu) layout() {
	m.lines = nil
	m.sections = nil
	for _, row := range m.original {
		if row.ID == "" {
			m.addBlock("", row.Text)
			continue
		}
		if len(row.Details) == 0 {
			m.addRow("  ", row)
			continue
		}
		start := len(m.lines)
		if m.expanded[row.ID] {
			m.addRow("▾ ", row)
			for _, detail := range row.Details {
				m.addBlock("    ", Clean(detail))
			}
		} else {
			m.addRow("▸ ", row)
		}
		m.sections = append(m.sections, section{id: row.ID, start: start, end: len(m.lines)})
	}
	m.offset = min(m.offset, max(0, len(m.lines)-m.page()))
	m.reveal()
}

// Показываем заголовок и столько подробностей, сколько помещается на странице.
func (m *menu) reveal() {
	if m.cursor >= len(m.sections) {
		return
	}
	s := m.sections[m.cursor]
	m.offset = min(s.start, max(m.offset, s.end-m.page()))
}

func (m *menu) sectionKey(key string) bool {
	if m.cursor >= len(m.sections) {
		return false
	}
	id := m.sections[m.cursor].id
	switch key {
	case "right", "l":
		m.expanded[id] = true
	case "left", "h":
		delete(m.expanded, id)
	case "enter", "space", " ":
		m.expanded[id] = !m.expanded[id]
	default:
		return false
	}
	m.layout()
	return true
}

func (m *menu) switchGroup() {
	if len(m.sections) == 0 || len(m.options) == 0 {
		return
	}
	if m.optionIndex() < 0 {
		m.cursor = len(m.sections)
		return
	}
	m.cursor = 0
	m.reveal()
}

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch key := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = key.Width, key.Height
		m.layout()
	case tea.KeyPressMsg:
		name := key.String()
		if m.sectionKey(name) {
			return m, nil
		}
		switch name {
		case "ctrl+c", "esc", "q":
			return m, tea.Quit
		case "enter":
			m.accepted = true
			return m, tea.Quit
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
			m.reveal()
		case "down", "j":
			m.cursor = min(max(0, len(m.sections)+len(m.options)-1), m.cursor+1)
			m.reveal()
		case "tab":
			m.switchGroup()
		case "pgup":
			m.offset = max(0, m.offset-min(5, m.page()))
		case "pgdown":
			m.offset = min(max(0, len(m.lines)-m.page()), m.offset+min(5, m.page()))
		case "space", " ":
			if m.multi && len(m.options) > 0 {
				m.options[m.cursor].Checked = !m.options[m.cursor].Checked
			}
		}
	}
	return m, nil
}

func (m menu) page() int { return max(1, m.height-7-len(m.options)) }

func (m menu) View() tea.View {
	var b strings.Builder
	width := m.contentWidth()
	line := func(s string) { fmt.Fprintln(&b, "  "+ansi.Truncate(s, width, "…")) }
	line("\033[1;36mDOCTOR\033[0m    " + m.title)
	line("\033[90m" + strings.Repeat("─", min(width, 85)) + "\033[0m")
	count := min(m.page(), len(m.lines))
	start := min(m.offset, len(m.lines)-count)
	for i, s := range m.lines[start : start+count] {
		if m.cursor < len(m.sections) && start+i == m.sections[m.cursor].start {
			fmt.Fprintln(&b, "\033[1;36m›\033[0m "+ansi.Truncate(s, width, "…"))
		} else {
			line(s)
		}
	}
	if count < len(m.lines) {
		position := fmt.Sprintf("PgUp/PgDn   %d–%d из %d", start+1, start+count, len(m.lines))
		if m.optionIndex() < 0 {
			selected := m.sections[m.cursor]
			if selected.start < start || selected.start >= start+count {
				position += "   › " + selected.id
			}
		}
		line(position)
	}
	line("")
	size := max(1, m.height-6-count)
	first := max(0, m.optionIndex()-size+1)
	for i := first; i < min(len(m.options), first+size); i++ {
		o := m.options[i]
		text := Clean(o.Text)
		if m.multi {
			if o.Checked {
				text = "[✓] " + text
			} else {
				text = "[ ] " + text
			}
		}
		if i == m.optionIndex() {
			line("\033[1;36m› " + text + "\033[0m")
		} else {
			line("  " + text)
		}
	}
	line("")
	line("\033[90m" + m.hint(width) + "\033[0m")
	view := tea.NewView(strings.TrimSuffix(b.String(), "\n"))
	view.AltScreen = true
	return view
}

func (m menu) hint(width int) string {
	switch {
	case m.multi:
		return "Пробел отметить    ↑↓ выбор    Enter подтвердить    Esc назад"
	case len(m.sections) == 0:
		return "↑↓ выбор    Enter подтвердить    Esc назад"
	case m.optionIndex() >= 0:
		return "↑/k ↓/j выбор   Enter действие   Tab проверки   Esc назад"
	case width < 70:
		return "↑↓/kj  Enter детали  →/l  ←/h  Tab меню  Esc назад"
	default:
		return "↑/k ↓/j  Enter/Пробел детали  →/l открыть  ←/h скрыть  Tab меню  Esc"
	}
}
