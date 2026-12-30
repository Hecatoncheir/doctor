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

// Section раскрывает подробности под одной строкой уже полученного отчёта.
type Section struct {
	Row      int
	Label    string
	Details  []string
	Expanded bool
}

type menu struct {
	title                         string
	options                       []Option
	lines, original               []string
	section                       *Section
	sectionStart                  int
	cursor, width, height, offset int
	multi, accepted               bool
}

func Choose(title string, lines []string, options []Option, multi bool) ([]int, error) {
	return choose(menu{title: title, original: lines, options: options, multi: multi})
}

func ChooseReport(title string, lines []string, options []Option, section *Section) ([]int, error) {
	if section != nil && len(section.Details) == 0 {
		section = nil
	}
	return choose(menu{title: title, original: lines, options: options, section: section})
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
		return []int{m.cursor}, nil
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

func (m *menu) layout() {
	m.lines = nil
	add := func(line string) {
		wrapped := ansi.Wrap(line, max(10, m.width-4), "")
		m.lines = append(m.lines, strings.Split(wrapped, "\n")...)
	}
	for i, line := range m.original {
		if m.section == nil {
			add(line)
			continue
		}
		if i != m.section.Row {
			add("  " + line)
			continue
		}
		m.sectionStart = len(m.lines)
		marker := "▸ "
		if m.section.Expanded {
			marker = "▾ "
		}
		add(marker + line)
		if m.section.Expanded {
			for _, detail := range m.section.Details {
				add("    " + Clean(detail))
			}
		}
	}
	m.offset = min(m.offset, max(0, len(m.lines)-m.page()))
}

func (m *menu) sectionKey(key string) bool {
	if m.section == nil {
		return false
	}
	switch key {
	case "right":
		m.section.Expanded = true
	case "left":
		m.section.Expanded = false
	case "space", " ":
		m.section.Expanded = !m.section.Expanded
	default:
		return false
	}
	m.layout()
	m.offset = min(m.sectionStart, max(0, len(m.lines)-m.page()))
	return true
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
		case "down", "j":
			m.cursor = min(len(m.options)-1, m.cursor+1)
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
	width := max(10, m.width-4)
	line := func(s string) { fmt.Fprintln(&b, "  "+ansi.Truncate(s, width, "…")) }
	line("\033[1;36mDOCTOR\033[0m    " + m.title)
	line("\033[90m" + strings.Repeat("─", min(width, 85)) + "\033[0m")
	count := min(m.page(), len(m.lines))
	start := min(m.offset, len(m.lines)-count)
	for _, s := range m.lines[start : start+count] {
		line(s)
	}
	if count < len(m.lines) {
		line(fmt.Sprintf("PgUp/PgDn   %d–%d из %d", start+1, start+count, len(m.lines)))
	}
	line("")
	size := max(1, m.height-6-count)
	first := max(0, m.cursor-size+1)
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
		if i == m.cursor {
			line("\033[1;36m› " + text + "\033[0m")
		} else {
			line("  " + text)
		}
	}
	hint := "↑↓ выбор    Enter подтвердить    Esc назад"
	if m.section != nil {
		action := "раскрыть"
		if m.section.Expanded {
			action = "свернуть"
		}
		hint = "Пробел " + action + " " + m.section.Label + "    " + hint
	}
	if m.multi {
		hint = "Пробел отметить    " + hint
	}
	line("")
	line("\033[90m" + hint + "\033[0m")
	view := tea.NewView(strings.TrimSuffix(b.String(), "\n"))
	view.AltScreen = true
	return view
}
