package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Exercise the AGENTS.md bootstrap with no development tools on PATH.
// Record installation requests without installing anything on this machine.
func TestGuideInstallsTestTools(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell bootstrap")
	}
	dir := t.TempDir()
	capture := filepath.Join(dir, "calls")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go"), []byte(`#!/bin/sh
if [ "$1" = env ]; then echo "$HOME/bin"; exit 0; fi
echo "$@" >> "$CALLS"
`), 0700))

	cmd := exec.Command("bash", "../../.ckeletin/scripts/install_tools.sh")
	cmd.Env = []string{"HOME=" + dir, "PATH=" + dir + ":/usr/bin:/bin", "CALLS=" + capture}
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, string(output))
	data, err := os.ReadFile(capture)
	require.NoError(t, err)
	calls := string(data)
	for _, tool := range []string{"gotest.tools/gotestsum", "github.com/wadey/gocovmerge"} {
		require.Contains(t, calls, "install "+tool+"@")
	}
	for _, call := range strings.Split(strings.TrimSpace(calls), "\n") {
		require.Regexp(t, `^install [^ ]+@(latest|v[0-9][a-zA-Z0-9.+-]*)$`, call)
	}
}
