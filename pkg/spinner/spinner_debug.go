//go:build debug

package spinner

import (
	"context"
	"io"
	"os"
)

var Out io.Writer = os.Stderr

func Run(ctx context.Context, text string, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
