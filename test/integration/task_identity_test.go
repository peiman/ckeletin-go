package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Exercise the framework's actual Task variable in an unpacked source tree.
func TestTaskVersionWithoutGit(t *testing.T) {
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("task not installed")
	}
	dir := t.TempDir()
	data, err := os.ReadFile(filepath.Join("..", "..", ".ckeletin", "Taskfile.yml"))
	require.NoError(t, err)
	probe := "\n  probe-version:\n    silent: true\n    cmds: ['echo {{.VERSION}}']\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Taskfile.yml"), append(data, probe...), 0o600))
	cmd := exec.Command("task", "probe-version")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	require.Equal(t, "unknown", strings.TrimSpace(string(out)))
}
