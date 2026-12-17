/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	commandbuilder "github.com/outscale/octl/pkg/builder/command"
	"github.com/outscale/octl/pkg/config"
	"github.com/outscale/octl/pkg/debug"
	"github.com/outscale/octl/pkg/flags"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/preferences"
	"github.com/outscale/octl/pkg/runner"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/services/oks/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

// oksCmd represents the kubecommand
var oksCmd = &cobra.Command{
	GroupID:           "services",
	Use:               "kube",
	Short:             "OUTSCALE Kubernetes as a Service (OKS) management",
	Aliases:           []string{"oks"},
	PersistentPreRunE: runner.PrerunWithProfile(flagNamesToID),
}

var projectUseCmd = &cobra.Command{
	Use:   "use [id_or_name]",
	Short: "Set a default project for cluster commands, reset it without args",
	Run:   useProject,
	Args:  cobra.MaximumNArgs(1),
}

var clusterUseCmd = &cobra.Command{
	Use:   "use [id_or_name]",
	Short: "Set a default cluster for cluster commands, reset it without args",
	Run:   useCluster,
	Args:  cobra.MaximumNArgs(1),
}

func init() {
	rootCmd.AddCommand(oksCmd)
	b := commandbuilder.NewBuilder("kube", "https://docs.outscale.com/oks.html")
	b.Build(oksCmd, kube)

	// Add --project flag to kube cluster commands
	clusterCmd, _ := lo.Find(oksCmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "cluster" })
	clusterCmd.PersistentFlags().String("project", "", "Name or ID of project")
	_ = flags.MarkAsNoForward(clusterCmd.PersistentFlags(), "project")
	clusterCmd.PersistentPreRunE = runner.PrerunWithProfile(clusterArgToID)
	clusterCreateCmd, _ := lo.Find(clusterCmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "create" })
	_ = flags.SetDefault(clusterCreateCmd.Flags(), "project", "")

	// Remap <cluster ls --project name> to <project clusters name>
	projectCmd, _ := lo.Find(oksCmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "project" })
	projectCmd.PersistentPreRunE = runner.PrerunWithProfile(projectArgToID)
	projectClustersCmd, _ := lo.Find(projectCmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "clusters" })
	clusterListCmd, _ := lo.Find(clusterCmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "list" })
	runClusterListCmd := clusterListCmd.Run
	clusterListCmd.Run = func(cmd *cobra.Command, args []string) {
		// remap flag to arg
		project, _ := cmd.Flags().GetString("project")
		if project != "" {
			cmd.Flag("project").Changed = false
			projectClustersCmd.Run(cmd, []string{project})
		} else {
			runClusterListCmd(cmd, nil)
		}
	}

	// cluster/project use
	projectCmd.AddCommand(projectUseCmd)
	clusterCmd.AddCommand(clusterUseCmd)

	// control-plane autocompletion
	registerAutoCompletion(oksCmd, "control-plane", autoCompleteControlPlane)
	// subregion autocompletion
	registerAutoCompletion(oksCmd, "subregions", autoCompleteSubregion)
	// version autocompletion
	registerAutoCompletion(oksCmd, "version", autoCompleteVersion)
}

func kube(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err == nil {
		err = runner.Run[*oks.Client, *oks.ErrorResponse](ctx, cmd, args, cl, config.For("kube"))
	}
	return err
}

func autoCompleteControlPlane(cmd *cobra.Command, p *profile.Profile) ([]cobra.Completion, cobra.ShellCompDirective) {
	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err != nil {
		return nil, cobra.ShellCompDirectiveDefault
	}
	resp, err := cl.GetControlPlanePlans(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveDefault
	}
	return lo.Map(resp.ControlPlanes, func(plan string, _ int) cobra.Completion { return cobra.Completion(plan) }), cobra.ShellCompDirectiveDefault
}

func autoCompleteSubregion(cmd *cobra.Command, p *profile.Profile) ([]cobra.Completion, cobra.ShellCompDirective) {
	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err != nil {
		return nil, cobra.ShellCompDirectiveDefault
	}
	resp, err := cl.GetCPSubregions(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveDefault
	}
	return lo.Map(resp.CPSubregions, func(plan string, _ int) cobra.Completion { return cobra.Completion(plan) }), cobra.ShellCompDirectiveDefault
}

func autoCompleteVersion(cmd *cobra.Command, p *profile.Profile) ([]cobra.Completion, cobra.ShellCompDirective) {
	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err != nil {
		return nil, cobra.ShellCompDirectiveDefault
	}
	resp, err := cl.GetKubernetesVersions(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveDefault
	}
	return lo.Map(resp.Versions, func(v string, _ int) cobra.Completion { return cobra.Completion(v) }), cobra.ShellCompDirectiveDefault
}

