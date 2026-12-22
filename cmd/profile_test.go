/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func configFilePath(t *testing.T, suffix string) string {
	t.Helper()
	return filepath.Join(t.TempDir(), suffix)
}

func configFile(t *testing.T, path string) *profile.ConfigFile {
	t.Helper()
	cf, err := profile.LoadConfigFile(profile.Options{FilePath: &path})
	if errors.Is(err, fs.ErrNotExist) {
		return &profile.ConfigFile{FilePath: &path}
	}
	require.NoError(t, err)
	return cf
}

func TestProfileAdd(t *testing.T) {
	t.Run("A profile can be added to a new file", func(t *testing.T) {
		path := configFilePath(t, "add.json")
		_ = run(t, []string{"profile", "add", "add", "--ak", "foo", "--sk", "bar", "--config", path}, nil)

		cf := configFile(t, path)
		p, err := cf.Profile("add")
		require.NoError(t, err)
		assert.Equal(t, "foo", p.AccessKey)
		assert.Equal(t, "bar", p.SecretKey)
	})
	t.Run("A profile can be added to an existing file", func(t *testing.T) {
		path := configFilePath(t, "add.json")
		cf := configFile(t, path)
		err := cf.AddProfile(profile.Profile{Name: "foo"})
		require.NoError(t, err)
		err = cf.Save()
		require.NoError(t, err)
		_ = run(t, []string{"profile", "add", "add", "--ak", "foo", "--sk", "bar", "--config", path}, nil)

		cf = configFile(t, path)
		l, err := cf.ListProfiles()
		require.NoError(t, err)
		require.Len(t, l, 2)
		p, err := cf.Profile("add")
		require.NoError(t, err)
		assert.Equal(t, "foo", p.AccessKey)
		assert.Equal(t, "bar", p.SecretKey)
	})
}

func TestProfileDelete(t *testing.T) {
	t.Run("A profile can be removed", func(t *testing.T) {
		path := configFilePath(t, "delete.json")
		cf := configFile(t, path)
		err := cf.AddProfile(profile.Profile{Name: "foo"})
		require.NoError(t, err)
		err = cf.Save()
		require.NoError(t, err)
		_ = run(t, []string{"profile", "delete", "foo", "--config", path}, nil)

		cf = configFile(t, path)
		l, err := cf.ListProfiles()
		require.NoError(t, err)
		require.Empty(t, l)
	})
}

func TestProfileList(t *testing.T) {
	t.Run("Profiles can be listed", func(t *testing.T) {
		path := configFilePath(t, "list.json")
		cf := configFile(t, path)
		err := cf.AddProfile(profile.Profile{Name: "foo", Default: true})
		require.NoError(t, err)
		err = cf.AddProfile(profile.Profile{Name: "bar"})
		require.NoError(t, err)
		err = cf.Save()
		require.NoError(t, err)
		var lst []any
		runJSON(t, []string{"profile", "list", "--config", path, "-o", "json"}, nil, &lst)
		require.Len(t, lst, 2)
		assert.Equal(t, "bar", lst[0].(map[string]any)["name"])
		assert.Empty(t, lst[0].(map[string]any)["default"])
		assert.Equal(t, "foo", lst[1].(map[string]any)["name"])
		assert.Equal(t, true, lst[1].(map[string]any)["default"])
	})
	t.Run("Profiles can be listed, even if no default profile is configured", func(t *testing.T) {
		path := configFilePath(t, "list.json")
		cf := configFile(t, path)
		err := cf.AddProfile(profile.Profile{Name: "foo"})
		require.NoError(t, err)
		err = cf.AddProfile(profile.Profile{Name: "bar"})
		require.NoError(t, err)
		err = cf.Save()
		require.NoError(t, err)
		var lst []any
		runJSON(t, []string{"profile", "list", "--config", path, "-o", "json"}, nil, &lst)
		require.Len(t, lst, 2)
	})
	t.Run("Table output works", func(t *testing.T) {
		path := configFilePath(t, "list.json")
		cf := configFile(t, path)
		err := cf.AddProfile(profile.Profile{Name: "foo", Region: "foo", Default: true})
		require.NoError(t, err)
		err = cf.AddProfile(profile.Profile{Name: "bar", Region: "bar"})
		require.NoError(t, err)
		err = cf.Save()
		require.NoError(t, err)
		res := run(t, []string{"profile", "list", "--config", path}, nil)
		assert.Equal(t, `┌──────┬────────┬─────────┐
│ Name │ Region │ Default │
├──────┼────────┼─────────┤
│ bar  │ bar    │         │
│ foo  │ foo    │ true    │
└──────┴────────┴─────────┘
`, string(res))
	})
}

