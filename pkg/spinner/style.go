package spinner

import (
	"charm.land/huh/v2/spinner"
	"github.com/outscale/octl/pkg/style"
)

type Theme struct{}

func (Theme) Theme(hasDark bool) *spinner.Styles {
	return &spinner.Styles{
		Spinner: style.Yellow,
		Title:   style.Faint,
	}
}
