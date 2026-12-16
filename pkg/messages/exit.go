/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package messages

import (
	"errors"
	"os"

	tea "charm.land/bubbletea/v2"
)

func Exit(code int, format string, a ...any) {
	Err(format, a...)
	os.Exit(code)
}

func ExitErr(err error) {
	if errors.Is(err, tea.ErrProgramKilled) {
		os.Exit(1)
	}
	Exit(1, "failure: %v", err)
}
