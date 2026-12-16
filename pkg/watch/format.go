/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package watch

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/outscale/octl/pkg/output/format"
	"github.com/outscale/octl/pkg/style"
)

type Format struct {
	mu    sync.Mutex
	ctx   context.Context
	v     any
	fmter format.Interface

	stop     chan struct{}
	refresh  func() error
	interval time.Duration
	update   chan struct{}

	spinner spinner.Model

	err error
}

func NewFormat(fmter format.Interface) *Format {
	s := spinner.New()
	s.Spinner = spinner.Dot
	return &Format{
		fmter:   fmter,
		spinner: s,

		update: make(chan struct{}, 1),
		stop:   make(chan struct{}),
	}
}

func (m *Format) SetRefresh(interval time.Duration, refresh func() error) {
	m.interval = interval
	m.refresh = refresh
}

// Init implements tea.Model.
func (m *Format) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.refreshLoop(),
		m.waitForUpdate(),
	)
}

func (m *Format) refreshLoop() tea.Cmd {
	return func() tea.Msg {
		for {
			select {
			case <-m.stop:
				return tea.Quit
			default:
			}
			m.err = m.refresh()
			if m.err != nil {
				return tea.Quit
			}
			m.update <- struct{}{}
			time.Sleep(m.interval)
		}
	}
}

type updateMsg struct{}

func (m *Format) waitForUpdate() tea.Cmd {
	return func() tea.Msg {
		<-m.update
		return updateMsg{}
	}
}

// Update implements tea.Model.
func (m *Format) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			close(m.stop)
			return m, tea.Quit
		}
	case updateMsg:
		return m, m.waitForUpdate()
	default:
		m.spinner, cmd = m.spinner.Update(msg)
	}
	return m, cmd
}

// View implements tea.Model.
func (m *Format) View() tea.View {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.v == nil {
		return tea.NewView("")
	}
	var b strings.Builder
	_ = m.fmter.Format(m.ctx, &b, m.v)
	b.WriteString(style.Default.Yellow.Render(m.spinner.View()))
	b.WriteString(style.Default.Faint.Render(fmt.Sprintf("Refreshing every %s... Press ctrl+c to exit", m.interval)))
	return tea.NewView(b.String())
}

// Format implements format.Interface.
// It does not display anything, as output is managed by Bubbletea through the View() method.
func (m *Format) Format(ctx context.Context, w io.Writer, v any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ctx = ctx
	vv := reflect.ValueOf(v)
	if m.v == nil {
		m.v = reflect.MakeSlice(vv.Type(), 0, 5).Interface()
	}
	// if the input was a single entry, make it a slice
	if vv.Kind() != reflect.Slice {
		sv := reflect.MakeSlice(vv.Type(), 1, 1)
		sv.Index(0).Set(vv)
		vv = sv
	}
	mv := reflect.ValueOf(m.v)
	for i := range vv.Len() {
		mv = reflect.Append(mv, vv.Index(i))
	}
	m.v = mv.Interface()
	return nil
}

// Error implements format.Interface.
func (m *Format) Error(ctx context.Context, v any) error {
	return m.fmter.Error(ctx, v)
}

var (
	_ tea.Model        = (*Format)(nil)
	_ format.Interface = (*Format)(nil)
)
