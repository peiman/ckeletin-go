// test/integration/check_command_test.go
//
// Integration tests for the check command (dev build).
// Exercises the full check pipeline: Execute → runCategorySimple →
// individual check functions → save timing → printFinalSummary.

package integration

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// devBinaryPath is the path to the dev-tagged binary.
var devBinaryPath string

// projectRoot returns the absolute path to the project root (two levels up from test/integration/).
func projectRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs("../..")
	require.NoError(t, err)
	return abs
}

// buildDevBinary builds the binary with dev tags for check command tests.
// Returns an absolute path so the binary works regardless of cmd.Dir.
func buildDevBinary(t *testing.T) string {
	t.Helper()

	if devBinaryPath != "" {
		return devBinaryPath
	}

	binaryName := "ckeletin-go-dev-test"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}

	root := projectRoot(t)
	outPath := filepath.Join(root, binaryName)

	cmd := exec.Command("go", "build", "-tags", "dev", "-o", outPath, ".")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "Failed to build dev binary: %s", string(output))

	devBinaryPath = outPath
	t.Cleanup(func() {
		os.Remove(devBinaryPath)
		devBinaryPath = ""
	})

	return devBinaryPath
}

// TestCheckCommand_QualityCategory runs the check command with --category quality.
// This exercises the highest-impact uncovered code paths:
//   - Executor.Execute (orchestration)
//   - runCategorySimple (non-TUI output)
//   - checkFormat (goimports + gofmt)
//   - checkLint (go vet + golangci-lint)
//   - timingHistory.save (persist timing data)
//   - printFinalSummary (summary box output)
func TestCheckCommand_QualityCategory(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping check command integration test in short mode")
	}

	binary := buildDevBinary(t)
	root := projectRoot(t)

	cmd := exec.Command(binary, "check", "--category", "quality")
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// Ensure non-TTY mode (simple output, not TUI)
	cmd.Env = append(os.Environ(), "CI=true")

	err := cmd.Run()
	combinedOutput := stdout.String() + stderr.String()

	// Quality checks should pass on a well-formatted codebase
	exitCode := getExitCode(err)
	assert.Equal(t, 0, exitCode,
		"check --category quality should pass\nOutput:\n%s", combinedOutput)

	// Verify output structure
	assert.Contains(t, combinedOutput, "Code Quality",
		"Should contain Code Quality category header")
	assert.Contains(t, combinedOutput, "format",
		"Should show format check")
	assert.Contains(t, combinedOutput, "lint",
		"Should show lint check")
	assert.Contains(t, combinedOutput, "All",
		"Should contain summary")
}

// Exercise the real check command and scripts against a local module. The live
// dependency checks belong to task check, not the command's integration test.
func TestCheckCommand_DepsCategory(t *testing.T) {
	if testing.Short() || runtime.GOOS == "windows" {
		t.Skip("requires a dev build and Unix tool fixtures")
	}
	binary := buildDevBinary(t)
	dir := t.TempDir()
	require.NoError(t, os.Symlink(filepath.Join(projectRoot(t), ".ckeletin"), filepath.Join(dir, ".ckeletin")))
	require.NoError(t, os.Symlink(binary, filepath.Join(dir, "ckeletin-go")))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/fixture\n\ngo 1.26\n"), 0o644))
	writeCurrentSBOM(t, dir)

	bin := t.TempDir()
	for _, name := range []string{"go-licenses", "lichen", "go-mod-outdated"} {
		writeExec(t, bin, name, "#!/bin/sh\nexit 0\n")
	}
	writeExec(t, bin, "govulncheck", "#!/bin/sh\nexit \"$TEST_GOVULN_STATUS\"\n")
	writeExec(t, bin, "grype", grypeStub)
	for _, tc := range []struct {
		name, govuln, grype, want string
		exit                      int
	}{
		{"clean", "0", "0", "sbom-vulns", 0},
		{"module findings", "3", "0", "security vulnerabilities found", 1},
		{"SBOM findings", "0", "2", "Vulnerabilities found", 1},
		{"tool error", "0", "1", "Grype scan failed", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, "check", "--category", "dependencies", "--output", "text")
			cmd.Dir = dir
			cmd.Env = append(vulnCheckEnv(t, bin), "CI=true", "GOPROXY=off", "GOWORK=off",
				"SKIP_SBOM_VULN=0", "SBOM_GRYPE_ARGS="+filepath.Join(bin, "args"),
				"TEST_GOVULN_STATUS="+tc.govuln, "TEST_GRYPE_STATUS="+tc.grype)
			out, err := cmd.CombinedOutput()
			assert.Equal(t, tc.exit, getExitCode(err), "%s", out)
			assert.Contains(t, string(out), "Dependencies")
			assert.Contains(t, string(out), tc.want)
			assert.NotContains(t, string(out), "Fix SBOM vulnerabilities")
		})
	}
}

// TestCheckCommand_InvalidCategory tests error handling for invalid category.
func TestCheckCommand_InvalidCategory(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping check command integration test in short mode")
	}

	binary := buildDevBinary(t)
	root := projectRoot(t)

	cmd := exec.Command(binary, "check", "--category", "nonexistent")
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	combinedOutput := stdout.String() + stderr.String()

	// Should fail with invalid category
	exitCode := getExitCode(err)
	assert.NotEqual(t, 0, exitCode,
		"check with invalid category should fail")
	assert.True(t,
		strings.Contains(combinedOutput, "invalid") ||
			strings.Contains(combinedOutput, "unknown") ||
			strings.Contains(combinedOutput, "nonexistent"),
		"Should report invalid category\nOutput:\n%s", combinedOutput)
}
