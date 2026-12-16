/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package progress

import (
	"fmt"
	"slices"
	"strings"

	bbprogress "charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/outscale/octl/pkg/style"
)

var _ tea.Model = (*Model)(nil)

const maxWidth = 48

type task struct {
	id    uint64
	label string
}

type Model struct {
	options
	total int
	done  int

	padding int
	quit    bool

	bar   bbprogress.Model
	spin  spinner.Model
	tasks []task
}

func newModel(total int, o options) *Model {
	bar := bbprogress.New(bbprogress.WithColors(style.Yellow.GetForeground()))
	bar.EmptyColor = style.Gray.GetForeground()
	bar.PercentageStyle = style.Faint
	bar.ShowPercentage = !o.showCount

	spin := spinner.New()
	spin.Spinner = spinner.Dot
	spin.Style = style.Yellow

	m := &Model{
		options: o,
		total:   total,
		bar:     bar,
		spin:    spin,
	}
	if m.title != "" {
		m.title = style.Faint.Render(m.title) + "  "
		m.padding = lipgloss.Width(m.title)
	}
	if m.showCount {
		m.padding += lipgloss.Width(m.count(total))
	}

	return m
}

func (m *Model) Init() tea.Cmd {
	return m.spin.Tick
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case progressMsg:
		m.done = min(m.total, m.done+msg.delta)
	case taskStartMsg:
		m.tasks = append(m.tasks, task(msg))
	case taskDoneMsg:
		m.tasks = slices.DeleteFunc(m.tasks, func(t task) bool {
			return t.id == msg.id
		})
	case doneMsg:
		m.quit = true
		return m, tea.Quit
	case tea.WindowSizeMsg:
		m.bar.SetWidth(min(maxWidth, msg.Width-m.padding))
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) View() tea.View {
	if m.quit {
		return tea.NewView("")
	}

	var b strings.Builder
	b.WriteString(m.title)
	b.WriteString(m.bar.ViewAs(float64(m.done) / float64(m.total)))
	if m.showCount {
		b.WriteString(m.count(m.done))
	}
	if len(m.tasks) == 0 {
		return tea.NewView(b.String())
	}

	spinner := m.spin.View()
	for _, t := range m.tasks {
		b.WriteByte('\n')
		b.WriteString(spinner)
		b.WriteByte(' ')
		b.WriteString(style.Faint.Render(t.label))
	}

	return tea.NewView(b.String())
}

func (m *Model) count(done int) string {
	s := fmt.Sprintf("%d/%d", done, m.total)
	if m.unit != "" {
		s += " " + m.unit
	}

	return "  " + style.Faint.Render(s)
}
