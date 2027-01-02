// Package coveragegate tests the installed patch checker against real histories.
package coveragegate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPatchBase(t *testing.T) {
	t.Setenv("COVERAGE_FILE", "coverage.txt")
	t.Setenv("MIN_PATCH_COVERAGE", "80")
	dir := t.TempDir()
	script, err := filepath.Abs("../check-coverage-patch.sh")
	require.NoError(t, err)
	run := func(name string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		// A hook may point GIT_DIR and the index at the real checkout.
		for _, pair := range os.Environ() {
			if !strings.HasPrefix(pair, "GIT_") {
				cmd.Env = append(cmd.Env, pair)
			}
		}
		cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		output, err := cmd.CombinedOutput()
		return string(output), err
	}
	git := func(args ...string) {
		t.Helper()
		out, err := run("git", args...)
		require.NoError(t, err, "%s", out)
	}
	check := func(base string, pass bool, message string) {
		t.Helper()
		t.Setenv("BASE_BRANCH", base)
		out, err := run("bash", script)
		if pass {
			require.NoError(t, err, "%s", out)
		} else {
			require.Error(t, err, "%s", out)
		}
		require.Contains(t, out, message)
	}
	write := func(name, contents string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600))
	}
	git("init", "-b", "main")
	git("config", "user.email", "fixture@example.org")
	git("config", "user.name", "Fixture")
	git("commit", "--allow-empty", "-m", "old local base")
	git("checkout", "-b", "feature")
	filename := "my file.go"
	code := "package example\n"
	profile := "mode: atomic\n"
	for line := 2; line <= 6; line++ {
		code += fmt.Sprintf("func F%d() int {return %d}\n", line, line)
		profile += fmt.Sprintf("example.org/demo/%s:%d.15,%d.25 1 1\n", filename, line, line)
	}
	write(filename, code)
	git("add", filename)
	git("commit", "-m", "covered upstream lines")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	write(filename, code+"func New() int {return 7}\n")
	git("commit", "-am", "one uncovered line")
	write("coverage.txt", profile+"example.org/demo/my file.go:7.16,7.26 1 0\n")
	check("main", true, "5/6 changed lines")
	check("", false, "0/1 changed lines")
	check("missing", false, "missing")
	check("HEAD", true, "No Go files changed")
	git("branch", "prior")
	write("ignored_test.go", "package example\n")
	git("add", "ignored_test.go")
	git("commit", "-m", "tests only")
	check("prior", true, "No Go files changed")
	git("update-ref", "-d", "refs/remotes/origin/main")
	check("", true, "5/6 changed lines")
	git("branch", "topic")
	git("checkout", "--orphan", "unrelated")
	git("commit", "-m", "separate history")
	check("topic", false, "merge base")
	git("branch", "-D", "main")
	check("", false, "refs/heads/main")
}
