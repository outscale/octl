/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>
SPDX-License-Identifier: BSD-3-Clause
*/
package style

import (
	"os"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

var (
	Green  = lipgloss.NewStyle().Foreground(lipgloss.Color("113"))
	Yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("184"))
	Red    = lipgloss.NewStyle().Foreground(lipgloss.Color("202"))
	Gray   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	Faint = lipgloss.NewStyle().Faint(true)
	Error = lipgloss.NewStyle().Foreground(lipgloss.Color("202")).Bold(true)

	isDarkMode bool
)

func init() {
	// Workaround for https://github.com/charmbracelet/huh/issues/834
	isDarkMode = lipgloss.HasDarkBackground(os.Stdin, os.Stderr)
}

type Theme struct{}

func (Theme) Theme(_ bool) *huh.Styles {
	t := huh.ThemeBase(isDarkMode)
	lightDark := lipgloss.LightDark(isDarkMode)
	t.Focused.Title = t.Focused.Title.Foreground(lipgloss.Color("184"))
	t.Focused.FocusedButton = t.Focused.FocusedButton.
		Border(lipgloss.NormalBorder()).
		BorderForeground(lightDark(lipgloss.Color("236"), lipgloss.Color("254"))).
		Foreground(lightDark(lipgloss.Color("0"), lipgloss.Color("15"))).
		Background(lipgloss.NoColor{})
	t.Focused.BlurredButton = t.Focused.BlurredButton.
		Border(lipgloss.NormalBorder()).
		BorderForeground(lightDark(lipgloss.Color("254"), lipgloss.Color("236"))).
		Foreground(lightDark(lipgloss.Color("239"), lipgloss.Color("248"))).
		Background(lipgloss.NoColor{})
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.PaddingRight(1)
	return t
}
