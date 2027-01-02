//go:build dev

// The development suite installs gotestsum and gocovmerge. The updater
// runs untagged framework tests before those tools are available.
package coveragegate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Use the framework test task with its separate updater rehearsal removed in
// this tiny fixture. An appended byte counts actual test executions.
func TestOneSuiteTwoCoverageDecisions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project with spaces")
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(name)
		require.NoError(t, err)
		return string(data)
	}
	write("Taskfile.yml", "version: '3'\nincludes:\n  gates:\n    taskfile: .ckeletin/Taskfile.yml\n    vars: {MODULE_PATH: example.org/app/v2}\n")
	taskfile := read("../../Taskfile.yml")
	taskfile = strings.ReplaceAll(taskfile, "    deps: [test:upgrade]\n", "")
	write(".ckeletin/Taskfile.yml", taskfile)
	for _, name := range []string{"check-coverage-project.sh", "capture-profile.sh"} {
		write(".ckeletin/scripts/"+name, read("../"+name))
	}
	write("go.mod", "module example.org/app/v2\n\ngo 1.26.0\n")
	write("root_test.go", "package app_test\nimport \"testing\"\nfunc TestEmpty(t *testing.T){}\n")
	write(".ckeletin/test/upgradecheck/stub.go", "package upgradecheck\n")
	write(".ckeletin/scripts/stub.go", "package scripts\n")
	write(".ckeletin/pkg/stub.go", "package stub\n")
	write("lib/core/core.go", "package core\nfunc A(){println(1);println(2);println(3);println(4)}\nfunc B(){println(5)}\n")
	write("other/core/core_test.go", "package core_test\nimport (\"testing\"; \"example.org/app/v2/lib/core\")\nfunc TestCross(t *testing.T){core.B()}\n")
	run := func(want string, pass bool) {
		t.Helper()
		cmd := exec.Command("task", "gates:test:coverage:project")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "MIN_COVERAGE=85", "COVERAGE_FILE=stale.txt", "CKELETIN_TEST_ENV_SETUP=.test-env.sh")
		out, err := cmd.CombinedOutput()
		require.Contains(t, string(out), want)
		require.Equal(t, pass, err == nil, string(out))
		require.Equal(t, "x", read(filepath.Join(dir, "calls")))
		require.NoError(t, os.Remove(filepath.Join(dir, "calls")))
	}
	write(".test-env.sh", "export OWN_TEST=on\n")
	own := func(call string) {
		write("lib/core/core_test.go", `package core_test
import ("testing";"os";"example.org/app/v2/lib/core")
func TestOwn(t *testing.T) {
 if os.Getenv("OWN_TEST")!="on"{t.Fatal("missing test setup")}
 f,err:=os.OpenFile("../../calls",os.O_APPEND|os.O_CREATE|os.O_WRONLY,0600)
 if err!=nil{t.Fatal(err)}
 defer f.Close()
 if _,err=f.WriteString("x");err!=nil{t.Fatal(err)}
 core.A();`+call+`
}
`)
	}
	own("")
	run("4/5 statements", false)
	merged := read(filepath.Join(dir, "coverage.txt"))
	own("core.B()")
	write("other/core/core_test.go", "package core_test\nimport \"testing\"\nfunc TestCross(t *testing.T){}\n")
	run("5/5 statements", true)
	require.Equal(t, merged, read(filepath.Join(dir, "coverage.txt")))
	// A successful merge command that omits a block must not shrink both
	// denominators. Keep only the header and the first covered block.
	write("truncate.sh", `gocovmerge "$@" | awk 'NR <= 2'`)
	write(".ckeletin/Taskfile.yml", strings.Replace(taskfile, "\n      gocovmerge ", "\n      bash truncate.sh ", 1))
	run("Missing merged block", false)
	write(".ckeletin/Taskfile.yml", taskfile)
	write("other/core/untested.go", "package core\nfunc C(){println(6)}\n")
	require.NoError(t, os.Remove(filepath.Join(dir, "other/core/core_test.go")))
	// Cross-package hits cannot rescue an untested package.
	own(`core.B(); other.C()`)
	ownPath := filepath.Join(dir, "lib/core/core_test.go")
	write("lib/core/core_test.go", strings.Replace(read(ownPath), "import (", `import (other "example.org/app/v2/other/core";`, 1))
	run("5/6 statements", false)
	// Go can still produce a merged profile if the capture hook loses its
	// result. A previous successful run must never fill in that gap.
	write(".ckeletin/scripts/capture-profile.sh", "shift\nexec \"$@\"\n")
	run("Missing package profile", false)
}