func TestMultiprofile(t *testing.T) {
	path := configFilePath(t, "multi.json")
	cf := configFile(t, path)
	err := cf.AddProfile(profile.Profile{Name: "foo", AccessKey: "foo", SecretKey: "foo"})
	require.NoError(t, err)
	err = cf.AddProfile(profile.Profile{Name: "bar", AccessKey: "bar", SecretKey: "bar"})
	require.NoError(t, err)
	err = cf.Save()
	require.NoError(t, err)

	t.Run("Multiple profiles can be queried by name", func(t *testing.T) {
		buf := run(t, []string{"profile", "current", "--config", path, "-o", "yaml", "--profile", "foo,bar"}, nil)
		assert.Equal(t, `access_key: foo
endpoints:
  api: https://api.eu-west-2.outscale.com/api/v1
  direct_link: https://directlink.eu-west-2.outscale.com
  eim: https://eim.eu-west-2.outscale.com
  fcu: https://fcu.eu-west-2.outscale.com
  lbu: https://lbu.eu-west-2.outscale.com
  oks: https://api.eu-west-2.oks.outscale.com/api/v2
  oos: https://oos.eu-west-2.outscale.com
name: foo
protocol: https
region: eu-west-2
secret_key: '[REDACTED]'
tls_skip_verify: false

access_key: bar
endpoints:
  api: https://api.eu-west-2.outscale.com/api/v1
  direct_link: https://directlink.eu-west-2.outscale.com
  eim: https://eim.eu-west-2.outscale.com
  fcu: https://fcu.eu-west-2.outscale.com
  lbu: https://lbu.eu-west-2.outscale.com
  oks: https://api.eu-west-2.oks.outscale.com/api/v2
  oos: https://oos.eu-west-2.outscale.com
name: bar
protocol: https
region: eu-west-2
secret_key: '[REDACTED]'
tls_skip_verify: false

`, string(buf))
	})
	t.Run("Multiple profiles can be queried with -A", func(t *testing.T) {
		buf := run(t, []string{"profile", "current", "--config", path, "-o", "yaml", "-A"}, nil)
		assert.Equal(t, `access_key: bar
endpoints:
  api: https://api.eu-west-2.outscale.com/api/v1
  direct_link: https://directlink.eu-west-2.outscale.com
  eim: https://eim.eu-west-2.outscale.com
  fcu: https://fcu.eu-west-2.outscale.com
  lbu: https://lbu.eu-west-2.outscale.com
  oks: https://api.eu-west-2.oks.outscale.com/api/v2
  oos: https://oos.eu-west-2.outscale.com
name: bar
protocol: https
region: eu-west-2
secret_key: '[REDACTED]'
tls_skip_verify: false

access_key: foo
endpoints:
  api: https://api.eu-west-2.outscale.com/api/v1
  direct_link: https://directlink.eu-west-2.outscale.com
  eim: https://eim.eu-west-2.outscale.com
  fcu: https://fcu.eu-west-2.outscale.com
  lbu: https://lbu.eu-west-2.outscale.com
  oks: https://api.eu-west-2.oks.outscale.com/api/v2
  oos: https://oos.eu-west-2.outscale.com
name: foo
protocol: https
region: eu-west-2
secret_key: '[REDACTED]'
tls_skip_verify: false

`, string(buf))
	})
}

