package integration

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

// frameworkNames builds the upstream identity from parts. A contiguous literal
// in this file would be rewritten when a derived project copies the fixture.
func frameworkNames() (module, name, envPrefix string) {
	name = "ckeletin" + "-go"
	module = "github.com/peiman/" + name
	envPrefix = "CKELETIN" + "_GO"
	return module, name, envPrefix
}

func localDiffRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	return root
}

func localDiffEnv() []string {
	var env []string
	for _, kv := range hermeticGitEnv() {
		if strings.HasPrefix(kv, "GOWORK=") {
			continue
		}
		env = append(env, kv)
	}
	return env
}

func copyRewriters(t *testing.T, ckeletinDir string) {
	t.Helper()
	src := filepath.Join(localDiffRoot(t), ".ckeletin", "scripts")
	dst := filepath.Join(ckeletinDir, "scripts", "rewrite-imports")
	require.NoError(t, os.MkdirAll(dst, 0o755))
	for _, name := range []string{"main.go", "main_test.go"} {
		body, err := os.ReadFile(filepath.Join(src, "rewrite-imports", name))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dst, name), body, 0o644))
	}
	body, err := os.ReadFile(filepath.Join(src, "rewrite-derived-names.sh"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(
		filepath.Join(ckeletinDir, "scripts", "rewrite-derived-names.sh"), body, 0o755))
}

func applyDerivedRewrites(t *testing.T, dir, oldModule, newModule, oldName, newName string) {
	t.Helper()
	cmd := exec.Command("go", "run", "./.ckeletin/scripts/rewrite-imports/",
		"-old", oldModule, "-new", newModule, "-dir", ".ckeletin")
	cmd.Dir = dir
	cmd.Env = localDiffEnv()
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "rewrite-imports failed.\n%s", out)

	cmd = exec.Command("bash", "./.ckeletin/scripts/rewrite-derived-names.sh",
		oldModule, newModule, oldName, newName, ".ckeletin")
	cmd.Dir = dir
	cmd.Env = localDiffEnv()
	out, err = cmd.CombinedOutput()
	require.NoError(t, err, "rewrite-derived-names failed.\n%s", out)
}

// setupDerived builds an upstream framework tree and a derived clone whose
// .ckeletin/ differs only by the module path and binary name the update rewrites.
func setupDerived(t *testing.T) (upstream, downstream string) {
	t.Helper()
	return setupFrameworkFixture(t, false)
}

