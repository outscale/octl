package sdk

import (
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/smithy-go/logging"
	"github.com/outscale/octl/pkg/version"
	"github.com/outscale/osc-sdk-go/services/oos/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/middleware"
	"github.com/outscale/osc-sdk-go/v3/pkg/options"
	"github.com/spf13/cobra"
)

func SDKOptions(cmd *cobra.Command) []middleware.MiddlewareChainOption {
	ua := "octl/" + version.Version
	opts := []middleware.MiddlewareChainOption{options.WithUseragent(ua)}
	if verbose, _ := cmd.Flags().GetBool("verbose"); verbose {
		opts = append(opts, options.WithLogging(VerboseLogger{}))
	} else {
		opts = append(opts, options.WithoutLogging())
	}
	return opts
}

func AWSOptions(cmd *cobra.Command) []config.LoadOptionsFunc {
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
