package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/itchyny/gojq"
	"github.com/outscale/octl/pkg/config"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/output"
	"github.com/outscale/octl/pkg/spinner"
	"github.com/spf13/cobra"
)

func waitfor[Client any, Error error](ctx context.Context, cmd *cobra.Command, args []string, cl Client, cfg config.Config, hooks ...Hook) error {
	expr, _ := cmd.Flags().GetString("waitfor")

	// force JSON output
	f := cmd.Flags().Lookup("output")
	_ = f.Value.Set("json")

	query, err := gojq.Parse(expr)
	if err != nil {
		return fmt.Errorf("parse waitfor condition: %w", err)
	}

	tmout, _ := cmd.Flags().GetDuration("waitfor-timeout")
	ctx, cancel := context.WithTimeout(ctx, tmout)
	defer cancel()
	interval, _ := cmd.Flags().GetDuration("interval")
	for {
		if ctx.Err() != nil {
			return errors.New("timeout waiting for condition to succeed")
		}
		buf := &bytes.Buffer{}
		output.InjectOutput(buf)
		err := doRun[Client, Error](ctx, cmd, args, cl, cfg, hooks...)
		if err != nil {
			return err
		}

		var raw any
		err = json.Unmarshal(buf.Bytes(), &raw)
		if err != nil {
			return fmt.Errorf("parse JSON: %w", err)
		}
		iter := query.RunWithContext(ctx, raw)
		// we expect a single result, no need for a loop
		v, ok := iter.Next()
		if !ok {
			return errors.New("no result from condition")
		}
		// gojq returned an error
		if err, ok := v.(error); ok {
			return fmt.Errorf("jq error: %w", err)
		}
		switch v {
		case false, "false", 0, "0", "", nil:
		default:
			messages.Success("Condition reached successfully")
			return nil
		}
		err = spinner.Run(ctx, "Waiting for condition to succeed", func(ctx context.Context) error {
			time.Sleep(interval)
			return nil
		})
		if err != nil {
			return err
		}
	}
}