func setupFrameworkFixture(t *testing.T, tasks bool) (upstream, downstream string) {
	t.Helper()
	module, name, envPrefix := frameworkNames()
	derivedModule := "github.com/test/down"
	derivedName := "down"

	upstream = t.TempDir()
	downstream = t.TempDir()

	nudgeRunGit(t, upstream, "init", "-b", "main")
	nudgeRunGit(t, upstream, "config", "user.email", "test@ckeletin-go.example")
	nudgeRunGit(t, upstream, "config", "user.name", "Test User")

	ckeletin := filepath.Join(upstream, ".ckeletin")
	writeVersion(t, upstream, "0.2.0")
	require.NoError(t, os.WriteFile(filepath.Join(ckeletin, "note.md"), []byte(
		"module "+module+"\nbinary "+name+"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(ckeletin, "sample.go"), []byte(
		"package sample\n\n"+
			"import \""+module+"/.ckeletin/pkg/config\"\n\n"+
			"// binary "+name+"\n"+
			"const Name = \""+name+"\"\n"+
			"const Env = \""+envPrefix+"\"\n"), 0o644))
	copyRewriters(t, ckeletin)
	if tasks {
		// A self-contained framework for the real update task. The upstream
		// rewriter tests depend on packages absent from this tiny module.
		require.NoError(t, os.Remove(filepath.Join(ckeletin, "scripts", "rewrite-imports", "main_test.go")))
		require.NoError(t, os.MkdirAll(filepath.Join(ckeletin, "pkg"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(ckeletin, "pkg", "example.go"), []byte("package example\n"), 0o644))
	}
	if tasks {
		require.NoError(t, os.MkdirAll(filepath.Join(ckeletin, "scripts", "lib"), 0o755))
		for _, name := range []string{"Taskfile.yml", "scripts/lib/extract-archive.sh", "scripts/preview-gate.sh", "scripts/prepare-update.sh", "scripts/framework-local-diff.sh", "scripts/migrate-post-update.sh"} {
			b, err := os.ReadFile(filepath.Join(localDiffRoot(t), ".ckeletin", name))
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(ckeletin, name), b, 0o644))
		}
	}

	require.NoError(t, os.WriteFile(filepath.Join(upstream, "go.mod"), []byte(
		"module "+module+"\n\ngo 1.26.9\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(upstream, "Taskfile.yml"), []byte(
		"version: '3'\n\nvars:\n  BINARY_NAME: "+name+"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(upstream, ".gitignore"), []byte(
		".ckeletin/cache/\n.DS_Store\n"), 0o644))
	nudgeRunGit(t, upstream, "add", "-A")
	nudgeRunGit(t, upstream, "commit", "-m", "framework 0.2.0")

	clone := gitCmd(filepath.Dir(downstream), "clone", "--quiet", upstream, downstream)
	out, err := clone.CombinedOutput()
	require.NoError(t, err, "git clone failed.\n%s", out)
	nudgeRunGit(t, downstream, "config", "user.email", "test@ckeletin-go.example")
	nudgeRunGit(t, downstream, "config", "user.name", "Test User")
	nudgeRunGit(t, downstream, "remote", "rename", "origin", "ckeletin-upstream")

	require.NoError(t, os.WriteFile(filepath.Join(downstream, "go.mod"), []byte(
		"module "+derivedModule+"\n\ngo 1.26.9\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(downstream, "Taskfile.yml"), []byte(
		"version: '3'\n\nvars:\n  BINARY_NAME: "+derivedName+"\n"), 0o644))
	applyDerivedRewrites(t, downstream, module, derivedModule, name, derivedName)
	if tasks {
		for file, body := range map[string]string{
			"Taskfile.yml":      "version: '3'\nvars:\n  BINARY_NAME: down\nincludes:\n  ckeletin: .ckeletin/Taskfile.yml\n",
			"main.go":           "package main\nfunc main(){}\n",
			".go-arch-lint.yml": "version: 3\n",
			"go.sum":            "",
		} {
			require.NoError(t, os.WriteFile(filepath.Join(downstream, file), []byte(body), 0o644))
		}
	}
	nudgeRunGit(t, downstream, "add", "-A")
	nudgeRunGit(t, downstream, "commit", "-m", "derived names")
	return upstream, downstream
}

func runLocalDiff(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	script := filepath.Join(localDiffRoot(t), ".ckeletin", "scripts", "framework-local-diff.sh")
	require.FileExists(t, script)
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = localDiffEnv()
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	require.NoError(t, err, "local-diff guard errored.\n%s", out)
	return string(out), 0
}

func gitPorcelain(t *testing.T, dir string) string {
	t.Helper()
	cmd := gitCmd(dir, "status", "--porcelain")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return string(out)
}

