package prerun

import (
	"errors"

	"github.com/spf13/cobra"
)

func NoWatchMultiprofile(cmd *cobra.Command) error {
	all, _ := cmd.Flags().GetBool("all-profiles")
	ps, _ := cmd.Flags().GetStringSlice("profile")
	if len(ps) <= 1 && !all {
		return nil
	}
	watch, _ := cmd.Flags().GetBool("watch")
	if watch {
		return errors.New("--watch can only be used with a single profile")
	}
	waitfor, _ := cmd.Flags().GetString("waitfor")
	if waitfor != "" {
		return errors.New("--waitfor can only be used with a single profile")
	}
	return nil
}
