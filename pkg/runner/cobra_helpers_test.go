package runner_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/outscale/octl/pkg/runner"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func configFile(t *testing.T, suffix string) *profile.ConfigFile {
	t.Helper()
	path := filepath.Join(t.TempDir(), suffix)
	cf := &profile.ConfigFile{
		FilePath: &path,
	}
	_ = cf.AddProfile(profile.Profile{Name: "foo"})
	_ = cf.AddProfile(profile.Profile{Name: "bar"})
	err := cf.Save()
	require.NoError(t, err)
	return cf
}

func command(t *testing.T, cf *profile.ConfigFile) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.Flags().String("config", *cf.FilePath, "")
	cmd.Flags().StringSlice("profile", nil, "")
	cmd.SetContext(t.Context())
	return cmd
}

func TestWithSingleProfile(t *testing.T) {
	t.Run("A profile can be set", func(t *testing.T) {
		cf := configFile(t, "single_set.json")
		cmd := command(t, cf)
		err := cmd.Flags().Set("profile", "foo")
		require.NoError(t, err)
		runner.WithSingleProfile(func(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
			assert.Equal(t, "foo", p.Name)
			return nil
		})(cmd, nil)
	})
}

func TestWithMultipleProfiles(t *testing.T) {
	t.Run("A profile can be set", func(t *testing.T) {
		cf := configFile(t, "single_set.json")
		cmd := command(t, cf)
		err := cmd.Flags().Set("profile", "foo,bar")
		require.NoError(t, err)
		var called []string
		runner.WithMultipleProfiles(func(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
			called = append(called, p.Name)
			return nil
		})(cmd, nil)
		assert.Equal(t, []string{"foo", "bar"}, called)
	})
}
