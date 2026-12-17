/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd

import (
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/outscale/octl/cmd/prerun"
	"github.com/outscale/octl/pkg/markdown"
	"github.com/outscale/octl/pkg/output"
	"github.com/outscale/octl/pkg/version"
	"github.com/outscale/osc-sdk-go/services/oks/v3"
	"github.com/outscale/osc-sdk-go/services/osc/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

var (
	a = lipgloss.NewStyle().Foreground(lipgloss.Color("#AE56CF")).Render
	b = lipgloss.NewStyle().Foreground(lipgloss.Color("#2330B6")).Render
	c = lipgloss.NewStyle().Foreground(lipgloss.Color("#17A7EE")).Render
	d = lipgloss.NewStyle().Foreground(lipgloss.Color("#18D759")).Render
	e = lipgloss.NewStyle().Foreground(lipgloss.Color("#F1F139")).Render
	// f = lipgloss.NewStyle().Foreground(lipgloss.Color("#F6683C")).Render
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "octl",
	Short: "A modern CLI for Outscale services",
	Long: lipgloss.Sprint("```" + a(`
                    __     __
  ____     _____   / /_   / /
 / __ \   / ___/  / __/  / /
/ /_/ /  / /__   / /_   / /
\____/   \___/   \__/  /_/`) + `
` + b(`One CLI to rule them all,`) + `
` + c(`one CLI to find them,`) + `
` + d(`one CLI to bring them all`) + `
` + e(`and in the terminal bind them.`) + `
` + "```"),
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		prerun.Silence(cmd)
		prerun.CheckFalse(cmd, args)
		prerun.CheckUpdate(cmd, args)
	},
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return prerun.NoWatchMultiprofile(cmd)
	},
	Run:               root,
	SilenceErrors:     true, // do not display errors when an error occurred, we do it
	SilenceUsage:      true, // do not display usage when an error occurred, the user will need to call -h
	DisableAutoGenTag: true,
}

func Root() *cobra.Command {
	return rootCmd
}