func gitHead(t *testing.T, dir string) string {
	t.Helper()
	cmd := gitCmd(dir, "rev-parse", "HEAD")
	out, err := cmd.Output()
	require.NoError(t, err, string(out))
	return strings.TrimSpace(string(out))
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

func assertStopped(t *testing.T, got map[string]any, reason, from string) {
	t.Helper()
	assert.Equal(t, "stopped", got["status"])
	assert.Equal(t, reason, got["reason"])
	assert.Equal(t, from, got["from"])
	assert.Nil(t, got["to"])
	assert.Equal(t, false, got["committed"])
	assert.Equal(t, false, got["discarded"])
	assert.Equal(t, false, got["kept"])
}

// Exercise the real update guard. Only the archive stream is varied. A
// successful extraction alone cannot prove that the writer succeeded.
func TestFrameworkLocalDiff_ArchiveStream(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	_, dir := setupFrameworkFixture(t, true)
	head := gitHead(t, dir)
	hook := filepath.Join(t.TempDir(), "stream.sh")
	// Extra zero blocks are legal tar padding. Exceed the pipe capacity
	// so an extractor that stops at the end marker leaves a blocked writer.
	require.NoError(t, os.WriteFile(hook, []byte(`
git() {
    if [[ $1 != archive ]]; then command git "$@"; return; fi
    command git "$@" || return
    case "$STREAM_CASE" in
        padding) dd if=/dev/zero bs=65536 count=64 2>/dev/null ;;
        upstream) return 42 ;;
        local) if [[ $2 == HEAD ]]; then return 141; fi ;;
    esac
}
if [[ $STREAM_CASE == extraction ]]; then
    tar() { cat >/dev/null; return 43; }
fi
`), 0o600))
	for _, tc := range []struct{ name, diagnostic string }{
		{"padding", ""},
		{"upstream", "producer=42 reader=0"},
		{"local", "producer=141 reader=0"},
		{"extraction", "producer=0 reader=43"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--silent", "ckeletin:update"}
			if tc.name == "padding" {
				args[1] += ":dry-run"
			}
			cmd := exec.Command("task", args...)
			cmd.Dir = dir
			cmd.Env = append(localDiffEnv(), "BASH_ENV="+hook, "STREAM_CASE="+tc.name)
			out, err := cmd.CombinedOutput()
			if tc.diagnostic == "" {
				require.NoError(t, err, "%s", out)
			} else {
				require.Error(t, err, "%s", out)
				assert.Contains(t, string(out), tc.diagnostic)
				assertStopped(t, localDiffResult(t, string(out)), "archive_failed", "0.2.0")
			}
			assert.Equal(t, head, gitHead(t, dir))
			assert.Empty(t, gitPorcelain(t, dir))
		})
	}
}

func TestFrameworkLocalDiff_StoppedUpdateReportsVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	_, dir := setupFrameworkFixture(t, true)
	for _, reason := range []string{"unknown_ref", "local_project_changes"} {
		args := []string{"--silent", "ckeletin:update"}
		if reason == "unknown_ref" {
			args = append(args, "version=missing-ref")
		} else {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "go.sum"), []byte("local\n"), 0o644))
		}
		cmd := exec.Command("task", args...)
		cmd.Dir, cmd.Env = dir, localDiffEnv()
		out, err := cmd.CombinedOutput()
		require.Error(t, err, string(out))
		assertStopped(t, localDiffResult(t, string(out)), reason, "0.2.0")
	}
}

func TestFrameworkLocalDiff_UncommittedStops(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	note := filepath.Join(downstream, ".ckeletin", "note.md")
	require.NoError(t, os.WriteFile(note, []byte("LOCALEDIT\n"), 0o644))
	extra := filepath.Join(downstream, ".ckeletin", "extra.txt")
	require.NoError(t, os.WriteFile(extra, []byte("untracked\n"), 0o644))

	head := gitHead(t, downstream)
	before := gitPorcelain(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "update")
	assert.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "uncommitted", "0.2.0")
	assert.Contains(t, out, "note.md")
	assert.Contains(t, out, "extra.txt")
	assert.Contains(t, out, "LOCALEDIT")
	assert.Equal(t, head, gitHead(t, downstream))
	assert.Equal(t, before, gitPorcelain(t, downstream))
}

func TestFrameworkLocalDiff_UncommittedStopsEvenWhenDiscard(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	extra := filepath.Join(downstream, ".ckeletin", "extra.txt")
	require.NoError(t, os.WriteFile(extra, []byte("untracked\n"), 0o644))

	before := gitPorcelain(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "update", "--discard", "1")
	assert.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "uncommitted", "0.2.0")
	assert.NotContains(t, out, "Discarding local framework changes")
	assert.Equal(t, before, gitPorcelain(t, downstream))
	assert.FileExists(t, extra)
}

func TestFrameworkLocalDiff_CommittedExtraFileStops(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	extra := filepath.Join(downstream, ".ckeletin", "extra.txt")
	require.NoError(t, os.WriteFile(extra, []byte("local\n"), 0o644))
	nudgeRunGit(t, downstream, "add", "-A")
	nudgeRunGit(t, downstream, "commit", "-m", "local framework file")

	head := gitHead(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "update")
	assert.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "local_difference", "0.2.0")
	assert.Contains(t, out, "extra.txt")
	assert.NotContains(t, out, "note.md")
	assert.NotContains(t, out, "sample.go")
	assert.Equal(t, head, gitHead(t, downstream), "a stop must not commit or checkout")
	assert.Empty(t, gitPorcelain(t, downstream))
	assert.FileExists(t, extra)
}

