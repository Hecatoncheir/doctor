package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

type search struct {
	editing bool
	query   string
	draft   string
}

func (m *menu) searchKey(k tea.KeyPressMsg) bool {
	if !m.report || m.optionIndex() >= 0 {
		return false
	}
	key := k.String()
	s := &m.search
	if !s.editing {
		switch {
		case key == "/":
			s.editing = true
			s.draft = ""
		case key == "n" && s.query != "":
			m.find(1)
		case (key == "N" || key == "shift+n") && s.query != "":
			m.find(-1)
		default:
			return false
		}
		return true
	}
	switch key {
	case "esc":
		s.editing = false
	case "ctrl+c":
		return false
	case "enter":
		s.query = strings.ToLower(strings.TrimSpace(s.draft))
		s.editing = false
		if s.query != "" {
			m.find(1)
		}
	case "backspace":
		_, n := utf8.DecodeLastRuneInString(s.draft)
		s.draft = s.draft[:len(s.draft)-n]
	default:
		text := k.Text
		if text == "" && unicode.IsPrint(k.Code) {
			text = string(k.Code)
		}
		if len(s.draft) < 256 {
			s.draft += Clean(text)
		}
	}
	return true
}

func (m *menu) find(step int) {
	rows := m.checks
	pos := m.cursor
	if len(rows) > 0 && rows[pos].Group != "" && m.watch == nil {
		id := strings.TrimPrefix(rows[pos].ID, "group:")
		rows = m.original
		for i, r := range rows {
			if r.ID == id {
				pos = i
				break
			}
		}
		if m.checks[m.cursor].header && step > 0 {
			pos--
		}
	}
	n := len(rows)
	for i := 1; i <= n; i++ {
		r := rows[(pos+i*step+n)%n]
		if r.ID == "" {
			continue
		}
		parts := []string{r.Group, r.ID, r.Name, r.Status, r.Text}
		parts = append(parts, r.Details...)
		for _, tool := range r.Tools {
			parts = append(parts, tool.Binary, tool.Description)
		}
		for _, metric := range r.Metrics {
			parts = append(parts, metric.Key, metric.Label)
		}
		if strings.Contains(strings.ToLower(strings.Join(parts, "\n")), m.search.query) {
			m.focusCheck(r.ID)
			m.installNote = "/" + m.search.query + " · n/N"
			return
		}
	}
	m.installNote = m.style.Text("search.none") + " · " + m.search.query
}
