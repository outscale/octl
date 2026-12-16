//go:build !homebrew

package prerun

import (
	"context"
	"os"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-isatty"
	"github.com/outscale/octl/pkg/debug"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/style"
	"github.com/outscale/octl/pkg/update"
	"github.com/outscale/octl/pkg/version"
	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"
)

var once sync.Once

func CheckUpdate(cmd *cobra.Command, args []string) {
	debug.Println("check update ?")
	once.Do(func() {
		if !isatty.IsTerminal(os.Stdout.Fd()) {
			return
		}
		if no, _ := cmd.Flags().GetBool("no-upgrade"); no {
			return
		}
		ghCtx, cancel := context.WithTimeout(cmd.Context(), time.Second)
		defer cancel()
		latest := update.LatestRelease(ghCtx)
		debug.Println("check update", version.Version, latest, semver.Compare(version.Version, latest) < 0)
		if latest == "" || semver.Compare(version.Version, latest) >= 0 {
			return
		}
		_, _ = lipgloss.Fprintln(messages.MsgOut, style.Renderf(style.Default.Yellow, "⬆️ New version %s detected - call octl update to update", latest))
	})
}
