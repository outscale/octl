package cmd

import (
	"context"

	"github.com/outscale/goutils/oks/clientset"
	commandbuilder "github.com/outscale/octl/pkg/builder/command"
	"github.com/outscale/octl/pkg/config"
	"github.com/outscale/octl/pkg/flags"
	"github.com/outscale/octl/pkg/runner"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/services/oks/v3"
	"github.com/outscale/osc-sdk-go/services/osc/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
	"k8s.io/client-go/tools/clientcmd"
)

func buildKubeAPI[Client any](provider string, cmd, parent *cobra.Command, getclient func(client *clientset.Clientset) Client) {
	parent.AddCommand(cmd)
	b := commandbuilder.NewBuilder(provider, "https://docs.outscale.com/api.html")
	b.Build(cmd, runKubeAPI(func(ctx context.Context, cmd *cobra.Command, args []string, client *clientset.Clientset) error {
		return runner.Run[Client, *osc.ErrorResponse](ctx, cmd, args, getclient(client), config.For(provider))
	}))
	// Add --cluster flag to api commands (no --project as there is no name to id conversion here)
	apiCmd, _ := lo.Find(cmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "api" })
	apiCmd.PersistentFlags().String("cluster", "", "[REQUIRED] ID of cluster")
	_ = apiCmd.MarkPersistentFlagRequired("cluster")
	// Add --cluster and --project to high level commands
	for _, child := range cmd.Commands() {
		if child.Name() != "api" {
			child.Flags().String("cluster", "", "[REQUIRED] Name or ID of cluster")
			child.Flags().String("project", "", "Name or ID of project")
			_ = child.MarkFlagRequired("cluster")
			_ = flags.MarkAsNoForward(child.Flags(), "project")
		}
	}
}

func runKubeAPI(fn func(ctx context.Context, cmd *cobra.Command, args []string, client *clientset.Clientset) error) runner.CobraRunFunc {
	return func(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
		cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
		if err != nil {
			return err
		}
		cluster, _ := cmd.Flags().GetString("cluster")
		kubeconfig, err := getKubeconfig(ctx, cluster, cl)
		if err != nil {
			return err
		}

		cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return err
		}
		client, err := clientset.NewForConfig(cfg)
		if err != nil {
			return err
		}

		return fn(ctx, cmd, args, client)
	}
}
