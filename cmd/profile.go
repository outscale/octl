/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd

import (
	"context"
	"errors"
	"io/fs"
	"os"

	"charm.land/huh/v2"
	"github.com/outscale/goutils/sdk/sanitize"
	"github.com/outscale/octl/pkg/config"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/output"
	"github.com/outscale/octl/pkg/output/read"
	"github.com/outscale/octl/pkg/runner"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

var sanitizer = sanitize.NewStruct(sanitize.MatchField(sanitize.Sensitive), sanitize.RedactField(sanitize.KeepFirst2Last2))

// profileCmd represents the profile command
var profileCmd = &cobra.Command{
	GroupID: "config",
	Use:     "profile",
	Short:   "Profile file management",
	Long:    `Creates, updates profile from a config file`,
}

var profileListCmd = &cobra.Command{
	Use:     "list",
	Short:   "Lists all profiles from a config file",
	Aliases: []string{"ls"},
	Run:     listProfiles,
}

var profileCurrentCmd = &cobra.Command{
	Use:   "current",
	Short: "Display the profile used based on flags/env",
	Run:   runner.WithMultipleProfiles(currentProfile),
}

var profileAddCmd = &cobra.Command{
	Use:   "add name",
	Short: "Add a profile to a config file",
	Args:  cobra.ExactArgs(1),
	Run:   addProfile,
}

var profileUseCmd = &cobra.Command{
	Use:   "use name",
	Short: "Mark a profile as the default one",
	Args:  cobra.ExactArgs(1),
	Run:   setDefaultProfile,
}

var profileDeleteCmd = &cobra.Command{
	Use:     "delete name",
	Aliases: []string{"del", "rm"},
	Short:   "Delete a profile from a config file",
	Args:    cobra.ExactArgs(1),
	Run:     deleteProfile,
}

func init() {
	rootCmd.AddCommand(profileCmd)
	profileCmd.AddCommand(profileListCmd)
	profileCmd.AddCommand(profileAddCmd)
	profileCmd.AddCommand(profileUseCmd)
	profileCmd.AddCommand(profileCurrentCmd)
	profileCmd.AddCommand(profileDeleteCmd)

	profileAddCmd.Flags().String("ak", "", "Access Key")
	profileAddCmd.Flags().String("sk", "", "Secret Key - if not specified, you prompted to enter it")
	profileAddCmd.Flags().String("region", "eu-west-2", "Region")
	profileAddCmd.Flags().Bool("default", false, "Sets the new profile as the default")
	_ = cobra.MarkFlagRequired(profileAddCmd.Flags(), "ak")
	_ = profileAddCmd.RegisterFlagCompletionFunc(
		"region",
		cobra.FixedCompletions([]cobra.Completion{"eu-west-2", "us-west-1", "us-east-2", "cloudgouv-eu-west-1", "ap-northeast-1"}, cobra.ShellCompDirectiveDefault),
	)
}

type profileEntry struct {
	Name           string `json:"name"`
	Default        bool   `json:"default,omitempty"`
	profile.Fields `json:",inline"`
}

var profileColumns = config.Columns{{Title: "Name", Content: ".name"}, {Title: "Region", Content: ".region"}, {Title: "Default", Content: ".default"}}

func configPath(cmd *cobra.Command) string {
	path, _ := cmd.Flags().GetString("config")
	if path == "" {
		path = os.Getenv("OSC_CONFIG_FILE")
	}
	if path == "" {
		path, _ = profile.DefaultConfigPath()
	}
	return path
}

func loadConfig(cmd *cobra.Command) (*profile.ConfigFile, error) {
	return profile.LoadConfigFile(profile.Options{FilePath: new(configPath(cmd))})
}

func listProfiles(cmd *cobra.Command, _ []string) {
	cf, err := loadConfig(cmd)
	if err != nil {
		messages.ExitErr(err)
	}
	_, out, err := output.NewFromFlags(cmd.Flags(), "table", "", profileColumns, false, nil)
	if err != nil {
		messages.ExitErr(err)
	}
	lst, err := cf.ListProfiles()
	if err != nil {
		messages.ExitErr(err)
	}
	profs := lo.Map(lst, func(p profile.Profile, _ int) profileEntry { return profileEntry(p) })
	err = out.Output(cmd.Context(), read.Static(sanitizer.Sanitize(profs)))
	if err != nil {
		messages.ExitErr(err)
	}
}

func currentProfile(ctx context.Context, cmd *cobra.Command, _ []string, p *profile.Profile) error {
	_, out, err := output.NewFromFlags(cmd.Flags(), "yaml", "", profileColumns, false, nil)
	if err != nil {
		return err
	}
	return out.Output(ctx, read.Static(sanitizer.Sanitize(profileEntry(*p))))
}

func addProfile(cmd *cobra.Command, args []string) {
	name := args[0]

	cf, err := loadConfig(cmd)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		cf = &profile.ConfigFile{
			FilePath: new(configPath(cmd)),
		}
	case err != nil:
		messages.ExitErr(err)
	}
	if _, err := cf.Profile(name); err == nil {
		messages.Exit(1, "Profile %q already exists", name)
	}

	ak, _ := cmd.Flags().GetString("ak")
	if ak == "" {
		messages.Exit(1, "Access key is required")
	}

	sk, _ := cmd.Flags().GetString("sk")
	if sk == "" {
		var err error
		sk, err = Prompt("Enter the secret Key:", huh.EchoModePassword)
		if err != nil {
			messages.ExitErr(err)
		}
	}
	if sk == "" {
		messages.Exit(1, "Secret key is required")
	}
	region, _ := cmd.Flags().GetString("region")
	if region == "" {
		messages.Exit(1, "Region is required")
	}
	def, _ := cmd.Flags().GetBool("default")
	newProfile := profile.Profile{
		Name:      name,
		AccessKey: ak,
		SecretKey: sk,
		Region:    region,
		Default:   def,
	}
	err = cf.AddProfile(newProfile)
	if err == nil {
		err = cf.Save()
	}
	if err != nil {
		messages.ExitErr(err)
	}
	messages.Success("Profile %q has been added", name)
}

func setDefaultProfile(cmd *cobra.Command, args []string) {
	name := args[0]
	cf, err := loadConfig(cmd)
	if err == nil {
		err = cf.SetDefault(name)
	}
	if err == nil {
		err = cf.Save()
	}
	if err != nil {
		messages.ExitErr(err)
	}
	messages.Success("Profile %q is now the default", name)
}

func deleteProfile(cmd *cobra.Command, args []string) {
	name := args[0]
	cf, err := loadConfig(cmd)
	if err == nil {
		err = cf.RemoveProfile(name)
	}
	if err == nil {
		err = cf.Save()
	}
	if err != nil {
		messages.ExitErr(err)
	}
	messages.Success("Profile %q has been deleted", name)
}