func init() {
	cobra.EnableTraverseRunHooks = true

	md := markdown.NewRenderer()
	if long, err := md.Render(rootCmd.Long); err == nil {
		rootCmd.Long = long
	}
	rootCmd.AddGroup(&cobra.Group{ID: "services", Title: "OUTSCALE Services Commands"})
	rootCmd.AddGroup(&cobra.Group{ID: "config", Title: "Configuration Commands"})

	rootCmd.Flags().Bool("version", false, "Display version")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Verbose output")
	rootCmd.PersistentFlags().BoolP("silent", "s", false, "Hides all information messages")

	rootCmd.PersistentFlags().String("config", "", "Path of profile file (by default, ~/.osc/config.json)")
	rootCmd.PersistentFlags().StringSlice("profile", nil, fmt.Sprintf("Profile(s) to use in profile file (by default, %q)", profile.DefaultProfile))
	rootCmd.PersistentFlags().BoolP("all-profiles", "A", false, "Run command on all profiles")

	rootCmd.PersistentFlags().String("template", "", "JSON template file for query body")
	rootCmd.PersistentFlags().String("payload", "", "JSON content for query body")
	rootCmd.PersistentFlags().String("root", "", "the root attribute for the template or payload")
	_ = rootCmd.PersistentFlags().MarkHidden("root")
	rootCmd.PersistentFlags().Bool("dry-run", false, "Display the request payload that would be sent to the API without sending it")

	rootCmd.PersistentFlags().String("jq", "", "jq filter")
	rootCmd.PersistentFlags().StringSlice("filter", nil, `comma separated list of filters for results - name:value,name:value, alias for jq filter 'select(.name | tostring | test("value"))'`)
	rootCmd.PersistentFlags().Bool("reverse", false, "reverse the order of results")
	_ = rootCmd.PersistentFlags().MarkHidden("reverse")
	rootCmd.PersistentFlags().Bool("split", false, "split multiline string")
	_ = rootCmd.PersistentFlags().MarkHidden("split")
	rootCmd.PersistentFlags().Bool("decode", false, "decode base64 content")
	_ = rootCmd.PersistentFlags().MarkHidden("decode")
	rootCmd.PersistentFlags().Int("skip", 0, "skip the first n results")
	_ = rootCmd.PersistentFlags().MarkHidden("skip")

	rootCmd.PersistentFlags().Bool("watch", false, "repeatedly call the API and display changes")
	rootCmd.PersistentFlags().Bool("elapsed", true, "add elapsed time column when using --watch")
	rootCmd.PersistentFlags().String("waitfor", "", "repeatedly call the API until the specified jq expression returns 1/true or a non empty result")
	rootCmd.PersistentFlags().Duration("interval", 5*time.Second, "interval between two watch/waitfor iterations")
	rootCmd.PersistentFlags().Duration("waitfor-timeout", 10*time.Minute, "maximum duration of a wait")
	rootCmd.PersistentFlags().Bool("dedup-by-time", false, "dedup by time")
	_ = rootCmd.PersistentFlags().MarkHidden("dedup-by-time")

	rootCmd.PersistentFlags().Int("max-pages", 20, "maximum number of pages a command can fetch")

	rootCmd.PersistentFlags().StringP("columns", "c", "", "columns to display - [+]<title>:<jq query for content>||<title>:<jq query for content>")
	rootCmd.PersistentFlags().StringP("output", "o", "", "output format (json, yaml, table, csv, text, none)")
	rootCmd.PersistentFlags().Bool("raw", false, "raw output (disables max-pages), default for api commands")
	rootCmd.PersistentFlags().StringP("out-file", "O", "", "redirect output to file")
	rootCmd.PersistentFlags().Bool("single", false, "convert single entry lists to a single object")
	rootCmd.PersistentFlags().String("style", output.DefaultStyle, "style to use for syntax-highlighting ("+strings.Join(output.Styles(), ", ")+")")
	// Currently only exposed in kubeconfig commands, but could be used elsewhere.
	rootCmd.PersistentFlags().Bool("print-path", false, "")
	_ = rootCmd.PersistentFlags().MarkHidden("print-path")

	rootCmd.PersistentFlags().Bool("no-upgrade", false, "do not check for new versions")
	rootCmd.PersistentFlags().BoolP("yes", "y", false, "answer yes to all prompts")

	rootCmd.PersistentFlags().StringSlice("hooks", nil, "")
	_ = rootCmd.PersistentFlags().MarkHidden("hooks")

	_ = rootCmd.RegisterFlagCompletionFunc(
		"output",
		cobra.FixedCompletions([]cobra.Completion{"json", "yaml", "table", "csv", "none", "text"}, cobra.ShellCompDirectiveDefault),
	)
	_ = rootCmd.RegisterFlagCompletionFunc("style", func(_ *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		return lo.Map(output.Styles(), func(s string, _ int) cobra.Completion { return cobra.Completion(s) }), cobra.ShellCompDirectiveDefault
	})

	_ = rootCmd.RegisterFlagCompletionFunc("profile", func(cmd *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		cf, err := loadConfig(cmd)
		if err != nil {
			return nil, cobra.ShellCompDirectiveDefault
		}
		lst, err := cf.ListProfiles()
		if err != nil {
			return nil, cobra.ShellCompDirectiveDefault
		}
		return lo.Map(lst, func(p profile.Profile, _ int) cobra.Completion { return cobra.Completion(p.Name) }), cobra.ShellCompDirectiveDefault
	})
}

func root(cmd *cobra.Command, _ []string) {
	if b, _ := cmd.Flags().GetBool("version"); b {
		fmt.Printf("octl version %s\n", version.Version)
		build, ok := debug.ReadBuildInfo()
		if ok {
			fmt.Println("Based on:")
			for _, dep := range build.Deps {
				switch dep.Path {
				case "github.com/outscale/osc-sdk-go/v3", "github.com/aws/aws-sdk-go-v2/service/s3", "k8s.io/kubectl":
					fmt.Printf("* %s %s\n", dep.Path, dep.Version)
				}
			}
		}
		fmt.Println("Providers:")
		fmt.Printf("* osc: %s\n", osc.Version)
		fmt.Printf("* oks: %s\n", oks.Version)
		return
	}
	_ = cmd.Help()
}
