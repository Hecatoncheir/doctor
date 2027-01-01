// Package ui отображает интерактивные меню. Изменения применяются только по Enter.
package ui

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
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
	Recommendations bool
	Text            string
	Checked         bool
}

// ReportLine хранит строку отчёта и подробности, если их вернул модуль.
type ReportLine struct {
	ID, Status, Name, Text, Group string
	header                        bool
	Details                       []string
	Tools                         []p.Tool
	UsedPercent                   *float64
	Metrics                       []p.Metric
	Interval                      int
}

func (r ReportLine) expandable() bool {
	return len(r.Details) > 0 || len(r.Metrics) > 0 || len(r.Tools) > 0
}

// Позиции в отчёте после переноса строк, включая раскрытые подробности.
type section struct {
	id         string
	start, end int
}

type menu struct {
	search       search
	feed         *feed
	pane         paneMode
	detailCursor int
	picker       *toolPicker
	installer    Installer
	pending      *installCommand
	installNote  string
	loading      bool
	spinning     bool
	tracking     bool
	step         int
	style        presentation.Style
	report       bool
	previous     int
	cache        string
	watch        *monitor
	checks       []ReportLine
	notices      []string
	title        string
	options      []Option
	original     []ReportLine
	lines        []string
	sections     []section
	expanded     map[string]bool
	opened       map[string]bool
	// Сначала идут проверки, затем команды меню.
	cursor, width, height, offset int
	multi, accepted               bool
}

func Choose(style presentation.Style, title string, lines []string, options []Option, multi bool) ([]int, error) {
	rows := make([]ReportLine, len(lines))
	for i, text := range lines {
		rows[i].Text = text
	}
	m, err := runMenu(menu{style: style, title: title, original: rows, options: options, multi: multi})
	if err != nil {
		return nil, err
	}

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

func runMenu(m menu) (menu, error) {
	if !Interactive() {
		return m, fmt.Errorf("нужен терминал. Для скриптов используйте doctor check --json")
	}
	m.width, m.height = 80, 24
	m.layout()
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return m, err
	}
	return final.(menu), nil
}

