/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package watch

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/outscale/octl/pkg/output/format"
	"github.com/outscale/octl/pkg/spinner"
)

type RefreshMsg struct{}

// Run runs the watcher.
func Run[Error error](ctx context.Context, fmter format.Interface, fn func(ctx context.Context) error, interval time.Duration) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	model, tui := fmter.(*Format)
	var prog *tea.Program
	if tui {
		model.SetRefresh(interval, func() error {
			return fn(ctx)
		})
		prog = tea.NewProgram(model)
		if _, err := prog.Run(); err != nil {
			return fmt.Errorf("watch: %w", err)
		}
		// Forward the error from the API loop
		return model.err
	} else {
		for {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			err := fn(ctx)
			if err != nil {
				return err
			}
			err = spinner.Run(ctx, fmt.Sprintf("Refreshing every %s... Press ctrl+c to exit", interval), func(ctx context.Context) error {
				time.Sleep(interval)
				return nil
			})
			if err != nil {
				return err
			}
		}
	}
}