func TestFrameworkLocalDiff_DiscardExtraFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	extra := filepath.Join(downstream, ".ckeletin", "extra.txt")
	require.NoError(t, os.WriteFile(extra, []byte("local\n"), 0o644))
	nudgeRunGit(t, downstream, "add", "-A")
	nudgeRunGit(t, downstream, "commit", "-m", "local framework file")

	result := filepath.Join(t.TempDir(), "result")
	head := gitHead(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "update", "--discard", "1", "--result", result)
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "Discarding local framework changes")
	assert.NotContains(t, out, "CKELETIN_UPDATE_RESULT=")
	body, err := os.ReadFile(result)
	require.NoError(t, err)
	assert.Equal(t, "discarded=true\n", string(body))
	assert.Equal(t, head, gitHead(t, downstream), "the guard allows the update; it does not checkout itself")
	assert.FileExists(t, extra)

	// checkout alone keeps files that exist only locally. The update removes
	// the tree first, which is what drops the extra file.
	nudgeRunGit(t, downstream, "rm", "-r", "--quiet", "--", ".ckeletin")
	nudgeRunGit(t, downstream, "checkout", "FETCH_HEAD", "--", ".ckeletin/")
	_, statErr := os.Stat(extra)
	assert.True(t, os.IsNotExist(statErr), "discard continues into a replacement that drops the extra file")
}

func TestFrameworkLocalDiff_DryRunShowsExtraFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	extra := filepath.Join(downstream, ".ckeletin", "extra.txt")
	require.NoError(t, os.WriteFile(extra, []byte("local\n"), 0o644))
	nudgeRunGit(t, downstream, "add", "-A")
	nudgeRunGit(t, downstream, "commit", "-m", "local framework file")

	head := gitHead(t, downstream)
	before := gitPorcelain(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "dry-run")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "extra.txt")
	assert.Contains(t, out, "would stop")
	assert.NotContains(t, out, "CKELETIN_UPDATE_RESULT=")
	assert.Equal(t, head, gitHead(t, downstream))
	assert.Equal(t, before, gitPorcelain(t, downstream))
	assert.FileExists(t, extra)
}

func TestFrameworkLocalDiff_NameRewritesDoNotStop(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	upstream, downstream := setupDerived(t)
	// Ignored cache must not look like a local framework edit.
	require.NoError(t, os.MkdirAll(filepath.Join(downstream, ".ckeletin", "cache"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(downstream, ".ckeletin", "cache", "spec.json"), []byte("{}\n"), 0o644))
	advanceUpstreamVersion(t, upstream, "0.3.0")

	result := filepath.Join(t.TempDir(), "result")
	head := gitHead(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "update", "--result", result)
	assert.Equal(t, 0, code, "name rewrites are not a local difference.\n%s", out)
	assert.NotContains(t, out, "CKELETIN_UPDATE_RESULT=")
	assert.NotContains(t, out, "would stop")
	body, err := os.ReadFile(result)
	require.NoError(t, err)
	assert.Equal(t, "discarded=false\n", string(body))
	assert.Equal(t, head, gitHead(t, downstream))
	assert.Empty(t, gitPorcelain(t, downstream))

	// Upstream moved. The guard compared the recorded version, not the tip,
	// so the incoming update is not reported as a local difference.
	cmd := gitCmd(downstream, "diff", "--quiet", "HEAD", "FETCH_HEAD", "--", ".ckeletin/VERSION")
	diffOut, diffErr := cmd.CombinedOutput()
	require.Error(t, diffErr, "upstream VERSION should differ from the derived tree.\n%s", diffOut)
}

func TestFrameworkLocalDiff_UnknownVersionStops(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	writeVersion(t, downstream, "9.9.9")
	nudgeRunGit(t, downstream, "add", "-A")
	nudgeRunGit(t, downstream, "commit", "-m", "unknown framework version")

	head := gitHead(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "update")
	assert.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "unknown_version", "9.9.9")
	assert.Equal(t, head, gitHead(t, downstream))
}

