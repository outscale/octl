package preferences_test

import (
	"testing"

	"github.com/outscale/octl/pkg/preferences"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreferences(t *testing.T) {
	fooName := "TestPreferences_foo"
	barName := "TestPreferences_bar"
	bazName := "TestPreferences_baz"
	setPref := func(name string) func(*preferences.Preferences) {
		return func(p *preferences.Preferences) {
			p.Kube.DefaultCluster = name
		}
	}
	_ = preferences.Set(fooName, setPref(fooName))
	_ = preferences.Set(barName, setPref(barName))
	t.Run("Preferences can be defined for a profile", func(t *testing.T) {
		prefs, err := preferences.Get(fooName)
		require.NoError(t, err)
		assert.Equal(t, fooName, prefs.Kube.DefaultCluster)
	})
	t.Run("When no preferences are defined, nothing is returned", func(t *testing.T) {
		prefs, err := preferences.Get(bazName)
		require.NoError(t, err)
		assert.Empty(t, prefs.Kube.DefaultCluster)
	})
}
