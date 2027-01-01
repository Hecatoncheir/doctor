package ui

import (
	"context"
	"io"

	tea "charm.land/bubbletea/v2"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Bubble Tea временно возвращает терминал установщику. Источник отчёта продолжает работу.
type installCommand struct {
	ctx       context.Context
	install   Installer
	id        string
	tools     []p.Tool
	refreshed []string
}

// Запрос подтверждения и пакетный менеджер используют системный терминал напрямую.
func (*installCommand) SetStdin(io.Reader)  {}
func (*installCommand) SetStdout(io.Writer) {}
func (*installCommand) SetStderr(io.Writer) {}

func (c *installCommand) Run() error {
	ids, err := c.install(c.ctx, c.id, c.tools)
	c.refreshed = ids
	return err
}

type installedMsg struct {
	ids []string
	err error
}

func (m menu) beginInstall(id string, tools []p.Tool) (tea.Model, tea.Cmd) {
	if m.installer == nil || m.feed == nil {
		return m, nil
	}
	cmd := &installCommand{ctx: m.feed.ctx, install: m.installer, id: id, tools: tools}
	m.pending = cmd
	return m, tea.Exec(cmd, func(err error) tea.Msg { return installedMsg{cmd.refreshed, err} })
}

func (m menu) afterInstall(result installedMsg) (tea.Model, tea.Cmd) {
	m.pending = nil
	if m.optionIndex() >= 0 {
		m.switchGroup()
	}
	if result.err != nil {
		m.installNote = result.err.Error()
	}
	if len(result.ids) == 0 {
		return m, nil
	}
	m.focusCheck(result.ids[0])
	if m.watch != nil {
		m.watch.busy = true
		return m, m.feed.request("check:" + result.ids[0])
	}
	return m, m.feed.request(result.ids...)
}

func (m *menu) focusCheck(id string) {
	if m.watch == nil {
		for _, r := range m.original {
			if r.ID == id && r.Group != "" && !m.opened[r.Group] {
				if m.opened == nil {
					m.opened = map[string]bool{}
				}
				m.opened[r.Group] = true
				m.layout()
				break
			}
		}
	}
	for i, row := range m.checks {
		if row.ID != id {
			continue
		}
		m.cursor = i
		m.pane = checksPane
		m.offset, m.detailCursor = 0, 0
		m.layout()
		m.reveal()
		return
	}
}
