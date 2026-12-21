package conformance

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func coverageProject(t *testing.T) (string, func(string, string)) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the project coverage shell gate runs on Unix")
	}
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		dst := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(dst), 0o750))
		require.NoError(t, os.WriteFile(dst, []byte(content), 0o600))
	}
	write("go.mod", "module example.org/floor\n\ngo 1.24\n")
	write("coverage.txt", "mode: atomic\n")
	write(".ckeletin/pkg/stub.go", "package stub\n")
	write("sample_test.go", "package sample\nimport \"testing\"\nfunc TestHit(t *testing.T){ Hit() }\n")
	return dir, write
}

func runCoverageGate(t *testing.T, dir, floor string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", filepath.Join(conformanceRoot(t), ".ckeletin", "scripts", "check-coverage-project.sh"))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "COVERAGE_FILE=coverage.txt", "MIN_COVERAGE="+floor)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestStatementCoverageBoundary(t *testing.T) {
	dir, write := coverageProject(t)
	for _, covered := range []int{849, 850} {
		source := "package sample\nvar counter int\nfunc Hit(){\n" + strings.Repeat("counter++\n", covered) + "}\nfunc Miss(){\n" + strings.Repeat("counter++\n", 1000-covered) + "}\n"
		write("sample.go", source)
		out, err := runCoverageGate(t, dir, "")
		require.Contains(t, out, fmt.Sprintf("Project Coverage: %d.%d%%", covered/10, covered%10))
		if covered < 850 {
			require.Error(t, err)
			require.Contains(t, out, "Coverage check failed")
		} else {
			require.NoError(t, err, out)
		}
	}
}

func TestStatementCoverageScope(t *testing.T) {
	dir, write := coverageProject(t)
	write("sample.go", "package sample\nvar counter int\nfunc Hit(){\n"+strings.Repeat("counter++\n", 849)+"}\n")
	for i, path := range []string{"internal/check/executor.go", "internal/check/summary.go", "pkg/demo/main.go", "sample_tui.go"} {
		write(path, fmt.Sprintf("package sample\nfunc Miss%d(){\n%s}\n", i, strings.Repeat("println(1)\n", 37)))
	}
	write(".ckeletin/pkg/miss.go", "package stub\nfunc Miss(){println(1);println(2);println(3)}\n")
	for _, floor := range []string{"", "60", "invalid"} {
		out, err := runCoverageGate(t, dir, floor)
		require.Error(t, err, out)
		if floor == "" {
			require.Contains(t, out, "849/1000 statements")
			require.Contains(t, out, "Coverage check failed")
		} else {
			require.Contains(t, out, "MIN_COVERAGE")
		}
	}
}

func TestReferenceUploadCoverage(t *testing.T) {
	dir, write := coverageProject(t)
	write("sample.go", "package sample\nvar counter int\nfunc Hit(){counter++}\n")
	write("codecov.yml", "coverage: {}\n")
	write("conformance-mapping.yaml", "# reference only\n")
	for _, covered := range []int{849, 850} {
		write("coverage.txt", fmt.Sprintf("mode: atomic\nsample.go:1.1,2.1 %d 1\n.ckeletin/scripts/demo.go:1.1,2.1 %d 0\n", covered, 1000-covered))
		out, err := runCoverageGate(t, dir, "")
		require.Contains(t, out, "Project Coverage: 100.0%")
		require.Contains(t, out, fmt.Sprintf("Upload profile: %d.%d%%", covered/10, covered%10))
		if covered < 850 {
			require.Error(t, err)
		} else {
			require.NoError(t, err, out)
		}
	}
	// The scaffold removes the reference mapping. A consumer keeps its own policy.
	require.NoError(t, os.Remove(filepath.Join(dir, "conformance-mapping.yaml")))
	write("coverage.txt", "mode: atomic\nsample.go:1.1,2.1 1 0\n")
	out, err := runCoverageGate(t, dir, "")
	require.NoError(t, err, out)
	require.NotContains(t, out, "Upload profile")
}