func TestProfileSetDefault(t *testing.T) {
	t.Run("The default can be changed", func(t *testing.T) {
		path := configFilePath(t, "default.json")
		cf := configFile(t, path)
		err := cf.AddProfile(profile.Profile{Name: "foo", Default: true})
		require.NoError(t, err)
		err = cf.AddProfile(profile.Profile{Name: "bar"})
		require.NoError(t, err)
		err = cf.Save()
		require.NoError(t, err)
		_ = run(t, []string{"profile", "use", "bar", "--config", path}, nil)
		var lst []any
		runJSON(t, []string{"profile", "list", "--config", path, "-o", "json"}, nil, &lst)
		require.Len(t, lst, 2)
		assert.Equal(t, "bar", lst[0].(map[string]any)["name"])
		assert.Equal(t, true, lst[0].(map[string]any)["default"])
		assert.Equal(t, "foo", lst[1].(map[string]any)["name"])
		assert.Empty(t, lst[1].(map[string]any)["default"])
	})
}

func TestProfilePriority(t *testing.T) {
	_, _ = try(t.Context(), []string{"profile", "del", "test_priority"}, nil)
	_ = run(t, []string{"profile", "add", "test_priority", "--ak", "profile_ak", "--sk", "profile_sk", "--region", "profile_region", "--default"}, nil)
	defer func() {
		_ = run(t, []string{"profile", "del", "test_priority"}, nil)
	}()
	t.Setenv("OSC_ACCESS_KEY", "env_ak")
	t.Setenv("OSC_SECRET_KEY", "env_sk")
	t.Setenv("OSC_REGION", "env_region")
	cfg, err := profile.DefaultConfigPath()
	require.NoError(t, err)
	t.Run("By default, the env is loaded", func(t *testing.T) {
		var p profile.Profile
		runJSON(t, []string{"profile", "current", "-o", "json"}, nil, &p)
		assert.Equal(t, "env_ak", p.AccessKey)
		assert.Equal(t, "en...sk", p.SecretKey)
		assert.Equal(t, "env_region", p.Region)
	})
	t.Run("If --profile is set, profile is loaded", func(t *testing.T) {
		var p profile.Profile
		runJSON(t, []string{"profile", "current", "-o", "json", "--profile", "test_priority"}, nil, &p)
		assert.Equal(t, "profile_ak", p.AccessKey)
		assert.Equal(t, "pr...sk", p.SecretKey)
		assert.Equal(t, "profile_region", p.Region)
	})
	t.Run("If --config is set, profile is loaded", func(t *testing.T) {
		var p profile.Profile
		runJSON(t, []string{"profile", "current", "-o", "json", "--config", cfg}, nil, &p)
		assert.Equal(t, "profile_ak", p.AccessKey)
		assert.Equal(t, "pr...sk", p.SecretKey)
		assert.Equal(t, "profile_region", p.Region)
	})
	t.Run("If --config and --profile are set, profile is loaded", func(t *testing.T) {
		var p profile.Profile
		runJSON(t, []string{"profile", "current", "-o", "json", "--profile", "test_priority", "--config", cfg}, nil, &p)
		assert.Equal(t, "profile_ak", p.AccessKey)
		assert.Equal(t, "pr...sk", p.SecretKey)
		assert.Equal(t, "profile_region", p.Region)
	})
	t.Run("An alternate config file can be used", func(t *testing.T) {
		path := configFilePath(t, "priority.json")
		cf := configFile(t, path)
		err := cf.AddProfile(profile.Profile{
			Name:      "foo",
			AccessKey: "priority_ak",
			SecretKey: "priority_sk",
			Region:    "priority_region",
			Default:   true,
		})
		require.NoError(t, err)
		err = cf.Save()
		require.NoError(t, err)
		var p profile.Profile
		runJSON(t, []string{"profile", "current", "-o", "json", "--config", path}, nil, &p)
		assert.Equal(t, "priority_ak", p.AccessKey)
		assert.Equal(t, "pr...sk", p.SecretKey)
		assert.Equal(t, "priority_region", p.Region)
	})
}