func clusterArgToID(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	// cluster use should store the name, not the ID
	if cmd.Name() == "use" {
		return nil
	}
	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		debug.Println("no arg to replace")
		return nil
	}
	if _, err := uuid.Parse(args[0]); err == nil {
		debug.Println("arg is an uuid")
		return nil
	}
	project, _ := cmd.Flags().GetString("project")
	args[0], err = clusterNameToID(ctx, args[0], project, cl)
	return err
}

func projectArgToID(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	if cmd.Name() == "use" {
		return nil
	}

	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		debug.Println("no arg to replace")
		return nil
	}
	if _, err := uuid.Parse(args[0]); err == nil {
		debug.Println("arg is an uuid")
		return nil
	}
	args[0], err = projectNameToID(ctx, args[0], cl)
	return err
}

func flagNamesToID(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err != nil {
		return err
	}

	pf := cmd.Flags().Lookup("project")
	if pf == nil {
		debug.Println("no project flag to replace")
		return nil
	}
	pid, err := projectNameToID(ctx, pf.Value.String(), cl)
	if err != nil {
		return err
	}
	if pid != "" {
		_ = pf.Value.Set(pid)
		pf.Changed = true
	}
	cf := cmd.Flags().Lookup("cluster")
	if cf == nil {
		debug.Println("no cluster flag to replace")
		return nil
	}
	cid, err := clusterNameToID(ctx, cf.Value.String(), pid, cl)
	if err != nil {
		return err
	}
	if cid != "" {
		_ = cf.Value.Set(cid)
		cf.Changed = true
	}
	return nil
}

func projectNameToID(ctx context.Context, name string, cl *oks.Client) (string, error) {
	if name == "" {
		name = preferences.FromContext(ctx).Kube.DefaultProject
	}
	if name == "" {
		return "", nil
	}
	pjs, err := cl.ListProjects(ctx, &oks.ListProjectsParams{Name: &name})
	if err != nil {
		return "", err
	}
	switch len(pjs.Projects) {
	case 0:
		return "", fmt.Errorf("project %q not found", name)
	default:
		messages.Info("Resolving project name %q as ID %q", name, pjs.Projects[0].Id)
		return pjs.Projects[0].Id, nil
	}
}

func clusterNameToID(ctx context.Context, name, project string, cl *oks.Client) (string, error) {
	if name == "" {
		name = preferences.FromContext(ctx).Kube.DefaultCluster
	}
	if name == "" {
		return "", nil
	}
	var (
		cs  *oks.ClusterResponseList
		err error
	)
	if project != "" {
		var pid string
		if _, err := uuid.Parse(project); err == nil {
			pid = project
			debug.Println("project is an uuid")
		} else {
			pid, err = projectNameToID(ctx, project, cl)
			if err != nil {
				return "", err
			}
		}
		cs, err = cl.ListClustersByProjectID(ctx, &oks.ListClustersByProjectIDParams{Name: &name, ProjectId: &pid})
	} else {
		cs, err = cl.ListAllClusters(ctx, &oks.ListAllClustersParams{Name: &name})
	}
	if err != nil {
		return "", err
	}
	clusters := cs.Clusters
	switch len(clusters) {
	case 0:
		return "", fmt.Errorf("cluster %q not found", name)
	case 1:
		messages.Info("Resolving cluster name %q as ID %q", name, clusters[0].Id)
		return clusters[0].Id, nil
	default:
		return "", fmt.Errorf("multiple clusters found with the name %q", name)
	}
}

func useProject(cmd *cobra.Command, args []string) {
	var def string
	if len(args) > 0 {
		def = args[0]
	}
	prof, _ := cmd.Flags().GetString("profile")
	if prof == "" {
		prof = profile.DefaultProfile
	}
	// retro compatibility
	_ = preferences.SetGlobal(func(prefs *preferences.Preferences) { prefs.Kube.DefaultProject = "" })
	err := preferences.Set(prof, func(prefs *preferences.Preferences) { prefs.Kube.DefaultProject = def })
	if err != nil {
		messages.ExitErr(err)
	}
	if def == "" {
		messages.Success("The default project has been reset for profile %q", prof)
	} else {
		messages.Success("%q is now the default project for profile %q", def, prof)
	}
}

func useCluster(cmd *cobra.Command, args []string) {
	var def string
	if len(args) > 0 {
		def = args[0]
	}
	prof, _ := cmd.Flags().GetString("profile")
	if prof == "" {
		prof = profile.DefaultProfile
	}
	// retro compatibility
	err := preferences.Set(prof, func(prefs *preferences.Preferences) { prefs.Kube.DefaultCluster = def })
	if err != nil {
		messages.ExitErr(err)
	}
	if def == "" {
		messages.Success("The default cluster has been reset for profile %q", prof)
	} else {
		messages.Success("%q is now the default cluster for profile %q", def, prof)
	}
}
