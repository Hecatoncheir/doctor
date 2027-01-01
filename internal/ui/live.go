package ui

import (
	"context"
	"slices"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Frame содержит полный снимок экрана. Готовые строки не зависят от порядка завершения.
type Frame struct {
	Installer Installer
	Rows      []ReportLine
	Done      bool
}

type Installer func(context.Context, string, []p.Tool) ([]string, error)

type Selection struct{ Action int }

type Source func(context.Context, <-chan string, func(Frame))
type cacheMsg string
type feed struct {
	ctx      context.Context
	requests chan string
	frames   chan Frame
	cache    chan cacheMsg
}

func (f *feed) next() tea.Msg {
	select {
	case <-f.ctx.Done():
		return nil
	case frame := <-f.frames:
		return frame
	}
}

// Промежуточный снимок можно заменить более свежим, если терминал ещё рисует.
func (f *feed) publish(frame Frame) {
	select {
	case <-f.frames:
	default:
	}
	f.frames <- frame
}

func (f *feed) request(ids ...string) tea.Cmd {
	return func() tea.Msg {
		for _, id := range ids {
			select {
			case f.requests <- id:
			case <-f.ctx.Done():
				return nil
			}
		}
		return nil
	}
}

func LiveReport(ctx context.Context, style presentation.Style, title string, options []Option, expanded map[string]bool, source Source, estimate func(context.Context) string) (*Selection, error) {
	return live(ctx, menu{style: style, title: title, report: true, options: options, expanded: expanded}, source, estimate)
}

func LiveMonitor(ctx context.Context, style presentation.Style, source Source) error {
	_, err := live(ctx, menu{style: style, title: style.Text("monitor"), report: true, watch: &monitor{busy: true, updated: time.Now()}}, source, nil)
	return err
}

func live(parent context.Context, m menu, source Source, estimate func(context.Context) string) (*Selection, error) {
	ctx, cancel := context.WithCancel(parent)
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	f := &feed{ctx: ctx, requests: make(chan string, 1), frames: make(chan Frame, 1)}
	m.feed = f
	m.loading = true
	if m.expanded == nil {
		m.expanded = map[string]bool{}
	}
	if estimate != nil {
		f.cache = make(chan cacheMsg, 1)
		wg.Go(func() { f.cache <- cacheMsg(estimate(ctx)) })
	}
	wg.Go(func() { source(ctx, f.requests, f.publish) })
	final, err := runMenu(m)
	if err != nil || !final.accepted {
		return nil, err
	}
	return &Selection{Action: final.optionIndex()}, nil
}

func (m menu) applyFrame(frame Frame) (tea.Model, tea.Cmd) {
	m.loading = false
	if m.watch != nil && frame.Done {
		m.watch.busy = false
		if frame.Rows != nil {
			m.watch.updated = time.Now()
		}
	}
	if frame.Rows != nil {
		// В едином отчёте сохраняем положение прокрутки относительно выбранной строки.
		anchor := m.optionIndex() < 0 && (!m.panels() || m.grid())
		delta := 0
		if anchor {
			delta = m.offset - m.sections[m.cursor].start
		}
		m.installer = frame.Installer
		if m.hasRunning() && !slices.ContainsFunc(frame.Rows, func(r ReportLine) bool { return busy(r.Status) }) && len(m.opened) > 0 {
			m.collapseGroups()
			anchor = false
		}
		m.original = frame.Rows
		m.layout()
		if anchor && m.optionIndex() < 0 {
			m.offset = max(0, min(m.sections[m.cursor].start+delta, len(m.lines)-m.page()))
		}
	}
	if !m.spinning && m.hasRunning() {
		m.spinning = true
		return m, tea.Batch(m.feed.next, spin())
	}
	return m, m.feed.next
}

func (m menu) runSelected() (tea.Model, tea.Cmd) {
	if m.feed == nil || m.cursor >= len(m.checks) {
		return m, nil
	}
	row := m.checks[m.cursor]
	if busy(row.Status) {
		return m, nil
	}
	if m.watch == nil {
		return m, m.feed.request(row.ID)
	}
	if m.watch.busy {
		return m, nil
	}
	m.watch.busy = true
	return m, m.feed.request("check:" + row.ID)
}
