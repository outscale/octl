//go:build !debug

package spinner

import (
	"context"
	"io"
	"os"

	"charm.land/huh/v2/spinner"
	"github.com/mattn/go-isatty"
)

var Out io.Writer = os.Stderr

// Run runs the fn func and displays a spinner during the execution.
// caveats:
// * try not do display anything while the spinner is displayed, bubbletea messes with the terminal
// * if you really need to display something, be aware that you will need to output \r to reach the beginning of line
// * never have 2 bubbletea contexts at the same time, one of the bubbletea event loop will get stuck
// * no new spinner if another one is running
// * no new spinner if a bubbletea app or a prompt is running
func Run(ctx context.Context, text string, fn func(ctx context.Context) error) error {
	if f, ok := Out.(*os.File); !ok || !isatty.IsTerminal(f.Fd()) {
		return fn(ctx)
	}
	spin := spinner.New().
		Title(text).
		Context(ctx).
		WithOutput(Out).
		WithTheme(Theme{}).
		ActionWithErr(fn)
	return spin.Run()
}
