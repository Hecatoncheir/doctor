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

type menu struct {
	title                         string
	options                       []Option
	lines, original               []string
	cursor, width, height, offset int
	multi, accepted               bool
}

func Choose(title string, lines []string, options []Option, multi bool) ([]int, error) {
	if !Interactive() {
		return nil, fmt.Errorf("нужен терминал. Для скриптов используйте doctor check --json")
	}
	m := menu{title: title, options: options, lines: lines, original: lines, multi: multi, width: 80, height: 24}
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return nil, err
	}
	m = final.(menu)
	if !m.accepted {
		return nil, nil
	}
	if !multi {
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

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch key := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = key.Width
		m.lines = nil
		for _, line := range m.original {
			wrapped := ansi.Wrap(line, max(10, m.width-4), "")
			m.lines = append(m.lines, strings.Split(wrapped, "\n")...)
		}
		m.height = key.Height
		m.offset = min(m.offset, max(0, len(m.lines)-m.page()))
	case tea.KeyPressMsg:
		switch key.String() {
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
	if m.multi {
		hint = "Пробел отметить    " + hint
	}
	line("")
	line("\033[90m" + hint + "\033[0m")
	view := tea.NewView(strings.TrimSuffix(b.String(), "\n"))
	view.AltScreen = true
	return view
}
