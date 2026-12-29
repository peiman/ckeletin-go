package upgradecheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// The guard must distinguish reproducible output from edits to the same file.
// The working project may already be changing the next option.
func TestFrameworkLocalDiff_GeneratedConstants(t *testing.T) {
	if testing.Short() {
		t.Skip("requires local repositories")
	}
	upstream, dir := Setup(t, true)
	write := func(root, path, text string) {
		t.Helper()
		file := filepath.Join(root, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(text), 0o644))
	}
	const keys = ".ckeletin/pkg/config/keys_generated.go"
	const generator = ".ckeletin/scripts/generate-config-constants.go"
	for _, root := range []string{upstream, dir} {
		write(root, generator, `//go:build ignore

package main
import ("fmt"; "os")
func main() {
	region, err := os.ReadFile("region.txt")
	if err != nil { panic(err) }
	data := fmt.Sprintf("package config\nconst KeyRegion=%q\n", region)
	if err := os.WriteFile(os.Getenv("CKELETIN_CONSTANTS_OUT"), []byte(data), 0644); err != nil { panic(err) }
}
`)
		write(root, keys, "package config\n")
		advanceUpstreamVersion(t, root, "0.2.1")
	}
	advanceUpstreamVersion(t, upstream, "0.2.2")
	guard := func() (string, error) {
		cmd := exec.Command("bash", ".ckeletin/scripts/framework-local-diff.sh", "--mode", "compatibility")
		cmd.Dir, cmd.Env = dir, localDiffEnv()
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	commit := func() {
		runGit(t, dir, "add", keys)
		runGit(t, dir, "commit", "-m", "update constants")
	}
	write(dir, "region.txt", "north")
	write(dir, keys, "package config\n\nconst KeyRegion = \"north\"\n")
	runGit(t, dir, "add", "region.txt")
	commit()
	write(dir, "region.txt", "west")
	out, err := guard()
	require.NoError(t, err, out)
	write(dir, keys, "package config\n\nconst KeyRegion = \"west\"\n")
	out, err = guard()
	require.Error(t, err)
	require.Equal(t, "uncommitted", localDiffResult(t, out)["reason"])
	commit()
	out, err = guard()
	require.Error(t, err)
	require.Equal(t, "local_difference", localDiffResult(t, out)["reason"])
	require.Contains(t, out, "keys_generated.go")
}