func TestFrameworkLocalDiff_CompatibilityDoesNotModify(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	extra := filepath.Join(downstream, ".ckeletin", "extra.txt")
	require.NoError(t, os.WriteFile(extra, []byte("local\n"), 0o644))
	nudgeRunGit(t, downstream, "add", "-A")
	nudgeRunGit(t, downstream, "commit", "-m", "local framework file")

	head := gitHead(t, downstream)
	before := gitPorcelain(t, downstream)
	out, code := runLocalDiff(t, downstream, "--mode", "compatibility")
	assert.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "local_difference", "0.2.0")
	assert.Equal(t, head, gitHead(t, downstream))
	assert.Equal(t, before, gitPorcelain(t, downstream))
	assert.FileExists(t, extra)
}

func TestFrameworkLocalDiff_LineEndingsAreNotADifference(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping framework local-diff integration test in short mode")
	}
	_, downstream := setupDerived(t)
	nudgeRunGit(t, downstream, "config", "core.autocrlf", "false")
	note := filepath.Join(downstream, ".ckeletin", "note.md")
	body, err := os.ReadFile(note)
	require.NoError(t, err)
	unix := strings.ReplaceAll(string(body), "\r\n", "\n")
	require.NoError(t, os.WriteFile(note, []byte(strings.ReplaceAll(unix, "\n", "\r\n")), 0o644))
	nudgeRunGit(t, downstream, "add", "-A")
	nudgeRunGit(t, downstream, "commit", "-m", "crlf checkout")

	out, code := runLocalDiff(t, downstream, "--mode", "update")
	assert.Equal(t, 0, code, "CRLF versus LF is not a local framework edit.\n%s", out)
	assert.NotContains(t, out, "Local framework difference")
}

func TestFrameworkLocalDiff_TaskfileCallsGuardBeforeCheckout(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(localDiffRoot(t), ".ckeletin", "Taskfile.yml"))
	require.NoError(t, err)
	text := string(body)

	update := taskSection(text, "\n  update:\n", "\n  update:dry-run:\n")
	dry := taskSection(text, "\n  update:dry-run:\n", "\n  update:check-compatibility:\n")
	compat := taskSection(text, "\n  update:check-compatibility:\n", "\n  doctor:\n")

	guard := "framework-local-diff.sh"
	for _, part := range []struct {
		name string
		body string
	}{
		{"update", update},
		{"dry-run", dry},
		{"compatibility", compat},
	} {
		assert.Contains(t, part.body, guard, part.name)
		assert.Less(t, strings.Index(part.body, "UPSTREAM_MODULE"), strings.Index(part.body, guard),
			"%s must refuse the upstream repo before the guard", part.name)
	}
	assert.Less(t, strings.Index(update, guard), strings.Index(update, "git rm -r"),
		"update must run the guard before it deletes the framework tree")
	assert.Less(t, strings.Index(update, "git rm -r"), strings.Index(update, "git checkout"),
		"update must remove the local tree before checkout so extra files do not survive")
	// Task's built-in mktemp can return a Unix-only /tmp on Windows. The
	// guard and build need native paths. The preview runs entirely in bash.
	for _, section := range []string{update, compat} {
		assert.NotContains(t, section, "$(mktemp")
	}
	assert.Equal(t, 2, strings.Count(update, "{{._UPDATE_MKTEMP}}"))
	preview := "scripts/preview-gate.sh"
	assert.Contains(t, compat, preview)
	assert.Contains(t, update, preview)
	assert.Less(t, strings.Index(update, preview), strings.Index(update, "git rm -r"))
	body, err = os.ReadFile(filepath.Join(localDiffRoot(t), ".ckeletin", preview))
	require.NoError(t, err)
	script := string(body)
	// The native Task tar treats -C as an input file on Windows.
	assert.Contains(t, script, "set -euo pipefail")
	assert.NotContains(t, script, "tar -xf - -C")
	assert.Contains(t, update, "discard_local")
	assert.Contains(t, update, `"discarded":%s`)
	assert.NotContains(t, dry, "git checkout")
	assert.Less(t, strings.Index(dry, guard), strings.Index(dry, "git diff --stat"),
		"dry-run still shows the incoming upstream diff after the guard")
	assert.NotContains(t, compat, "git checkout")
	assert.Less(t, strings.Index(compat, guard), strings.Index(compat, preview))
}

