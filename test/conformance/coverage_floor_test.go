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

func TestStatementCoverageBoundary(t *testing.T) {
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
	for _, covered := range []int{849, 850} {
		source := "package sample\nvar counter int\nfunc Hit(){\n" + strings.Repeat("counter++\n", covered) + "}\nfunc Miss(){\n" + strings.Repeat("counter++\n", 1000-covered) + "}\n"
		write("sample.go", source)
		cmd := exec.Command("bash", filepath.Join(conformanceRoot(t), ".ckeletin", "scripts", "check-coverage-project.sh"))
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "COVERAGE_FILE=coverage.txt", "MIN_COVERAGE=")
		out, err := cmd.CombinedOutput()
		require.Contains(t, string(out), fmt.Sprintf("Project Coverage: %d.%d%%", covered/10, covered%10))
		if covered < 850 {
			require.Error(t, err)
			require.Contains(t, string(out), "Coverage check failed")
		} else {
			require.NoError(t, err, string(out))
		}
	}
}
