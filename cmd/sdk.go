package cmd

import (
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/smithy-go/logging"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/octl/pkg/version"
	"github.com/outscale/osc-sdk-go/services/oos/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/middleware"
	"github.com/outscale/osc-sdk-go/v3/pkg/options"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/spf13/cobra"
)

func loadProfile(cmd *cobra.Command, silent bool) *profile.Profile {
	path, _ := cmd.Flags().GetString("config")
	prof, _ := cmd.Flags().GetString("profile")
	var explain profile.Explanation
	p, err := profile.NewWith(func(o *profile.Options) error {
		if path != "" {
			o.FilePath = &path
		}

		if prof != "" {
			o.ProfileName = &prof
		}

		return nil
	}, profile.ExplainTo(&explain))
	if err != nil {
		messages.ExitErr(err)
	}
	if akExp, found := explain.Sources["AccessKey"]; found && !silent {
		msg := "Using credentials from " + akExp
		def, _ := profile.DefaultConfigPath()
		if explain.File != nil && *explain.File != def {
			msg += " (in " + *explain.File + ")"
		}
		messages.Info("%s", msg)
	}
	return p
}

func sdkOptions(cmd *cobra.Command) []middleware.MiddlewareChainOption {
	ua := "octl/" + version.Version
	opts := []middleware.MiddlewareChainOption{options.WithUseragent(ua)}
	if verbose, _ := cmd.Flags().GetBool("verbose"); verbose {
		opts = append(opts, options.WithLogging(sdk.VerboseLogger{}))
	} else {
		opts = append(opts, options.WithoutLogging())
	}
	return opts
}

func awsOptions(cmd *cobra.Command) []config.LoadOptionsFunc {
	ua := "octl/" + version.Version
	opts := []config.LoadOptionsFunc{config.WithAppID(ua)}
	if verbose, _ := cmd.Flags().GetBool("verbose"); verbose {
		opts = append(opts,
			config.WithClientLogMode(aws.LogRequest|aws.LogRequestWithBody|aws.LogResponseWithBody),
			config.WithLogger(logging.NewStandardLogger(os.Stderr)),
			oos.WithUseragent(ua),
		)
	}
	return opts
}
