package conformance

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRenderingDependencies(t *testing.T) {
	deps := func(paths ...string) []string {
		t.Helper()
		args := []string{"list", "-tags=dev", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}"}
		cmd := exec.Command("go", append(args, paths...)...)
		cmd.Dir = conformanceRoot(t)
		result, err := cmd.Output()
		require.NoError(t, err, "listing %v", paths)
		return strings.Fields(string(result))
	}
	presentation := deps("./internal/ui", "./internal/check", "./internal/docs")
	require.NotContains(t, presentation, "github.com/spf13/cobra")
	for _, pkg := range presentation {
		require.False(t, strings.HasSuffix(pkg, "/.ckeletin/pkg/output"), pkg)
	}
	render := deps("./.ckeletin/pkg/render")
	require.Len(t, render, 1, "render must use only the standard library")
	require.Contains(t, presentation, render[0])
}
