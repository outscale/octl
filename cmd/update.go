//go:build !homebrew

/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd

import (
	"fmt"

	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/preferences"
	"github.com/outscale/octl/pkg/update"
	"github.com/spf13/cobra"
)

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update octl to the latest version",
	Long: `--preview will configure octl to download preview versions for this commands and all future updates.
Use --preview=false to return to official versions.`,
	Run: func(cmd *cobra.Command, args []string) {
		pre := cmd.Flags().Lookup("preview")
		if pre != nil && pre.Changed {
			val, _ := cmd.Flags().GetBool("preview")
			_ = preferences.SetGlobal(func(prefs *preferences.Preferences) {
				prefs.Update.AllowPrereleases = val
				if val {
					messages.Info("octl will now update to preview releases")
				} else {
					messages.Info("octl will now update to official releases")
				}
			})
		}

		var opts []update.UpdateOption
		if cmd.Flag("ignore-signature-verification").Value.String() == "true" {
			opts = append(opts, update.WithIgnoreSignature())
		}
		if cmd.Flag("ignore-digest-verification").Value.String() == "true" {
			opts = append(opts, update.WithIgnoreDigest())
		}

		err := update.Update(cmd.Context(), opts...)
		if err != nil {
			messages.ExitErr(fmt.Errorf("unable to update: %w", err))
		}
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)

	updateCmd.Flags().Bool("ignore-signature-verification", false, "Ignore signature verification for the update")
	updateCmd.Flags().Bool("ignore-digest-verification", false, "Ignore digest verification for the update")
	updateCmd.Flags().Bool("preview", false, "Update to preview releases")
}