func (m menu) Init() tea.Cmd {
	if m.feed != nil {
		cmds := []tea.Cmd{m.feed.next}
		if m.watch != nil {
			cmds = append(cmds, tick())
		}
		if m.feed.cache != nil {
			cmds = append(cmds, func() tea.Msg {
				select {
				case v := <-m.feed.cache:
					return v
				case <-m.feed.ctx.Done():
					return nil
				}
			})
		}
		return tea.Batch(cmds...)
	}
	if m.watch != nil {
		return tick()
	}
	return nil
}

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
	status := m.status(row.Status)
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
	if !m.inDetails() {
		m.picker = nil
	}
	m.lines = nil
	m.sections = nil
	rows := m.grouped()
	if m.report {
		m.checks = nil
		m.notices = nil
		for _, row := range rows {
			if row.ID != "" {
				m.checks = append(m.checks, row)
			} else {
				m.notices = append(m.notices, Clean(row.Text))
			}
		}
		if m.panels() {
			if m.watch != nil {
				sortBlocks(m.checks)
			}
			m.layoutPanels()
			return
		}
	}
	for _, row := range rows {
		if row.ID == "" {
			m.addBlock("", Clean(row.Text))
			continue
		}
		if row.header {
			start := len(m.lines)
			m.addBlock("", m.paint("accent", row.Name)+"  "+m.status(row.Status))
			m.sections = append(m.sections, section{id: row.ID, start: start, end: len(m.lines)})
			continue
		}
		if !row.expandable() {
			start := len(m.lines)
			m.addRow("  ", row)
			if m.report {
				m.sections = append(m.sections, section{id: row.ID, start: start, end: len(m.lines)})
			}
			continue
		}
		start := len(m.lines)
		if m.expanded[row.ID] {
			m.addRow("▾ ", row)
			for _, line := range m.metricLines(row, m.contentWidth()-4, false) {
				m.lines = append(m.lines, "    "+line)
			}
			for _, detail := range row.Details {
				m.addBlock("    ", Clean(detail))
			}
			if len(row.Tools) > 0 {
				m.addBlock("    ", m.style.Text("suggested"))
				for _, tool := range row.Tools {
					m.addBlock("    + ", Clean(tool.Binary+" · "+tool.Description))
				}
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
	if m.panels() && !m.grid() {
		return
	}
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
	if m.panels() || m.report && (key == "right" || key == "l") {
		return m.panelKey(key)
	}
	if m.report && !m.checks[m.cursor].expandable() {
		return false
	}
	id := m.sections[m.cursor].id
	switch key {
	case "right", "l":
		m.expanded[id] = true
	case "left", "h":
		delete(m.expanded, id)
	case "space", " ":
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
		m.previous = m.cursor
		m.cursor = len(m.sections)
		return
	}
	m.cursor = min(m.previous, len(m.sections)-1)
	m.layout()
}

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch key := msg.(type) {
	case installedMsg:
		return m.afterInstall(key)
	case Frame:
		return m.applyFrame(key)
	case cacheMsg:
		m.cache = string(key)
	case spinMsg:
		return m.animate()
	case tickMsg:
		return m.updateMonitor(msg)
	case tea.MouseWheelMsg:
		m.wheel(key)
	case tea.WindowSizeMsg:
		was := m.panels()
		m.width, m.height = key.Width, key.Height
		if was != m.panels() {
			if was && m.inDetails() && m.optionIndex() < 0 && m.checks[m.cursor].expandable() {
				m.expanded[m.checks[m.cursor].ID] = true
			}
			m.pane = checksPane
			m.detailCursor = 0
			m.offset = 0
		}
		m.layout()
	case tea.KeyPressMsg:
		if m.pending != nil {
			return m, nil
		}
		m.installNote = ""
		name := key.String()
		if m.loading && name != "q" && name != "ctrl+c" && name != "esc" {
			return m, nil
		}
		if m.searchKey(key) {
			return m, nil
		}
		if index, ok := m.toolAtCursor(); ok && (name == "enter" || name == "space" || name == " ") {
			return m.pickTool(index, name)
		}
		if name == "enter" && m.optionIndex() < 0 {
			return m.runSelected()
		}
		if m.watch != nil && (name == "p" || name == "r") {
			return m.updateMonitor(msg)
		}
		if m.categoryKey(name) || m.sectionKey(name) {
			return m, nil
		}
		switch name {
		case "esc":
			if m.report && m.optionIndex() >= 0 && len(m.sections) > 0 {
				m.switchGroup()
				return m, nil
			}
			return m, tea.Quit
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			if len(m.options) == 0 {
				return m, nil
			}
			if m.options[m.optionIndex()].Recommendations {
				return m.beginInstall("", nil)
			}
			m.accepted = true
			return m, tea.Quit
		case "up", "k":
			m.move(-1)
		case "down", "j":
			m.move(1)
		case "tab", "m":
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

func (m *menu) move(delta int) {
	last := len(m.sections) + len(m.options) - 1
	first := 0
	if m.report && len(m.sections) > 0 {
		if m.optionIndex() < 0 {
			last = len(m.sections) - 1
		} else {
			first = len(m.sections)
		}
	}
	m.cursor = max(first, min(last, m.cursor+delta))
	if m.panels() && m.optionIndex() < 0 {
		m.detailCursor = 0
		m.offset = 0
		m.layout()
	}
	m.reveal()
}

func (m menu) page() int {
	if m.report && (len(m.sections) > 0 || m.watch != nil) {
		if m.panels() && !m.grid() {
			return max(1, m.height-8)
		}
		return max(1, m.height-6)
	}
	return max(1, m.height-6-min(len(m.options), max(1, m.height/2)))
}

func (m menu) View() tea.View {
	if m.loading {
		return m.screen([]string{m.header(), m.rule(), "", m.paint("muted", m.style.Text("run.loading"))}, -1)
	}
	if m.report && (m.optionIndex() < 0 || len(m.options) == 0) {
		return m.reportView()
	}
	if m.report && len(m.sections) > 0 {
		m.title = m.style.Text("actions")
		m.lines = nil
	}
	lines := []string{m.header(), m.rule()}
	count := min(len(m.lines), m.page())
	start := min(m.offset, len(m.lines)-count)
	for i, line := range m.lines[start : start+count] {
		if m.optionIndex() < 0 && start+i == m.sections[m.cursor].start {
			line = m.paint("accent", "› ") + line
		}
		lines = append(lines, line)
	}
	if count < len(m.lines) {
		lines = append(lines, m.position(start, count))
	}
	lines = append(lines, "")
	size := max(1, m.height-len(lines)-3)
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
			text = m.highlight("› "+text, m.contentWidth())
		} else {
			text = "  " + text
		}
		lines = append(lines, text)
	}
	return m.screen(lines, -1)
}

func (m menu) position(start, count int) string {
	text := fmt.Sprintf("PgUp/PgDn   %d–%d %s %d", start+1, start+count, m.style.Text("of"), len(m.lines))
	if m.optionIndex() < 0 && !m.panels() {
		selected := m.sections[m.cursor]
		if selected.start < start || selected.start >= start+count {
			text += "   › " + selected.id
		}
	}
	return text
}

func (m menu) hint(width int) string {
	if m.loading {
		return m.style.Text("run.cancel")
	}
	if _, ok := m.toolAtCursor(); ok {
		if width < 42 {
			return m.style.Text("hint.pick")
		}
		if width < 75 {
			return m.style.Text("hint.install.short")
		}
		return m.style.Text("hint.install")
	}
	if m.inDetails() && m.optionIndex() < 0 && width < 76 {
		return m.style.Text("hint.details.short")
	}
	key := "hint.report"
	switch {
	case m.watch != nil && width < 42:
		key = "hint.monitor.tiny"
	case m.watch != nil && width < 65:
		key = "hint.monitor.short"
	case m.multi && width < 64:
		key = "hint.pick"
	case !m.report && width < 46:
		key = "hint.options"
	case width < 42 && m.optionIndex() >= 0:
		key = "hint.options"
	case width < 42:
		key = "hint.tiny"
	case m.multi:
		key = "hint.multi"
	case len(m.sections) == 0 && m.watch == nil:
		key = "hint.select"
	case m.watch != nil && m.inDetails():
		key = "hint.monitor.focus"
	case m.watch != nil:
		key = "hint.monitor"
	case m.optionIndex() >= 0:
		key = "hint.menu"
	case m.inDetails():
		key = "hint.focus"
	case m.report && m.cursor < len(m.checks) && m.checks[m.cursor].header:
		key = "hint.group"
	case m.panels():
		key = "hint.split"
	case width < 52:
		key = "hint.narrow"
	case width < 76:
		key = "hint.short"
	}
	return m.style.Text(key)
}
