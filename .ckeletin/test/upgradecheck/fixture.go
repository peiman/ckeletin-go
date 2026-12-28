// Package upgradecheck provides a disposable framework update fixture for integration tests.
package upgradecheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
	root, err := filepath.Abs(".")
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(root, ".ckeletin", "Taskfile.yml")); err == nil {
			return root
		}
		parent := filepath.Dir(root)
		require.NotEqual(t, root, parent, "cannot locate framework root")
		root = parent
	}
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

// Setup creates disposable local upstream and consumer projects.
// Enable tasks when the caller will run the installed updater.
func Setup(t *testing.T, tasks bool) (upstream, downstream string) {
	t.Helper()
	module, name, envPrefix := frameworkNames()
	derivedModule := "github.com/test/down"
	derivedName := "down"

	upstream = t.TempDir()
	downstream = t.TempDir()

	runGit(t, upstream, "init", "-b", "main")
	runGit(t, upstream, "config", "user.email", "test@ckeletin-go.example")
	runGit(t, upstream, "config", "user.name", "Test User")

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
	runGit(t, upstream, "add", "-A")
	runGit(t, upstream, "commit", "-m", "framework 0.2.0")

	clone := gitCmd(filepath.Dir(downstream), "clone", "--quiet", upstream, downstream)
	out, err := clone.CombinedOutput()
	require.NoError(t, err, "git clone failed.\n%s", out)
	runGit(t, downstream, "config", "user.email", "test@ckeletin-go.example")
	runGit(t, downstream, "config", "user.name", "Test User")
	runGit(t, downstream, "remote", "rename", "origin", "ckeletin-upstream")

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
	runGit(t, downstream, "add", "-A")
	runGit(t, downstream, "commit", "-m", "derived names")
	return upstream, downstream
}

// hermeticGitEnv is the process environment without git's own variables.
// A hook run from a worktree exports GIT_DIR (and GIT_INDEX_FILE, and the
// rest of GIT_*) pointing at the calling repository. A test git command that
// inherits them writes that repository instead of the temp directory it was
// given, including setting core.bare=true.
func hermeticGitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_") {
			continue
		}
		env = append(env, kv)
	}
	return env
}

// gitCmd runs git in dir and does not inherit GIT_*.
func gitCmd(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = hermeticGitEnv()
	return cmd
}

// runGit runs a git command in dir and fails the test on error.
func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := gitCmd(dir, args...)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %v failed.\nOutput:\n%s", args, string(out))
}

func writeVersion(t *testing.T, dir, version string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".ckeletin"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".ckeletin", "VERSION"), []byte(version+"\n"), 0o644))
}
