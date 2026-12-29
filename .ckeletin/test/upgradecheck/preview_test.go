package upgradecheck

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFrameworkLocalDiff_PreviewChanges(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := Setup(t, true)
	preview := func(action string) string {
		t.Helper()
		index := filepath.Join(dir, ".git", "index")
		before, err := os.ReadFile(index)
		require.NoError(t, err)
		cmd := exec.Command("task", "--silent", "ckeletin:update:"+action)
		cmd.Dir, cmd.Env = dir, localDiffEnv()
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		after, err := os.ReadFile(index)
		require.NoError(t, err)
		require.True(t, bytes.Equal(before, after), "preview changed the index")
		return string(out)
	}

	// A status check would normally refresh this index entry.
	name := filepath.Join(dir, ".ckeletin", "sample.go")
	info, err := os.Stat(name)
	require.NoError(t, err)
	stale := info.ModTime().Add(-time.Hour)
	require.NoError(t, os.Chtimes(name, stale, stale))

	// A derived name alone must never trigger an update recommendation.
	for _, action := range []string{"dry-run", "check-compatibility"} {
		out := preview(action)
		assert.NotContains(t, out, "Prepared changes:")
		assert.NotContains(t, out, "files changed")
		assert.NotContains(t, out, "to apply")
		assert.Contains(t, out, "No changes")
	}

	// A migration affects a supporting file only when the candidate is prepared.
	root := filepath.Join(upstream, ".ckeletin")
	script := filepath.Join(root, "scripts", "migrate-post-update.sh")
	require.NoError(t, os.WriteFile(script, []byte("echo '# prepared' >> .go-arch-lint.yml\necho 'ran migration'\n"), 0o644))
	require.NoError(t, os.Remove(filepath.Join(root, "note.md")))
	require.NoError(t, os.WriteFile(filepath.Join(root, "added.txt"), []byte("added\n"), 0o644))
	advanceUpstreamVersion(t, upstream, "0.3.0")
	dry := preview("dry-run")
	assert.Contains(t, dry, "Upstream changes")
	assert.Contains(t, dry, "4 files changed")
	assert.NotContains(t, dry, "sample.go")
	assert.NotContains(t, dry, "ran migration")
	out := preview("check-compatibility")
	// Git can mention unchanged files in CRLF warnings before the report.
	_, report, found := strings.Cut(out, "Prepared changes:")
	require.True(t, found, "%s", out)
	assert.Contains(t, report, "5 files changed")
	assert.Contains(t, report, ".go-arch-lint.yml")
	assert.Contains(t, report, "added.txt")
	assert.Contains(t, report, "note.md")
	assert.NotContains(t, report, "sample.go")
	data, err := os.ReadFile(filepath.Join(dir, ".go-arch-lint.yml"))
	require.NoError(t, err)
	assert.NotContains(t, string(data), "prepared")

	edit := filepath.Join(dir, ".ckeletin", "local.txt")
	require.NoError(t, os.WriteFile(edit, []byte("my edit\n"), 0o644))
	for _, reason := range []string{"uncommitted", "local_difference"} {
		if reason == "local_difference" {
			runGit(t, dir, "add", ".ckeletin/local.txt")
			runGit(t, dir, "commit", "-m", "customize framework")
		}
		out := preview("dry-run")
		assert.Contains(t, out, "would stop ("+reason+")")
		assert.Contains(t, out, "local.txt")
		assert.Contains(t, out, "added.txt")
		assert.NotContains(t, out, "to apply")
	}
}