func taskSection(text, start, end string) string {
	from := strings.Index(text, start)
	if from < 0 {
		return ""
	}
	rest := text[from+len(start):]
	to := strings.Index(rest, end)
	if to < 0 {
		return rest
	}
	return rest[:to]
}

func TestFrameworkLocalDiff_CompatibilityKeepsProject(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
	advanceUpstreamVersion(t, upstream, "0.3.0")
	file := filepath.Join(dir, "notes.txt")
	require.NoError(t, os.WriteFile(file, []byte("staged\n"), 0o644))
	nudgeRunGit(t, dir, "add", "notes.txt")
	require.NoError(t, os.WriteFile(file, []byte("working\n"), 0o644))
	for _, broken := range []bool{false, true} {
		if broken {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main(){missing()}\n"), 0o644))
		}
		before := gitPorcelain(t, dir)
		cmd := exec.Command("task", "--silent", "ckeletin:update:check-compatibility")
		cmd.Dir, cmd.Env = dir, localDiffEnv()
		out, err := cmd.CombinedOutput()
		if broken {
			require.Error(t, err, string(out))
			require.Contains(t, string(out), "missing")
		} else {
			require.NoError(t, err, string(out))
		}
		assert.Equal(t, before, gitPorcelain(t, dir))
		for _, pair := range []struct{ path, want string }{{"notes.txt", "working\n"}, {".ckeletin/VERSION", "0.2.0"}} {
			b, err := os.ReadFile(filepath.Join(dir, pair.path))
			require.NoError(t, err)
			assert.Equal(t, strings.TrimSpace(pair.want), strings.TrimSpace(string(b)))
		}
		staged, err := gitCmd(dir, "show", ":notes.txt").Output()
		require.NoError(t, err)
		assert.Equal(t, "staged\n", string(staged))
	}
}

func TestFrameworkLocalDiff_UpdateFollowsUpstreamHead(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
	nudgeRunGit(t, upstream, "switch", "-c", "stable")
	advanceUpstreamVersion(t, upstream, "0.3.0")
	cmd := exec.Command("task", "--silent", "ckeletin:update", "commit=false")
	cmd.Dir, cmd.Env = dir, localDiffEnv()
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Equal(t, "0.3.0", localDiffResult(t, string(out))["to"])
}

func TestFrameworkLocalDiff_UpdatePreservesApplication(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
	advanceUpstreamVersion(t, upstream, "0.3.0")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "internal", "ui"), 0o755))
	app := map[string]string{
		"internal/ui/json.go":      "package ui\n\n// No JSONEnvelope here.\nfunc Custom()string{return \"mine\"}\n",
		"internal/ui/json_test.go": "package ui\n// My tests\n",
	}
	for path, body := range app {
		require.NoError(t, os.WriteFile(filepath.Join(dir, path), []byte(body), 0o644))
	}
	cmd := exec.Command("task", "--silent", "ckeletin:update", "commit=false")
	cmd.Dir, cmd.Env = dir, localDiffEnv()
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Contains(t, string(out), "0.3.0")
	for path, body := range app {
		actual, readErr := os.ReadFile(filepath.Join(dir, path))
		assert.NoError(t, readErr)
		assert.Equal(t, body, string(actual))
	}
}

func TestFrameworkLocalDiff_CommitOnlyFramework(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
	advanceUpstreamVersion(t, upstream, "0.3.0")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "mine.txt"), []byte("mine\n"), 0o644))
	nudgeRunGit(t, dir, "add", "mine.txt")
	old := gitHead(t, dir)
	cmd := exec.Command("task", "--silent", "ckeletin:update")
	cmd.Dir, cmd.Env = dir, localDiffEnv()
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.NotEqual(t, old, gitHead(t, dir))
	assert.Equal(t, "A  mine.txt\n", gitPorcelain(t, dir))
}

