/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package progress

import (
	"context"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-isatty"
	"golang.org/x/sync/errgroup"
)

var Out io.Writer = os.Stderr

type Option func(*options)

type options struct {
	title     string
	showCount bool
	unit      string
}

// Adds a title in front of the progress bar
func WithTitle(title string) Option {
	return func(o *options) {
		o.title = title
	}
}

// Replaces the percentage with a counter, optionally followed by a unit
func WithCount(unit ...string) Option {
	return func(o *options) {
		if len(unit) > 0 {
			o.unit = unit[0]
		}
		o.showCount = true
	}
}

func Run(ctx context.Context, total int, fn func(context.Context, *Updater) error, opts ...Option) error {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}

	f, ok := Out.(*os.File)
	if total <= 0 || !ok || !isatty.IsTerminal(f.Fd()) {
		return fn(ctx, &Updater{})
	}

	groupCtx, cancel := context.WithCancel(ctx)

	p := tea.NewProgram(
		newModel(total, o),
		tea.WithOutput(Out),
		tea.WithInput(nil),
		tea.WithContext(ctx),
	)
	up := &Updater{send: p.Send}

	var group errgroup.Group
	group.Go(func() error {
		err := fn(groupCtx, up)
		p.Send(doneMsg{})
		return err
	})
	_, uiErr := p.Run()
	cancel()

	workErr := group.Wait()
	if uiErr != nil {
		return uiErr
	}

	return workErr
}
