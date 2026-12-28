package configgen

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommandRequiresPresentProjectSources(t *testing.T) {
	t.Chdir(t.TempDir())
	const registration = ".ckeletin/scripts/configgen/project.go"
	require.NotContains(t, Command("constants.go").Args, registration)

	// Even an empty directory must surface the Go import diagnostic.
	require.NoError(t, os.MkdirAll("internal/config/commands", 0o750))
	require.Contains(t, Command("constants.go").Args, registration)
	require.Contains(t, Command("schema.go").Args, registration)
}
