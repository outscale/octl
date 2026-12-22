package runner_test

import (
	"testing"

	"github.com/outscale/octl/pkg/runner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateArgs(t *testing.T) {
	t.Run("args are templated", func(t *testing.T) {
		stdin := `{"foo":"bar"}`
		runner.InjectStdin([]byte(stdin))
		args, err := runner.TemplateArgs([]string{"{{.foo}}"})
		require.NoError(t, err)
		assert.Equal(t, []string{"bar"}, args)
	})
	t.Run("missing vars report an error", func(t *testing.T) {
		runner.InjectStdin(nil)
		_, err := runner.TemplateArgs([]string{"{{.foo}}"})
		require.Error(t, err)
	})
	t.Run("no templating", func(t *testing.T) {
		runner.InjectStdin(nil)
		args, err := runner.TemplateArgs([]string{"foo"})
		require.NoError(t, err)
		assert.Equal(t, []string{"foo"}, args)
	})
}
