package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// teProjectRoot returns the absolute project root.
func teProjectRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err, "failed to resolve project root")
	return root
}

func teFrameworkTaskfile(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(teProjectRoot(t), ".ckeletin", "Taskfile.yml"))
	require.NoError(t, err, "failed to read framework Taskfile")
	return string(b)
}

// extractPrelude returns the actual _TEST_ENV_PRELUDE var value from the
// framework Taskfile, so the mechanism test exercises the real string (no
// duplication / drift).
func extractPrelude(t *testing.T) string {
	t.Helper()
	for line := range strings.SplitSeq(teFrameworkTaskfile(t), "\n") {
		s := strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(s, "_TEST_ENV_PRELUDE:"); ok {
			v := strings.TrimSpace(after)
			v = strings.TrimPrefix(v, "'")
			v = strings.TrimSuffix(v, "'")
			return v
		}
	}
	t.Fatal("_TEST_ENV_PRELUDE not found in framework Taskfile")
	return ""
}

// TestTestEnvPrelude_SourcesFileWhenPresent asserts the real prelude string
// sources .ckeletin.test-env.sh (in the same shell) when it exists — verified
// in POSIX sh, which is what Task uses.
// requireSh skips the test when POSIX sh is unavailable. The prelude is sh
// syntax and Task uses sh to run test tasks (Git Bash on Windows CI), but a bare
// Windows host without Git Bash has no sh.
func requireSh(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available; the test-env prelude is POSIX sh")
	}
}

func TestTestEnvPrelude_SourcesFileWhenPresent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test-env prelude integration test in short mode")
	}
	requireSh(t)
	prelude := extractPrelude(t)
	dir := t.TempDir()
	// Use a RELATIVE marker name: the path is embedded in a POSIX-sh script, so a
	// Windows absolute path (with backslashes) would break. `touch` runs in cwd
	// (= dir), so the marker lands in the temp dir.
	envFile := "export CKELETIN_TEST_ENV_PROBE=active\ntouch sourced.marker\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".ckeletin.test-env.sh"), []byte(envFile), 0o644))

	cmd := exec.Command("sh", "-c", prelude+` printf 'PROBE=%s\n' "$CKELETIN_TEST_ENV_PROBE"`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "prelude run failed.\nOutput:\n%s", out)
	assert.FileExists(t, filepath.Join(dir, "sourced.marker"), "the test-env file must be sourced (marker created)")
	assert.Contains(t, string(out), "PROBE=active", "sourced exports must be visible to the test shell")
}

// TestTestEnvPrelude_NoOpWhenAbsent asserts the prelude is a clean no-op (exit 0,
// no error) when no test-env file is present — backward compatibility.
func TestTestEnvPrelude_NoOpWhenAbsent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test-env prelude integration test in short mode")
	}
	requireSh(t)
	prelude := extractPrelude(t)
	dir := t.TempDir() // no .ckeletin.test-env.sh here

	cmd := exec.Command("sh", "-c", prelude+` echo ran`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "prelude must not fail when the file is absent.\nOutput:\n%s", out)
	assert.Contains(t, string(out), "ran")
}

// TestTestEnvPrelude_AllTestTasksWired is the anti-rot guard (issue #95): every
// test:* task that invokes `go test`/`gotestsum` directly MUST include the
// prelude, so a newly-added sibling cannot silently lose the consumer's test-env
// isolation. Tasks that delegate (task: test / deps: [test]) are exempt.
func TestTestEnvPrelude_AllTestTasksWired(t *testing.T) {
	content := teFrameworkTaskfile(t)
	lines := strings.Split(content, "\n")
	taskHeader := regexp.MustCompile(`^  ([a-zA-Z][a-zA-Z0-9:_-]*):\s*$`)

	var curName string
	var body []string
	var offenders []string

	flush := func() {
		if curName == "" {
			return
		}
		joined := strings.Join(body, "\n")
		runsGoTest := strings.Contains(joined, "gotestsum ") || strings.Contains(joined, "go test ")
		inScope := strings.HasPrefix(curName, "test") || strings.HasPrefix(curName, "bench")
		if inScope && runsGoTest && !strings.Contains(joined, "_TEST_ENV_PRELUDE") {
			offenders = append(offenders, curName)
		}
	}

	for _, line := range lines {
		if m := taskHeader.FindStringSubmatch(line); m != nil {
			flush()
			curName = m[1]
			body = nil
			continue
		}
		body = append(body, line)
	}
	flush()

	assert.Empty(t, offenders,
		"these test:* tasks run go test but are missing {{._TEST_ENV_PRELUDE}} "+
			"(consumers would lose test-env isolation on them — issue #95): %v", offenders)
}

