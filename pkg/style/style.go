/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>
SPDX-License-Identifier: BSD-3-Clause
*/
package style

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

const (
	greenLight, greenDark   = "28", "113"
	yellowLight, yellowDark = "136", "184"
	redLight, redDark       = "160", "202"
	gray                    = "240"
)

var (
	Default Palette
	IsDark  bool
)

type Palette struct {
	Green, Yellow, Red, Gray, Faint, Error lipgloss.Style
}

func init() {
	IsDark = compat.HasDarkBackground
	Default = New(IsDark)
}

func New(isDark bool) Palette {
	lightDark := lipgloss.LightDark(isDark)
	red := lightDark(lipgloss.Color(redLight), lipgloss.Color(redDark))
	return Palette{
		Green:  lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color(greenLight), lipgloss.Color(greenDark))),
		Yellow: lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color(yellowLight), lipgloss.Color(yellowDark))),
		Red:    lipgloss.NewStyle().Foreground(red),
		Gray:   lipgloss.NewStyle().Foreground(lipgloss.Color(gray)),

		Faint: lipgloss.NewStyle().Faint(true),
		Error: lipgloss.NewStyle().Foreground(red).Bold(true),
	}
}

type Theme struct{}

func (Theme) Theme(_ bool) *huh.Styles {
	t := huh.ThemeBase(IsDark)
	lightDark := lipgloss.LightDark(IsDark)
	t.Focused.Title = t.Focused.Title.Foreground(Default.Yellow.GetForeground())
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
