/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package progress

import (
	"sync/atomic"

	tea "charm.land/bubbletea/v2"
)

type Updater struct {
	send  func(tea.Msg)
	count atomic.Uint64
}

type doneMsg struct{}

type progressMsg struct {
	delta int
}

type taskStartMsg struct {
	id    uint64
	label string
}

type taskDoneMsg struct {
	id uint64
}

func (u *Updater) Add(n int) {
	if u.send == nil || n <= 0 {
		return
	}

	u.send(progressMsg{delta: n})
}

func (u *Updater) Inc() {
	u.Add(1)
}

func (u *Updater) Track(label string) func() {
	if u.send == nil {
		return func() {}
	}

	id := u.count.Add(1)
	u.send(taskStartMsg{
		id:    id,
		label: label,
	})

	return func() {
		u.send(taskDoneMsg{id: id})
	}
}
