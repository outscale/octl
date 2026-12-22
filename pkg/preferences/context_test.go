package preferences_test

import (
	"testing"

	"github.com/outscale/octl/pkg/preferences"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/stretchr/testify/assert"
)

func TestContext(t *testing.T) {
	p := &profile.Profile{Name: "TestContext"}
	_ = preferences.Set(p.Name, func(prefs *preferences.Preferences) {
		prefs.Kube.DefaultCluster = "TestContext"
	})
	ctx := preferences.ContextFromProfile(t.Context(), p)
	prefs := preferences.FromContext(ctx)
	assert.Equal(t, "TestContext", prefs.Kube.DefaultCluster)
}
