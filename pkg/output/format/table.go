/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>
SPDX-License-Identifier: BSD-3-Clause
*/
package format

import (
	"cmp"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"slices"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/x/term"
	"github.com/outscale/octl/pkg/config"
	"github.com/outscale/octl/pkg/debug"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/style"
	"github.com/samber/lo"
)

const StateDisappeared = "<disappeared>"

var (
	colors = map[string]map[string]lipgloss.Style{
		"State": {
			"running":   style.Default.Green,
			"available": style.Default.Green,
			"ACTIVE":    style.Default.Green,
			"InService": style.Default.Green,
			"attached":  style.Default.Green,
			"in-use":    style.Default.Green,
			"allocated": style.Default.Green,
			"active":    style.Default.Green,
			"UP":        style.Default.Green,

			"creating":           style.Default.Yellow,
			"pending":            style.Default.Yellow,
			"starting":           style.Default.Yellow,
			"stopping":           style.Default.Yellow,
			"stopped":            style.Default.Yellow,
			"INACTIVE":           style.Default.Yellow,
			"disabled":           style.Default.Yellow,
			"confirming":         style.Default.Yellow,
			"attaching":          style.Default.Yellow,
			"detaching":          style.Default.Yellow,
			"shutting-down":      style.Default.Yellow,
			"pending-acceptance": style.Default.Yellow,
			"UNKNOWN":            style.Default.Yellow,

			"deleting":     style.Default.Red,
			"deleted":      style.Default.Red,
			"OutOfService": style.Default.Red,
			"rejected":     style.Default.Red,
			"expired":      style.Default.Red,
			"failed":       style.Default.Red,
			"terminated":   style.Default.Red,
			"DOWN":         style.Default.Red,
			"EXPIRED":      style.Default.Red,

			StateDisappeared: style.Default.Faint,
		},
		"Status": {
			"ready": style.Default.Green,

			"pending":   style.Default.Yellow,
			"deleting":  style.Default.Yellow,
			"deploying": style.Default.Yellow,

			"failed": style.Default.Red,

			StateDisappeared: style.Default.Faint,
		},
	}

	errCantFormat = errors.New("cant format")
)

type TabularFormatter interface {
	Format(ctx context.Context, w io.Writer, header []string, data [][]string) error
}

type Tabular struct {
	Sort    *config.Sort
	Columns config.Columns

	Formatter TabularFormatter
}

func row(v any) ([]string, error) {
	switch v := v.(type) {
	case []string:
		return v, nil
	default:
		return nil, errCantFormat
	}
}

func rows(v any) ([][]string, error) {
	rows := [][]string{}
	switch v := v.(type) {
	case [][]string:
		rows = v
	case []string:
		rows = append(rows, v)
	case []any:
		for _, rv := range v {
			rr, err := row(rv)
			if err != nil {
				return nil, err
			}
			rows = append(rows, rr)
		}
	default:
		return nil, errCantFormat
	}
	return rows, nil
}

func (t Tabular) Format(ctx context.Context, w io.Writer, v any) error {
	headers := lo.Map(t.Columns, func(c config.Column, _ int) string {
		return c.Title
	})
	// build table
	rows, err := rows(v)
	if err != nil {
		messages.Info("Unable to format as a table, switching to YAML...")
		return YAML{}.Format(ctx, w, v)
	}
	// styling
	for r := range rows {
		for c := range rows[r] {
			styles, found := colors[headers[c]]
			if !found {
				continue
			}
			vstyle, found := styles[rows[r][c]]
			if found {
				rows[r][c] = vstyle.Render(rows[r][c])
			}
		}
	}
	// sort
	if t.Sort != nil {
		scols := t.Sort.Columns
		if len(scols) == 0 {
			scols = lo.Range(len(headers))
		}
		sorder := t.Sort.Order
		if len(sorder) < len(scols) {
			last := 1
			if len(sorder) > 0 {
				last = sorder[len(sorder)-1]
			}
			sorder = append(sorder, lo.RepeatBy(len(scols)-len(sorder), func(_ int) int { return last })...)
		}
		slices.SortFunc(rows, func(a, b []string) int {
			for i, col := range scols {
				ai := a[col]
				var bi string
				if len(b) >= col+1 {
					bi = b[col]
				}
				c := cmp.Compare(ai, bi)
				if c != 0 {
					return c * sorder[i]
				}
			}
			return 0
		})
	}

	return t.Formatter.Format(ctx, w, headers, rows)
}

func (Tabular) Error(ctx context.Context, v any) error {
	return YAML{}.Error(ctx, v)
}

type TableFormatter struct{}

func (f TableFormatter) Format(ctx context.Context, w io.Writer, headers []string, data [][]string) error {
	// build table
	cellStyle := lipgloss.NewStyle().Padding(0, 1)
	headerStyle := lipgloss.NewStyle().Bold(true).Align(lipgloss.Center)
	ot := table.New().
		Border(lipgloss.NormalBorder()).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return cellStyle
		}).Headers(headers...)
	// compute table width
	width := lo.Sum(
		lo.Map(headers, func(_ string, i int) int {
			// max is the row having the longest value for col i
			max := lo.MaxBy(data, func(a []string, b []string) bool {
				if len(a) <= i {
					return false
				}
				if len(b) <= i {
					return true
				}
				return len(a[i]) > len(b[i])
			})
			if len(max) <= i {
				return 3
			}
			debug.Println("col", i, "max", max[i], "len", len(max[i])+3)
			return len(max[i]) + 3
		}),
	)
	if fd, ok := w.(*os.File); ok && IsTerminal(w) {
		// resize if width greater than term width
		termWidth, _, _ := term.GetSize(fd.Fd())
		if termWidth > 40 && width > termWidth-1 {
			debug.Println("reducing width from", width, "to", termWidth)
			ot.Width(termWidth)
		}
	}
	// render !
	ot.Rows(data...)

	_, err := lipgloss.Fprintln(w, ot)
	return err
}

type CSVFormatter struct{}

func (f CSVFormatter) Format(ctx context.Context, w io.Writer, headers []string, data [][]string) error {
	cw := csv.NewWriter(w)
	defer func() {
		cw.Flush()
	}()

	err := cw.Write(headers)
	if err != nil {
		return err
	}
	for _, row := range data {
		err := cw.Write(row)
		if err != nil {
			return err
		}
	}
	return nil
}
