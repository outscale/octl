package cmd

import (
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func walkCommandTree(root *cobra.Command, fn func(cmd *cobra.Command)) {
	fn(root)
	for _, child := range root.Commands() {
		walkCommandTree(child, fn)
	}
}

func walkCommandTreeWithFlag(root *cobra.Command, flag string, fn func(cmd *cobra.Command)) {
	walkCommandTree(root, func(cmd *cobra.Command) {
		if cmd.Flags().Lookup(flag) == nil {
			return
		}
		fn(cmd)
	})
}

func setFlag(f *pflag.Flag, v string) error {
	f.Changed = true
	return f.Value.Set(v)
}

func registerAutoCompletion(
	rootCmd *cobra.Command,
	flag string,
	run func(*cobra.Command, *profile.Profile) ([]cobra.Completion, cobra.ShellCompDirective),
) {
	walkCommandTreeWithFlag(rootCmd, flag, func(cmd *cobra.Command) {
		_ = cmd.RegisterFlagCompletionFunc(
			flag,
			func(cmd *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
				ps, _, err := sdk.LoadProfile(cmd)
				if err != nil || len(ps) == 0 {
					return nil, cobra.ShellCompDirectiveDefault
				}
				return run(cmd, ps[0])
			},
		)
	})
}
