package runner

import (
	"context"
	"errors"

	"github.com/outscale/octl/pkg/flags"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/preferences"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/spf13/cobra"
)

type CobraRunFunc func(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error

func PrerunWithProfile(run CobraRunFunc) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		ps, _, err := sdk.LoadProfile(cmd)
		if err != nil {
			return err
		}
		for _, p := range ps {
			ctx := preferences.ContextFromProfile(cmd.Context(), p)
			err := run(ctx, cmd, args, p)
			if err != nil {
				return err
			}
		}
		return nil
	}
}

func WithSingleProfile(run CobraRunFunc) func(*cobra.Command, []string) {
	return withProfile(run, false)
}

func WithMultipleProfiles(run CobraRunFunc) func(*cobra.Command, []string) {
	return withProfile(run, true)
}

func withProfile(run CobraRunFunc, allowMultiple bool) func(*cobra.Command, []string) {
	return func(cmd *cobra.Command, args []string) {
		ps, explains, err := sdk.LoadProfile(cmd)
		if err != nil {
			messages.ExitErr(err)
		}
		if !allowMultiple && len(ps) > 1 {
			messages.ExitErr(errors.New("this command only works with a single profile"))
		}

		exit := func(err error) {
			cerr := flags.CloseAll(cmd.Flags())
			if err != nil {
				messages.ExitErr(err)
			}
			if cerr != nil {
				messages.ExitErr(cerr)
			}
		}
		for i, p := range ps {
			ctx := preferences.ContextFromProfile(cmd.Context(), p)
			if akExp, found := explains[i].Sources["AccessKey"]; found {
				msg := "Using credentials from " + akExp
				def, _ := profile.DefaultConfigPath()
				if explains[i].File != nil && *explains[i].File != def {
					msg += " (in " + *explains[i].File + ")"
				}
				messages.Info("%s", msg)
			}
			err := run(ctx, cmd, args, p)
			if err != nil {
				exit(err)
			}
		}
		exit(nil)
	}
}
