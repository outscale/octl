package notty

import (
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/outscale/octl/pkg/messages"
)

// trick the command help not to be rendered in color
// this init must be executed before the cmd init, generating the command help messages
func init() {
	fd, err := os.CreateTemp("", "doc")
	if err != nil {
		messages.ExitErr(err)
	}
	os.Stdout = fd
	lipgloss.Writer = colorprofile.NewWriter(fd, os.Environ())
}