func TestFrameworkLocalDiff_FailedValidationNeverCommits(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
	require.NoError(t, os.WriteFile(filepath.Join(upstream, ".ckeletin", "pkg", "bad_test.go"), []byte("package example\nimport \"testing\"\nfunc TestBad(t *testing.T){ t.Fatal(\"bad candidate\") }\n"), 0o644))
	advanceUpstreamVersion(t, upstream, "0.3.0")
	assertCandidateRefused(t, dir, gitHead(t, upstream), "bad candidate")
}

func TestFrameworkLocalDiff_FailedPreparationNeverCommits(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
	// Exercise the JSON result with Windows line endings even on Unix.
	attrs := filepath.Join(dir, ".git", "info", "attributes")
	require.NoError(t, os.MkdirAll(filepath.Dir(attrs), 0o755))
	require.NoError(t, os.WriteFile(attrs, []byte(".ckeletin/VERSION text eol=crlf\n"), 0o644))
	writeVersion(t, dir, "0.2.0\r")
	nudgeRunGit(t, dir, "add", ".ckeletin/VERSION")
	require.Empty(t, gitPorcelain(t, dir))
	root := filepath.Join(upstream, ".ckeletin")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "pkg", "config"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "pkg", "config", "config.go"), []byte("package config\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "scripts", "generate-config-constants.go"),
		[]byte("//go:build ignore\n\npackage main\nfunc main(){ panic(\"broken generator\") }\n"), 0o644))
	advanceUpstreamVersion(t, upstream, "0.3.0")
	assertCandidateRefused(t, dir, gitHead(t, upstream), "broken generator")
}

// A working application need not import the generator or the framework tests.
// Both preview and direct update must catch those defects before checkout.
func assertCandidateRefused(t *testing.T, dir, ref, diagnostic string) {
	t.Helper()
	head := gitHead(t, dir)
	note := filepath.Join(dir, "notes.txt")
	require.NoError(t, os.WriteFile(note, []byte("staged\n"), 0o644))
	nudgeRunGit(t, dir, "add", "notes.txt")
	require.NoError(t, os.WriteFile(note, []byte("working\n"), 0o644))
	before := gitPorcelain(t, dir)
	for _, action := range []string{"ckeletin:update:check-compatibility", "ckeletin:update"} {
		cmd := exec.Command("task", "--silent", action, "version="+ref)
		cmd.Dir, cmd.Env = dir, localDiffEnv()
		out, err := cmd.CombinedOutput()
		require.Error(t, err, string(out))
		require.Contains(t, string(out), diagnostic)
		assert.Equal(t, head, gitHead(t, dir))
		assert.Equal(t, before, gitPorcelain(t, dir))
		staged := exec.Command("git", "show", ":notes.txt")
		staged.Dir = dir
		contents, err := staged.Output()
		require.NoError(t, err)
		assert.Equal(t, "staged\n", string(contents))
		working, err := os.ReadFile(note)
		require.NoError(t, err)
		assert.Equal(t, "working\n", string(working))
		if action == "ckeletin:update" {
			require.Equal(t, 1, strings.Count(string(out), "CKELETIN_UPDATE_RESULT="))
			result := localDiffResult(t, string(out))
			assertStopped(t, result, "preflight_failed", "0.2.0")
			assert.Equal(t, ref, result["target_revision"])
		}
	}
}

func TestFrameworkLocalDiff_MissingUpstreamVersionStops(t *testing.T) {
	if testing.Short() {
		t.Skip("requires local repositories")
	}
	upstream, dir := setupDerived(t)
	nudgeRunGit(t, upstream, "rm", ".ckeletin/VERSION")
	nudgeRunGit(t, upstream, "commit", "-m", "Remove upstream version")
	head := gitHead(t, dir)
	out, code := runLocalDiff(t, dir, "--mode", "update", "--discard", "1")
	require.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "unknown_version", "0.2.0")
	assert.Equal(t, head, gitHead(t, dir))
	assert.Empty(t, gitPorcelain(t, dir))
}

