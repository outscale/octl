package cmd

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/outscale/octl/pkg/debug"
	"github.com/outscale/octl/pkg/flags"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/runner"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/services/oks/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/spf13/cobra"
	"k8s.io/client-go/tools/clientcmd"
	kubecmd "k8s.io/kubectl/pkg/cmd"
)

var kubectlCmd = &cobra.Command{
	Use:   "kubectl [octl_flags] -- kubectl_args [kubectl_flags]",
	Short: "Launch kubectl commands on a cluster",
	Long: `Launch kubectl commands on a cluster.
Example: octl kube kubectl --cluster cluster_name -- get pods -o wide`,
	Run: runner.WithMultipleProfiles(kubectl),
}

func kubectl(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	cl, err := oks.NewClient(p, sdk.SDKOptions(cmd)...)
	if err != nil {
		return err
	}
	cluster, _ := cmd.Flags().GetString("cluster")
	kubeconfig, err := getKubeconfig(ctx, cluster, cl)
	if err != nil {
		return err
	}
	newArgs := make([]string, 1, len(args)+3)
	newArgs[0] = "kubectl"
	newArgs = append(newArgs, "--kubeconfig", kubeconfig)
	newArgs = append(newArgs, args...)
	os.Args = newArgs
	debug.Println("new args", newArgs)
	kubectlCmd := kubecmd.NewDefaultKubectlCommand()
	return kubectlCmd.ExecuteContext(ctx)
}

func getKubeconfig(ctx context.Context, cluster string, cl *oks.Client) (string, error) {
	filename, err := kubeconfigPath(cluster)
	if err != nil {
		return "", err
	}
	debug.Println("kubeconfig path", filename)
	if _, err := os.Stat(filename); errors.Is(err, fs.ErrNotExist) {
		debug.Println("no kubeconfig; refreshing")
		err = refreshKubeconfig(ctx, cluster, filename, cl)
		if err != nil {
			return "", err
		}
		return filename, nil
	}
	config, err := clientcmd.LoadFromFile(filename)
	if err != nil {
		return "", err
	}
	for _, user := range config.AuthInfos {
		b, _ := pem.Decode([]byte(user.ClientCertificateData))
		if b == nil {
			return "", errors.New("invalid kubeconfig certificate")
		}
		var decoded *x509.Certificate
		decoded, err = x509.ParseCertificate(b.Bytes)
		if decoded != nil {
			debug.Println("kubeconfig valid until", decoded.NotAfter)
		}
		if err == nil && time.Since(decoded.NotAfter) > 0 {
			debug.Println("expired kubeconfig certificate; refreshing")
			err = refreshKubeconfig(ctx, cluster, filename, cl)
		}
		if err != nil {
			return "", err
		}
		break
	}
	return filename, nil
}

func kubeconfigPath(id string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("get cache dir: %w", err)
	}
	path := filepath.Join(dir, "octl", "kube", "kubeconfig")
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		err = os.MkdirAll(path, 0o700)
		if err != nil {
			return "", fmt.Errorf("config dir: %w", err)
		}
	}
	return filepath.Join(path, id+".kubeconfig"), nil
}

func refreshKubeconfig(ctx context.Context, id, path string, cl *oks.Client) error {
	messages.Info("Refreshing kubeconfig")
	res, err := cl.GetKubeconfig(ctx, id, &oks.GetKubeconfigParams{})
	if err != nil {
		return fmt.Errorf("fetch Kubeconfig: %w", err)
	}
	return os.WriteFile(path, []byte(res.Cluster.Data.Kubeconfig), 0o600)
}

func init() {
	oksCmd.AddCommand(kubectlCmd)
	kubectlCmd.Flags().String("cluster", "", "Name or ID of cluster")
	_ = kubectlCmd.MarkFlagRequired("cluster")
	kubectlCmd.Flags().String("project", "", "Name or ID of project")
	_ = flags.MarkAsNoForward(kubectlCmd.Flags(), "project")
}
