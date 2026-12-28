package upgradecheck

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gitPorcelain(t *testing.T, dir string) string {
	t.Helper()
	cmd := gitCmd(dir, "status", "--porcelain")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return string(out)
}

func localDiffResult(t *testing.T, out string) map[string]any {
	t.Helper()
	const prefix = "CKELETIN_UPDATE_RESULT="
	var raw string
	count := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, prefix) {
			raw = strings.TrimPrefix(line, prefix)
			count++
		}
	}
	require.Equal(t, 1, count, "expected one result line.\n%s", out)
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &got), raw)
	return got
}

// advanceUpstreamVersion commits a new framework version on upstream.
func advanceUpstreamVersion(t *testing.T, upstream, version string) {
	t.Helper()
	writeVersion(t, upstream, version)
	runGit(t, upstream, "add", "-A")
	runGit(t, upstream, "commit", "-m", "version "+version)
}

func TestFrameworkLocalDiff_ConsumerGate(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := Setup(t, true)
	advanceUpstreamVersion(t, upstream, "0.3.0")
	write := func(name, text string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
	}
	write("Taskfile.yml", `version: '3'
vars:
  BINARY_NAME: down
includes:
  ckeletin:
    taskfile: .ckeletin/Taskfile.yml
    vars:
      PREVIEW_TASK: check-contract
tasks:
  check-contract:
    cmds:
      - |
        grep -q '0.3.0' .ckeletin/VERSION || exit 2
        echo disposable > gate-output
        grep -q 'accept' policy || { echo "consumer veto"; exit 1; }
        echo "consumer accepted"
`)
	write("policy", "reject")
	before := gitPorcelain(t, dir)
	for _, action := range []string{"ckeletin:update:check-compatibility", "ckeletin:update"} {
		cmd := exec.Command("task", "--silent", action)
		cmd.Dir, cmd.Env = dir, localDiffEnv()
		out, err := cmd.CombinedOutput()
		require.Error(t, err, string(out))
		require.Contains(t, string(out), "consumer veto")
		if action == "ckeletin:update" {
			result := localDiffResult(t, string(out))
			assert.Equal(t, "consumer_gate", result["reason"])
			assert.Equal(t, false, result["kept"])
			require.Equal(t, false, result["committed"], "a project veto must not report a commit")
		}
		assert.Equal(t, before, gitPorcelain(t, dir))
		assert.NoFileExists(t, filepath.Join(dir, "gate-output"))
		version, err := os.ReadFile(filepath.Join(dir, ".ckeletin/VERSION"))
		require.NoError(t, err)
		assert.Equal(t, "0.2.0", strings.TrimSpace(string(version)))
	}
	write("policy", "accept")
	cmd := exec.Command("task", "--silent", "ckeletin:update:check-compatibility")
	cmd.Dir, cmd.Env = dir, localDiffEnv()
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Contains(t, string(out), "consumer accepted")
	assert.NoFileExists(t, filepath.Join(dir, "gate-output"))
}