// TestOrdinaryTestGateIncludesFrameworkScripts locks the dot-directory blind
// spot (issue #154). ./... never enters .ckeletin, and ./.ckeletin/... matches
// nothing because the walk starts on the dot directory and skips it. Framework
// script packages have to be listed explicitly, in the same test invocation.
func TestOrdinaryTestGateIncludesFrameworkScripts(t *testing.T) {
	content := teFrameworkTaskfile(t)
	lines := strings.Split(content, "\n")
	taskHeader := regexp.MustCompile(`^  ([a-zA-Z][a-zA-Z0-9:_-]*):\s*$`)
	bodies := map[string]string{}

	var cur string
	var body []string
	flush := func() {
		if cur == "" {
			return
		}
		bodies[cur] = strings.Join(body, "\n")
	}
	for _, line := range lines {
		if m := taskHeader.FindStringSubmatch(line); m != nil {
			flush()
			cur = m[1]
			body = nil
			continue
		}
		body = append(body, line)
	}
	flush()

	ordinary := []string{"test", "test:dev", "test:prod", "test:unit", "test:full", "test:coverage:text"}
	for _, name := range ordinary {
		taskBody, ok := bodies[name]
		require.True(t, ok, "missing task %s", name)
		assert.Contains(t, taskBody, "./.ckeletin/scripts/...", name)
		assert.NotContains(t, taskBody, "scaffold", "%s must not enable the scaffold tag", name)
		assert.Equal(t, 1, strings.Count(taskBody, "gotestsum"), "%s must not run the suite twice", name)
	}

	scaffoldBody, ok := bodies["test:scaffold"]
	require.True(t, ok, "missing task test:scaffold")
	assert.Contains(t, scaffoldBody, "scaffold")
	assert.Contains(t, scaffoldBody, "./test/integration/...")
	assert.NotContains(t, scaffoldBody, "./.ckeletin/scripts/...")
	// Two nested task checks do not finish inside Go's 10m package default.
	// The pre-push hook runs this task, so the ceiling has to live here.
	assert.Contains(t, scaffoldBody, "-timeout 40m")
}

// TestUpgradeTaskSelection checks Task's resolved commands. A single run-once
// dependency silently drops the second mode when callers ask for both.
func TestUpgradeTaskSelection(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []bool
	}{
		{[]string{"test", "test:race"}, []bool{false, true}},
		{[]string{"test:race", "test"}, []bool{true, false}},
		{[]string{"check"}, []bool{false}},
		{[]string{"test:full"}, []bool{true}},
	} {
		t.Run(strings.Join(tc.args, "+"), func(t *testing.T) {
			cmd := exec.Command("task", append([]string{"--dry", "--verbose"}, tc.args...)...)
			cmd.Dir = teProjectRoot(t)
			cmd.Env = hermeticGitEnv()
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
			var got []bool
			for line := range strings.SplitSeq(string(out), "\n") {
				if strings.Contains(line, "go test ") && strings.Contains(line, "./.ckeletin/test/upgradecheck") {
					got = append(got, strings.Contains(line, " -race "))
				}
			}
			assert.Equal(t, tc.want, got)
		})
	}
}