func TestFrameworkLocalDiff_ReleasedBaseline(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
	nudgeRunGit(t, upstream, "tag", "-a", "framework-v0.2.0", "-m", "Released")
	require.NoError(t, os.WriteFile(filepath.Join(upstream, ".ckeletin", "future.txt"), []byte("new\n"), 0o644))
	nudgeRunGit(t, upstream, "add", ".ckeletin/future.txt")
	nudgeRunGit(t, upstream, "commit", "-m", "Develop the next version")

	// A different tree at the current version is still ambiguous.
	out, code := runLocalDiff(t, dir, "--mode", "update")
	require.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "local_difference", "0.2.0")

	advanceUpstreamVersion(t, upstream, "0.2.1")
	head := gitHead(t, dir)
	for _, mode := range []string{"dry-run", "compatibility", "update"} {
		out, code = runLocalDiff(t, dir, "--mode", mode)
		assert.Equal(t, 0, code, out)
		assert.NotContains(t, out, "would stop")
		assert.NotContains(t, out, "Local framework difference")
	}
	assert.Equal(t, head, gitHead(t, dir))

	cmd := exec.Command("task", "--silent", "ckeletin:update")
	cmd.Dir, cmd.Env = dir, localDiffEnv()
	body, err := cmd.CombinedOutput()
	require.NoError(t, err, string(body))
	report := localDiffResult(t, string(body))
	assert.Equal(t, "updated", report["status"])
	assert.Equal(t, gitHead(t, upstream), report["target_revision"])
	assert.Equal(t, false, report["discarded"])
	assert.FileExists(t, filepath.Join(dir, ".ckeletin", "future.txt"))
}

func TestFrameworkLocalDiff_LocalEditMatchingUnreleasedCommit(t *testing.T) {
	if testing.Short() {
		t.Skip("requires local repositories")
	}
	upstream, dir := setupDerived(t)
	for _, repo := range []string{upstream, dir} {
		require.NoError(t, os.WriteFile(filepath.Join(repo, ".ckeletin", "extra.txt"), []byte("edit\n"), 0o644))
		nudgeRunGit(t, repo, "add", ".ckeletin/extra.txt")
		nudgeRunGit(t, repo, "commit", "-m", "Change after release")
	}
	advanceUpstreamVersion(t, upstream, "0.2.1")
	out, code := runLocalDiff(t, dir, "--mode", "update")
	require.Equal(t, 1, code, out)
	assertStopped(t, localDiffResult(t, out), "local_difference", "0.2.0")
}

func TestFrameworkLocalDiff_ArchLintPermissions(t *testing.T) {
	const vendor = "vendors:\n  upstream:\n    in: example.org/vendor/pkg/**\n"
	for _, tc := range []struct {
		name, input, want string
	}{
		{"vendor only", vendor, vendor},
		{"local package", "components:\n  public:\n    in: pkg/**\n" + vendor, "components:\n" + vendor},
		{"worktree exclusion", "excludeFiles:\n  - vendor/.*\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, ".go-arch-lint.yml")
			require.NoError(t, os.WriteFile(path, []byte(tc.input), 0o640))
			require.NoError(t, os.Chmod(path, 0o640))
			original, err := os.Stat(path)
			require.NoError(t, err)
			run := func() os.FileInfo {
				cmd := exec.Command("bash", filepath.Join(localDiffRoot(t), ".ckeletin", "scripts", "migrate-post-update.sh"))
				cmd.Dir, cmd.Env = dir, localDiffEnv()
				out, runErr := cmd.CombinedOutput()
				require.NoError(t, runErr, string(out))
				info, statErr := os.Stat(path)
				require.NoError(t, statErr)
				assert.Equal(t, original.Mode().Perm(), info.Mode().Perm())
				return info
			}
			first := run()
			if tc.input == tc.want {
				assert.True(t, os.SameFile(original, first), "no-op must leave the original file in place")
			}
			content, err := os.ReadFile(path)
			require.NoError(t, err)
			if tc.want == "" {
				assert.Contains(t, string(content), "/\\.claude/.*")
			} else {
				assert.Equal(t, tc.want, string(content))
			}
			assert.True(t, os.SameFile(first, run()), "replay must leave the original file in place")
		})
	}
}

func TestFrameworkLocalDiff_ConsumerGate(t *testing.T) {
	if testing.Short() {
		t.Skip("requires task and local repositories")
	}
	upstream, dir := setupFrameworkFixture(t, true)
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
