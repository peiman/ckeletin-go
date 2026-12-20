//go:build conformance

// test/conformance/violation_test.go
//
// Violation tests for CKSPEC enforcement claims.
//
// Each test introduces a known violation and verifies the enforcement
// mechanism catches it. Without these tests, enforcement claims in the
// conformance report are unverified hypotheses.
//
// Per CKSPEC-ENF-006: enforcement claims above honor-system MUST be
// accompanied by a violation test that demonstrates the check catches
// a known violation.
//
// These tests create temporary .go files (named *_violation.go to avoid
// matching *_test.go exclusion patterns in validators), run the
// enforcement check, and verify it fails.

package conformance

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// projectRoot returns the absolute path to the project root.
func projectRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs("../..")
	require.NoError(t, err)
	return abs
}

// scriptPath returns the absolute path to a validation script.
func scriptPath(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join(projectRoot(t), ".ckeletin", "scripts", name)
}

// writeViolationFile creates a temporary Go file that violates a rule.
// Returns a cleanup function that removes the file.
func writeViolationFile(t *testing.T, relPath string, content string) func() {
	t.Helper()
	absPath := filepath.Join(projectRoot(t), relPath)

	dir := filepath.Dir(absPath)
	require.DirExists(t, dir, "violation file directory must exist: %s", dir)

	err := os.WriteFile(absPath, []byte(content), 0644)
	require.NoError(t, err, "failed to write violation file")

	return func() {
		os.Remove(absPath)
	}
}

// runCheck runs a command in the project root and returns output and exit code.
func runCheck(t *testing.T, name string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = projectRoot(t)

	out, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("failed to run %s: %v", name, err)
		}
	}
	return string(out), exitCode
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-002: Directed dependencies
// Enforcement: go-arch-lint (linter level)
// Violation: business logic imports from the command layer
// ---------------------------------------------------------------------------

func TestViolation_ARCH002_ReverseDepBusinessImportsCmd(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	cleanup := writeViolationFile(t,
		"internal/ping/ckspec_violation.go",
		`package ping

// Violation: business logic importing from the command layer.
// go-arch-lint must catch this reverse dependency.
import _ "github.com/peiman/ckeletin-go/cmd"
`)
	defer cleanup()

	output, exitCode := runCheck(t, "go-arch-lint", "check")
	assert.NotEqual(t, 0, exitCode,
		"go-arch-lint should fail when business logic imports cmd/\nOutput: %s", output)
}

// A business package must not import the output writers. The false pass is a
// file that does, which go-arch-lint must reject.
func TestViolation_BusinessImportsOutputWriters(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	cleanup := writeViolationFile(t,
		"internal/ping/output_import_violation.go",
		`package ping

import _ "github.com/peiman/ckeletin-go/.ckeletin/pkg/output"
`)
	defer cleanup()

	output, exitCode := runCheck(t, "go-arch-lint", "check")
	assert.NotEqual(t, 0, exitCode,
		"go-arch-lint should fail when business logic imports pkg/output\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-003: CLI framework isolation
// Enforcement: go-arch-lint (linter level)
// Violation: business logic imports Cobra directly
// ---------------------------------------------------------------------------

func TestViolation_ARCH003_RenderingBoundary(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}
	for _, tt := range []struct{ folder, pkg, target string }{
		{".ckeletin/pkg/render", "render", "github.com/spf13/cobra"},
		{".ckeletin/pkg/render", "render", "github.com/spf13/pflag"},
		{"internal/ui", "ui", "github.com/peiman/ckeletin-go/.ckeletin/pkg/output"},
		{"internal/ping", "ping", "github.com/peiman/ckeletin-go/.ckeletin/pkg/render"},
	} {
		t.Run(tt.pkg+"_"+filepath.Base(tt.target), func(t *testing.T) {
			t.Cleanup(writeViolationFile(t, tt.folder+"/render_violation.go",
				"package "+tt.pkg+"\nimport _ \""+tt.target+"\"\n"))
			body, status := runCheck(t, "go-arch-lint", "check")
			require.Equal(t, 1, status, body)
			assert.Contains(t, body, "render_violation.go")
			assert.Contains(t, body, tt.target)
		})
	}
}

func TestViolation_ARCH003_BusinessImportsCobra(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	// This test was originally a KNOWN GAP — depOnAnyVendor:true bypassed
	// canUse rules. Fixed by setting depOnAnyVendor:false and registering
	// all legitimate vendors in .go-arch-lint.yml.

	cleanup := writeViolationFile(t,
		"internal/ping/ckspec_violation.go",
		`package ping

// Violation: business logic importing Cobra directly.
// Only cmd/ is allowed to import the CLI framework.
import _ "github.com/spf13/cobra"
`)
	defer cleanup()

	output, exitCode := runCheck(t, "go-arch-lint", "check")
	assert.NotEqual(t, 0, exitCode,
		"go-arch-lint should fail when business logic imports Cobra\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-004: Business logic isolation
// Enforcement: go-arch-lint (linter level)
// Violation: one business logic package imports another
// ---------------------------------------------------------------------------

func TestViolation_ARCH004_BusinessImportsBusiness(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	for _, target := range []string{
		"github.com/peiman/ckeletin-go/internal/dev",
		"github.com/peiman/ckeletin-go/pkg/checkmate",
		"github.com/spf13/viper",
		"github.com/rs/zerolog/log",
		"github.com/charmbracelet/lipgloss",
		"github.com/charmbracelet/bubbletea",
		"github.com/mattn/go-isatty",
	} {
		t.Run(filepath.Base(target), func(t *testing.T) {
			t.Cleanup(writeViolationFile(t, "internal/ping/arch004_violation.go",
				"package ping\nimport _ \""+target+"\"\n"))
			output, status := runCheck(t, "go-arch-lint", "check")
			require.Equal(t, 1, status, output)
			assert.Contains(t, output, "arch004_violation.go")
			assert.Contains(t, output, target)
		})
	}
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-005: Infrastructure independence
// Enforcement: go-arch-lint (linter level)
// Violation: infrastructure imports business logic
// ---------------------------------------------------------------------------

func TestViolation_ARCH005_InfraImportsBusiness(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	cleanup := writeViolationFile(t,
		"internal/ui/ckspec_violation.go",
		`package ui

// Violation: infrastructure importing business logic.
// Infrastructure must not depend on upper layers.
import _ "github.com/peiman/ckeletin-go/internal/ping"
`)
	defer cleanup()

	output, exitCode := runCheck(t, "go-arch-lint", "check")
	assert.NotEqual(t, 0, exitCode,
		"go-arch-lint should fail when infrastructure imports business logic\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-007: Package location enforcement
// Enforcement: validate-package-organization.sh (script level)
// Violation: Go source file in the project root (not main.go)
// ---------------------------------------------------------------------------

func TestViolation_ARCH007_GoFileInRoot(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	cleanup := writeViolationFile(t,
		"ckspec_violation.go",
		`package main

// Violation: Go source file in the project root.
// Only main.go and main_test.go should be at root.
func ckspecViolation() {}
`)
	defer cleanup()

	output, exitCode := runCheck(t, "bash", scriptPath(t, "validate-package-organization.sh"))
	assert.NotEqual(t, 0, exitCode,
		"validate-package-organization.sh should fail when Go file is in root\nOutput: %s", output)
}

func TestViolation_ARCH007_IndirectPrivateImport(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0644))
	}
	script := scriptPath(t, "validate-package-organization.sh")
	check := func(witness string) {
		t.Helper()
		cmd := exec.Command("bash", script)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOPROXY=off", "GOWORK=off")
		output, err := cmd.CombinedOutput()
		if witness == "" {
			require.NoError(t, err, "%s", output)
			return
		}
		require.Error(t, err, "%s", output)
		require.Contains(t, string(output), witness)
	}
	write("go.mod", `module example.org/tool

go 1.24

require example.org/tool/other v0.0.0
replace example.org/tool/other => ./pkg/other
`)
	// A separately owned module can have its own private implementation.
	write("pkg/other/go.mod", "module example.org/tool/other\n")
	write("pkg/other/lib.go", "package other\nimport _ \"example.org/tool/other/internal/own\"\n")
	write("pkg/other/internal/own/file.go", "package own\n")
	write("pkg/api/external.go", "package api\nimport _ \"example.org/tool/other\"\n")
	write("main.go", "package main\nfunc main() {}\n")
	write("internal/state/state.go", "package state\nfunc Read() int { return 42 }\n")
	write("pkg/api/api.go", `package api
import "example.org/tool/.ckeletin/pkg/bridge"
func Read(provider func() int) int { return bridge.Read(provider) }
`)
	const helper = ".ckeletin/pkg/bridge/read.go"
	const clean = "package bridge\nfunc Read(provider func() int) int { return provider() }\n"
	const private = `package bridge
import "example.org/tool/internal/state"
func Read(_ func() int) int { return state.Read() }
`
	const route = "pkg/api -> .ckeletin/pkg/bridge -> internal/state"
	write(helper, clean)
	write("pkg/api/api_test.go", "package api\nimport _ \"example.org/tool/internal/state\"\n")
	write("pkg/foreign/go.mod", "module example.org/foreign\n")
	write("pkg/foreign/broken.go", "package !")
	write("pkg/linked/.git", "gitdir: ../elsewhere")
	write("pkg/linked/broken.go", "package !")
	check("")

	write(helper, private)
	check(route)
	write(".package-organization-allow", "pkg/api\n")
	check("")
	write(".package-organization-allow", "pkg/api-extra\n")
	write(helper, "//go:build dev\n\n"+private)
	write(".ckeletin/pkg/bridge/default.go", "//go:build !dev\n\n"+clean)
	check(route)
	write(helper, "//go:build dev\n\n"+clean)
	check("")

	// Never join edges from incompatible builds.
	write(".ckeletin/pkg/bridge/default.go", "//go:build !dev\n\n"+private)
	check(route)
	write("pkg/api/api.go", "//go:build dev\n\npackage api\nimport _ \"example.org/tool/.ckeletin/pkg/bridge\"\n")
	check("")
	write(helper, "//go:build dev\n\npackage bridge\nimport _ \"example.org/tool/missing\"\n")
	check("cannot inspect public imports")
}

func TestViolation_ARCH007_PackageBoundaries(t *testing.T) {
	for _, tc := range []struct {
		path, source string
		valid        bool
	}{
		{"pkgextra/loose.go", "package loose", false},
		{"pkg/client/client.go", "package client\nimport ( _ `example.org/app/internal/ping` )", false},
		{"pkg/client/doc.go", "package client\n// example: \"example.org/app/internal/ping\"", true},
		{"pkg/with spaces/client.go", "package client", true},
	} {
		t.Run(tc.path, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, tc.path)
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
			require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main"), 0644))
			require.NoError(t, os.WriteFile(path, []byte(tc.source), 0644))
			cmd := exec.Command("bash", scriptPath(t, "validate-package-organization.sh"))
			cmd.Dir = root
			output, err := cmd.CombinedOutput()
			if tc.valid {
				require.NoError(t, err, "%s", output)
			} else {
				require.Error(t, err)
				assert.Contains(t, string(output), tc.path)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// CKSPEC-OUT-005: Output isolation from business logic
// Enforcement: validate-output-patterns.sh (script level)
// Violation: business logic uses fmt.Println directly
// ---------------------------------------------------------------------------

func TestViolation_OUT005_BusinessUsesFmtPrint(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	cleanup := writeViolationFile(t,
		"internal/ping/ckspec_violation.go",
		`package ping

import "fmt"

// Violation: business logic printing directly to stdout.
// Must use internal/ui for output.
func ckspecViolation() {
	fmt.Println("direct stdout access")
}
`)
	defer cleanup()

	output, exitCode := runCheck(t, "bash", scriptPath(t, "validate-output-patterns.sh"))
	assert.NotEqual(t, 0, exitCode,
		"validate-output-patterns.sh should fail when business logic uses fmt.Println\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-OUT-001: Three-stream output separation
// Enforcement: validate-output-patterns.sh (script level)
// Violation: business logic writes to os.Stdout directly
// ---------------------------------------------------------------------------

func TestViolation_OUT001_BusinessUsesOsStdout(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	cleanup := writeViolationFile(t,
		"internal/ping/ckspec_violation.go",
		`package ping

import "os"

// Violation: business logic writing to os.Stdout directly.
// Must use internal/ui for the Data stream.
func ckspecViolation() {
	os.Stdout.WriteString("direct stdout access")
}
`)
	defer cleanup()

	output, exitCode := runCheck(t, "bash", scriptPath(t, "validate-output-patterns.sh"))
	assert.NotEqual(t, 0, exitCode,
		"validate-output-patterns.sh should fail when business logic uses os.Stdout\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-001: Four-layer architecture
// Enforcement: go-arch-lint (linter level)
// Violation: Go file outside any declared component
// ---------------------------------------------------------------------------

func TestViolation_ARCH001_FileOutsideComponent(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	// Create a Go file in internal/ but outside any declared business package.
	// go-arch-lint with ignoreNotFoundComponents:false should flag this.
	dir, err := os.MkdirTemp(filepath.Join(projectRoot(t), "internal"), "archprobe")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })

	const name = "ckspec_violation.go"
	err = os.WriteFile(filepath.Join(dir, name), []byte("package archprobe\n"), 0644)
	require.NoError(t, err)

	output, exitCode := runCheck(t, "go-arch-lint", "check")
	require.Equal(t, 1, exitCode, "%s", output)
	assert.Contains(t, filepath.ToSlash(output), "internal/"+filepath.Base(dir)+"/"+name)
	assert.Contains(t, output, "not attached to any component")
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-006: Entry point minimality
// Enforcement: validate-command-patterns.sh (script level)
// Violation: a run* function exceeds the 35-line hard limit (the failing
// gate; whole-file size above 80 lines is advisory-only and cannot prove
// enforcement). The injected file is named ping_violation.go so the
// metadata check resolves via the parent config (ping_config.go), and it
// carries MustNewCommand/MustAddToRoot wiring — every earlier check passes,
// isolating the line-count gate as the only possible error.
// ---------------------------------------------------------------------------

func TestViolation_ARCH006_OversizedCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	var b strings.Builder
	b.WriteString(`// cmd/ping_violation.go

package cmd

import (
	"github.com/spf13/cobra"
)

var pingViolationCmd = MustNewCommand(commands.PingMetadata, runPingViolation)

func init() {
	MustAddToRoot(pingViolationCmd)
}

func runPingViolation(cmd *cobra.Command, args []string) error {
`)
	// func line + 38 padding statements + return + closing brace = 41 lines,
	// past the 35-line hard limit. Plain assignments keep the business-logic
	// heuristic (check 6) quiet so the line-count gate is the sole finding.
	for i := 0; i < 38; i++ {
		b.WriteString("\t_ = \"padding statement\"\n")
	}
	b.WriteString("\treturn nil\n}\n")

	cleanup := writeViolationFile(t, "cmd/ping_violation.go", b.String())
	defer cleanup()

	output, exitCode := runCheck(t, "bash", scriptPath(t, "validate-command-patterns.sh"))
	assert.NotEqual(t, 0, exitCode,
		"validate-command-patterns.sh must fail when a run* function exceeds the 35-line hard limit\nOutput: %s", output)
	assert.Contains(t, output,
		"ping_violation: runPingViolation() is 41 lines (target 30, hard limit 35) - move logic to internal/",
		"the failure must come from the run* line-count gate, not another check\nOutput: %s", output)
	assert.NotContains(t, output, "ping_violation: Missing metadata file",
		"the injected file must pass the metadata check so the line-count error is isolated\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-ARCH-006: Entry point minimality (whitelist escape hatch)
// Enforcement: validate-command-patterns.sh (script level)
// Violation: a bare // ckeletin:allow-custom-command marker with no
// justification. The line above is a file-path header comment, which the
// script explicitly refuses to count as a reason, and the line below is the
// package clause — so the marker carries no justification anywhere the
// script looks. The marker makes the script skip every other check for the
// file, isolating the justification error.
// ---------------------------------------------------------------------------

func TestViolation_ARCH006_MarkerWithoutJustification(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	cleanup := writeViolationFile(t,
		"cmd/ckspec_violation.go",
		`// cmd/ckspec_violation.go
// ckeletin:allow-custom-command
package cmd
`)
	defer cleanup()

	output, exitCode := runCheck(t, "bash", scriptPath(t, "validate-command-patterns.sh"))
	assert.NotEqual(t, 0, exitCode,
		"validate-command-patterns.sh must fail when the whitelist marker has no justification\nOutput: %s", output)
	assert.Contains(t, output,
		"ckspec_violation: ckeletin:allow-custom-command marker has no justification (add a short reason on or next to the marker line)",
		"the failure must come from the marker-justification check\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-TEST-003: Dependency injection over mocking
// Enforcement: Semgrep checks imports, including aliases and test packages.
func TestViolation_TEST003_MockFrameworkImport(t *testing.T) {
	if testing.Short() {
		t.Skip("requires Semgrep")
	}
	rules, err := os.ReadFile(filepath.Join(projectRoot(t), ".semgrep.yml"))
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".semgrep.yml"), rules, 0600))

	args := []string{"scan", "--metrics=off", "--config", ".semgrep.yml", "--json", "--error", "--quiet"}
	want := []string{}
	for _, tc := range mockImportCases {
		path := filepath.Join(dir, tc.path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
		source := "package fixture\nimport alias \"" + tc.module + "\"\n// import \"go.uber.org/mock/gomock\"\n"
		require.NoError(t, os.WriteFile(path, []byte(source), 0600))
		args = append(args, tc.path)
		if tc.forbidden {
			want = append(want, tc.path)
		}
	}

	scan := exec.Command("semgrep", args...)
	scan.Dir = dir
	data, err := scan.Output()
	var failure *exec.ExitError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, 1, failure.ExitCode(), "%s", failure.Stderr)
	var report struct {
		Errors  []json.RawMessage
		Results []struct {
			ID    string `json:"check_id"`
			Path  string
			Start struct{ Line int }
		}
	}
	require.NoError(t, json.Unmarshal(data, &report))
	require.Empty(t, report.Errors)
	var got []string
	for _, result := range report.Results {
		if result.ID == "ckeletin-no-mock-frameworks" {
			assert.Equal(t, 2, result.Start.Line)
			got = append(got, filepath.ToSlash(result.Path))
		}
	}
	assert.ElementsMatch(t, want, got)
}

// ---------------------------------------------------------------------------
// CKSPEC-AGENT-001: Universal agent guide
// Enforcement: test -f AGENTS.md (script level)
// Violation: AGENTS.md doesn't exist
// ---------------------------------------------------------------------------

func TestViolation_AGENT001_MissingAgentsMd(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	root := projectRoot(t)
	src := filepath.Join(root, "AGENTS.md")
	tmp := filepath.Join(root, "AGENTS.md.violation_bak")

	require.NoError(t, os.Rename(src, tmp))
	defer func() {
		os.Rename(tmp, src)
	}()

	output, exitCode := runCheck(t, "test", "-f", "AGENTS.md")
	assert.NotEqual(t, 0, exitCode,
		"test -f AGENTS.md should fail when file is missing\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// CKSPEC-CL-001: CHANGELOG.md in repository root
// Enforcement: test -f CHANGELOG.md (script level)
// Violation: CHANGELOG.md doesn't exist
// ---------------------------------------------------------------------------

func TestViolation_CL001_MissingChangelogMd(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests modify the source tree")
	}

	root := projectRoot(t)
	src := filepath.Join(root, "CHANGELOG.md")
	tmp := filepath.Join(root, "CHANGELOG.md.violation_bak")

	require.NoError(t, os.Rename(src, tmp))
	defer func() {
		os.Rename(tmp, src)
	}()

	output, exitCode := runCheck(t, "test", "-f", "CHANGELOG.md")
	assert.NotEqual(t, 0, exitCode,
		"test -f CHANGELOG.md should fail when file is missing\nOutput: %s", output)
}

// A negative test must never replace a real offline spec with its fixture.
func requireCacheUnchanged(t *testing.T) {
	t.Helper()
	path := filepath.Join(projectRoot(t), ".ckeletin", "cache", "requirements.json")
	before, err := os.ReadFile(path)
	if !os.IsNotExist(err) {
		require.NoError(t, err)
	}
	t.Cleanup(func() {
		after, readErr := os.ReadFile(path)
		if os.IsNotExist(err) {
			assert.ErrorIs(t, readErr, os.ErrNotExist, "fixture wrote the repository cache")
			return
		}
		require.NoError(t, readErr)
		assert.True(t, bytes.Equal(before, after), "fixture replaced the repository cache")
	})
}

// Copy only the inputs needed before the command loop. Corrupting the
// mapping, report or fixture cache must never change the working checkout.
func gateFixture(t *testing.T) string {
	t.Helper()
	requireCacheUnchanged(t)
	dir := t.TempDir()
	files := []string{"go.mod", "conformance/requirements.json", "conformance-mapping.yaml", "conformance-report.json", ".ckeletin/scripts/gen-conformance-report.sh"}
	var report struct {
		Requirements map[string]struct {
			Tests []string `json:"violation_tests"`
		}
	}
	data, err := os.ReadFile(filepath.Join(projectRoot(t), "conformance-report.json"))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &report))
	for _, row := range report.Requirements {
		for _, test := range row.Tests {
			file, _, _ := strings.Cut(test, "::")
			require.True(t, filepath.IsLocal(file))
			files = append(files, file)
		}
	}
	for _, file := range files {
		src, err := os.ReadFile(filepath.Join(projectRoot(t), file))
		require.NoError(t, err)
		dst := filepath.Join(dir, file)
		require.NoError(t, os.MkdirAll(filepath.Dir(dst), 0755))
		require.NoError(t, os.WriteFile(dst, src, 0644))
	}
	return dir
}

// Keep the spec independent of the mapping under test.
func checkAgainstFixture(t *testing.T, dir string) (string, int) {
	t.Helper()
	return runCheck(t, "bash", "-c", `cd "$2" || exit 1; curl() { cat conformance/requirements.json; }; source "$1"`,
		"fixture", filepath.ToSlash(scriptPath(t, "conform.sh")), filepath.ToSlash(dir))
}

// ---------------------------------------------------------------------------
// CKSPEC-ENF-005: Conformance mapping completeness
// Both the generator and the live gate must reject a missing ID.
func TestViolation_ENF005_IncompleteMapping(t *testing.T) {
	// Stop at the missing report so a complete mapping cannot recurse into
	// the declaration checks (one of which runs this test).
	t.Run("live comparison", func(t *testing.T) {
		dir := gateFixture(t)
		require.NoError(t, os.Remove(filepath.Join(dir, "conformance-report.json")))
		check := func(inject string) string {
			t.Helper()
			out, code := runCheck(t, "bash", "-c", `
cd "$2" || exit 1
curl() { cat conformance/requirements.json; }
`+inject+`
source "$1"`, "fixture", filepath.ToSlash(scriptPath(t, "conform.sh")), filepath.ToSlash(dir))
			require.NotZero(t, code, out)
			return out
		}

		// An unrelated grep failure used to masquerade as an omitted ID.
		out := check(`grep() {
    if [[ $* == *CKSPEC-UPD-003* ]]; then return 2; fi
    command grep "$@"
}`)
		assert.NotContains(t, out, "MISSING:", out)
		assert.Contains(t, out, "conformance-report.json is missing", out)

		// Even a full set of keys cannot be trusted if the reader failed.
		out = check(`yq() {
    command yq "$@" || return
    if [[ $* == *keys* ]]; then return 19; fi
}`)
		assert.Contains(t, out, "could not read requirement IDs", out)
		assert.NotContains(t, out, "MISSING:", out)
		assert.NotContains(t, out, "ENF-005: PASS", out)

		// A partial read with a successful exit also fails before comparison.
		out = check(`yq() {
    if [[ $* == *"keys | .[]"* ]]; then
        command yq "$@" | sed '/^CKSPEC-UPD-003$/d'
    else
        command yq "$@"
    fi
}`)
		assert.Contains(t, out, "could not read requirement IDs", out)
		assert.NotContains(t, out, "MISSING:", out)

		out = check(`curl() { yq -o=json '.requirements += [.requirements[0]]' conformance/requirements.json; }`)
		assert.Contains(t, out, "duplicate requirement IDs", out)
		assert.NotContains(t, out, "ENF-005: PASS", out)

		edit := exec.Command("yq", "-i", `.requirements["CKSPEC-EXTRA-001"] = .requirements["CKSPEC-UPD-003"] | del(.requirements["CKSPEC-UPD-003"])`, "conformance-mapping.yaml")
		edit.Dir = dir
		require.NoError(t, edit.Run())
		out = check("")
		assert.Contains(t, out, "MISSING: CKSPEC-UPD-003", out)
		assert.Contains(t, out, "UNKNOWN: CKSPEC-EXTRA-001", out)
		assert.NotContains(t, out, "ENF-005: PASS", out)
	})

	root := gateFixture(t)
	cmd := exec.Command("yq", "-i", `del(.requirements["CKSPEC-CL-007"])`, "conformance-mapping.yaml")
	cmd.Dir = root
	require.NoError(t, cmd.Run())

	gen := exec.Command("bash", ".ckeletin/scripts/gen-conformance-report.sh")
	gen.Dir = root
	var diagnostic bytes.Buffer
	gen.Stderr = &diagnostic
	published, err := gen.Output()
	require.Error(t, err, "the generator accepted an incomplete mapping")
	assert.Empty(t, published)
	assert.Contains(t, diagnostic.String(), "CKSPEC-CL-007")

	output, exitCode := checkAgainstFixture(t, root)
	assert.NotEqual(t, 0, exitCode,
		"conform.sh should fail when a requirement is missing from mapping\nOutput: %s", output)
	assert.Contains(t, output, "MISSING",
		"conform.sh should report the missing requirement\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// The target manifest must be trustworthy even when the mapping is unchanged.
func TestGeneratorRequiresTargetManifest(t *testing.T) {
	for _, tc := range []struct{ field, expression, diagnostic string }{
		{"version", `.spec_version = "0.0.0"`, "version or digest"},
		{"digest", `.content_sha256 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"`, "version or digest"},
		{"duplicate", `.requirements += [.requirements[0]]`, "requirement IDs"},
		{"extra mapping", `del(.requirements[0])`, "Unknown requirements"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			root := gateFixture(t)
			edit := exec.Command("yq", "-o=json", "-i", tc.expression, "conformance/requirements.json")
			edit.Dir = root
			require.NoError(t, edit.Run())
			gen := exec.Command("bash", ".ckeletin/scripts/gen-conformance-report.sh")
			gen.Dir = root
			var diagnostic bytes.Buffer
			gen.Stderr = &diagnostic
			data, err := gen.Output()
			require.Error(t, err)
			assert.Empty(t, data)
			assert.Contains(t, diagnostic.String(), tc.diagnostic)
		})
	}
}

// CKSPEC-ENF-006: Violation tests for enforcement claims
// Exercise the real gate without recursively running the repository checks.
func TestViolation_ENF006_MissingViolationTestFlagged(t *testing.T) {
	checkDeclaration(t, "1.0.0", "declared", "", false)
}

// ---------------------------------------------------------------------------
// CKSPEC-ENF-007: Automatic feedback signals
func TestViolation_ENF007_FeedbackSignalsProduced(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "conformance"), 0700))
	manifest := `{"spec_version":"1.0.0","content_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","requirements":[{"id":"A"},{"id":"B"},{"id":"C"},{"id":"D"}]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "conformance", "requirements.json"), []byte(manifest), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "test"), []byte("fixture"), 0600))
	mapping := filepath.Join(dir, "mapping.yaml")
	require.NoError(t, os.WriteFile(mapping, []byte(`spec_version: "1.0.0"
spec_sha256: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
requirements:
  A: {enforcement_level: script, violation_evidence: design.md}
  B: {enforcement_level: structural, checks: [check], violation_tests: [test]}
  C: {enforcement_level: compile-time, checks: [check], violation_tests: [test]}
  D: {enforcement_level: honor-system, checks: [check]}
`), 0600))
	cmd := exec.Command("bash", filepath.ToSlash(scriptPath(t, "gen-conformance-report.sh")), "mapping.yaml")
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	require.NoError(t, err, string(data))
	var report struct {
		Feedback []struct {
			ID      string
			Signals []string
		}
	}
	require.NoError(t, json.Unmarshal(data, &report))
	require.Len(t, report.Feedback, 2)
	assert.Equal(t, "A", report.Feedback[0].ID)
	assert.Equal(t, []string{"missing-check", "review-enforcement", "missing-violation-test"}, report.Feedback[0].Signals)
	assert.Equal(t, "D", report.Feedback[1].ID)
	assert.Equal(t, []string{"review-enforcement"}, report.Feedback[1].Signals)

	checkDeclaration(t, "1.0.0", "declared", "'   '", false)
}

// ---------------------------------------------------------------------------
// Conformance tooling integrity: the mapping MUST be valid YAML.
// Enforcement: conform.sh parses conformance-mapping.yaml with yq and fails the
// build — and therefore the release gate (CKSPEC-ENF-009) — if it does not parse.
// This guards the conform.sh parser itself (not a spec requirement): before this
// gate existed, a lenient text scan silently tolerated an invalid-YAML mapping
// (e.g. a check string with an unescaped regex backslash), so a broken mapping
// could pass conformance. Violation: an unparseable mapping must be rejected.
// ---------------------------------------------------------------------------

func TestViolation_ConformMapping_InvalidYAMLRejected(t *testing.T) {
	root := gateFixture(t)
	mappingPath := filepath.Join(root, "conformance-mapping.yaml")

	original, err := os.ReadFile(mappingPath)
	require.NoError(t, err)

	// Append a top-level scalar with an invalid YAML escape (\q). This is the
	// same defect class as a regex check written as a plain double-quoted string
	// ("...\.foo"): valid to a text scan, rejected by any real YAML parser.
	violated := string(original) + "\nbroken_invalid_yaml: \"x\\q\"\n"
	require.NoError(t, os.WriteFile(mappingPath, []byte(violated), 0644))

	output, exitCode := checkAgainstFixture(t, root)

	assert.NotEqual(t, 0, exitCode,
		"conform.sh must fail when the mapping is not valid YAML\nOutput: %s", output)
	assert.Contains(t, output, "not valid YAML",
		"conform.sh must report the YAML parse failure\nOutput: %s", output)
	// The gate must run before the check loop so a broken mapping exits cheaply
	// and never re-invokes the conformance suite (recursion-free, like ENF-005).
	assert.NotContains(t, output, "Running checks",
		"the YAML gate must fail fast, before running any checks\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// Conformance tooling integrity: yq must be mikefarah/yq v4 (Go).
// Enforcement: conform.sh probes strenv() — a mikefarah-only function it relies
// on for safe field access — and fails with a clear message if the yq on PATH is
// the unrelated Python yq (kislyuk), instead of a cryptic mid-run strenv error.
// Violation: a non-mikefarah yq earlier on PATH must be rejected up front.
// ---------------------------------------------------------------------------

func TestViolation_ConformMapping_NonMikefarahYqRejected(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests shell out to conform.sh")
	}

	root := projectRoot(t)

	// A stand-in "yq" that parses ('.' succeeds) but lacks strenv (any other
	// invocation fails) — the observable behaviour of the Python yq for our use.
	fakeBin := t.TempDir()
	fakeYq := "#!/bin/sh\n" +
		"if [ \"$1\" = \".\" ]; then exit 0; fi\n" +
		"echo 'yq (python stand-in): unknown function strenv' >&2\nexit 1\n"
	require.NoError(t, os.WriteFile(filepath.Join(fakeBin, "yq"), []byte(fakeYq), 0755))

	cmd := exec.Command("bash", scriptPath(t, "conform.sh"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	output := string(out)

	require.Error(t, err, "conform.sh must fail when yq is not mikefarah/yq\nOutput: %s", output)
	assert.Contains(t, output, "not mikefarah/yq",
		"conform.sh must report the wrong yq variant clearly\nOutput: %s", output)
	assert.NotContains(t, output, "Running checks",
		"the yq-variant gate must fail fast, before running any checks\nOutput: %s", output)
}

// ---------------------------------------------------------------------------
// Conformance tooling integrity: the published report MUST match the mapping.
// Enforcement: conform.sh regenerates conformance-report.json from the mapping
// (gen-conformance-report.sh) and fails — and so does the release gate — if the
// committed report has drifted. This keeps the machine-readable report (which the
// spec repo aggregates instead of hand-authoring conformance/ckeletin-go.yaml)
// truthful. Violation: a stale committed report must be rejected.
// ---------------------------------------------------------------------------

func TestViolation_ConformReport_OutOfSyncRejected(t *testing.T) {
	root := gateFixture(t)
	reportPath := filepath.Join(root, "conformance-report.json")

	// Corrupt the copied report so it no longer matches the mapping.
	require.NoError(t, os.WriteFile(reportPath, []byte("{\"summary\": {\"met\": 999}}\n"), 0644))

	output, exitCode := checkAgainstFixture(t, root)

	assert.NotEqual(t, 0, exitCode,
		"conform.sh must fail when conformance-report.json is out of sync\nOutput: %s", output)
	assert.Contains(t, output, "out of sync",
		"conform.sh must report the report drift\nOutput: %s", output)
	assert.NotContains(t, output, "Running checks",
		"the report-sync guard must fail fast, before running any checks\nOutput: %s", output)
}

// Run the actual catalog check on a temporary fixture to avoid recursive
// conformance runs and deleting files in the working tree.
func TestViolation_AGENT006_CatalogCommandRemoved(t *testing.T) {
	raw, code := runCheck(t, "yq", `.requirements["CKSPEC-AGENT-006"].checks[0]`, "conformance-mapping.yaml")
	require.Zero(t, code)
	check := strings.TrimSpace(raw)
	require.Equal(t, "test -f cmd/catalog.go", check)
	dir := t.TempDir()
	run := func() error {
		cmd := exec.Command("bash", "-c", check) //nolint:gosec // command checked against expected literal above
		cmd.Dir = dir
		return cmd.Run()
	}
	require.NoError(t, os.Mkdir(filepath.Join(dir, "cmd"), 0755))
	file := filepath.Join(dir, "cmd", "catalog.go")
	require.NoError(t, os.WriteFile(file, []byte("package cmd\n"), 0644))
	require.NoError(t, run())
	require.NoError(t, os.Remove(file))
	require.Error(t, run())
}

// ---------------------------------------------------------------------------
// CKSPEC-AGENT-002: No provider-specific content in universal guide
// Enforcement: grep-level conform check (script level) — provider names in
// AGENTS.md are rejected unless the line is a provider-file reference or
// cross-reference (CLAUDE.md, .cursorrules, copilot-instructions.md, ...).
// Violation: a provider-specific instruction line must be caught.
// The check runs against a doctored COPY of AGENTS.md in a temp dir, so this
// test neither mutates the real guide nor re-runs conform.sh (no recursion).
// ---------------------------------------------------------------------------

func TestViolation_AGENT002_ProviderInstructionCaught(t *testing.T) {
	if testing.Short() {
		t.Skip("violation tests shell out to the conform check")
	}

	root := projectRoot(t)

	// Pull the AGENT-002 check from the mapping (SSOT) so this test exercises
	// the exact command conform.sh runs, not a re-implementation of it.
	rawCheck, exitCode := runCheck(t, "yq",
		`.requirements["CKSPEC-AGENT-002"].checks[0] // ""`,
		filepath.Join(root, "conformance-mapping.yaml"))
	require.Equal(t, 0, exitCode, "yq must read the mapping")
	checkCmd := strings.TrimSpace(rawCheck)
	require.NotEmpty(t, checkCmd,
		"CKSPEC-AGENT-002 must declare a grep-level check in the mapping")

	agents, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	require.NoError(t, err)

	// runAgainst runs the mapping's check in a temp dir holding the given
	// AGENTS.md content, returning the check's exit code.
	// `bash -c` is deliberate and safe here: checkCmd comes from the repo's
	// own conformance-mapping.yaml (developer-controlled, allowlisted), and
	// conform.sh executes the very same string the very same way.
	runAgainst := func(t *testing.T, content []byte) int {
		t.Helper()
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "AGENTS.md"), content, 0644))
		cmd := exec.Command("bash", "-c", checkCmd) //nolint:gosec // repo-controlled check from the mapping, mirrors conform.sh
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			exitErr, ok := err.(*exec.ExitError)
			require.True(t, ok, "failed to run AGENT-002 check: %v (output: %s)", err, out)
			return exitErr.ExitCode()
		}
		return 0
	}

	assert.Equal(t, 0, runAgainst(t, agents),
		"the AGENT-002 check must pass on the current AGENTS.md")

	violated := append(append([]byte{}, agents...),
		[]byte("\nClaude should always run `task check` before committing.\n")...)
	assert.NotEqual(t, 0, runAgainst(t, violated),
		"the AGENT-002 check must catch a provider-specific instruction line")
}

// TestViolation_ENF008_AnchorResolution proves the ENF-008 anchor-resolution
// gate flags a dangling violation_test anchor — the regression guard for #15
// (issue #127). It exercises the real shell helper
// .ckeletin/scripts/lib/anchor.sh::anchor_resolve against fixtures, so it tests
// the actual gate logic (not a copy) and never invokes conform.sh — no
// recursion. anchor_resolve appends to the same FAIL_FILE the "met but
// unanchored" gate uses, which conform turns into a non-zero exit.
func TestViolation_ENF008_AnchorResolution(t *testing.T) {
	lib := filepath.Join(projectRoot(t), ".ckeletin", "scripts", "lib", "anchor.sh")
	require.FileExists(t, lib)

	dir := t.TempDir()
	fixture := filepath.Join(dir, "fixture.go")
	require.NoError(t, os.WriteFile(fixture,
		[]byte("package x\nfunc TestReal(t *T) {}\nfunc (s *S) TestMethod(t *T) {}\n"), 0o644))

	// run sources anchor.sh, calls anchor_resolve on the anchor, and returns
	// what was recorded to the fail file (empty == resolved, no failure).
	// Values are passed as bash positional args ($1/$2/$3), never interpolated
	// into the script string — no shell-injection surface.
	const script = `source "$1"; anchor_resolve "$2" "$3" REQ`
	run := func(anchor string) string {
		ff := filepath.Join(dir, "fail")
		_ = os.Remove(ff)
		out, err := exec.Command("bash", "-c", script, "_", lib, anchor, ff).CombinedOutput()
		require.NoError(t, err, "anchor_resolve must not error: %s", out)
		require.Empty(t, strings.TrimSpace(string(out)),
			"anchor_resolve records to the fail file, not stdout")
		b, _ := os.ReadFile(ff)
		return string(b)
	}

	// Resolving anchors record nothing.
	assert.Empty(t, run(fixture+"::TestReal"), "existing free function resolves")
	assert.Empty(t, run(fixture+"::TestMethod"), "method-style test resolves")
	assert.Empty(t, run(fixture), "bare existing file (no symbol) resolves")

	// Dangling anchors are flagged as such — the regression the gate exists to catch.
	assert.Contains(t, run(filepath.Join(dir, "missing.go")+"::TestReal"), "file not found",
		"missing file must be flagged dangling")
	assert.Contains(t, run(fixture+"::TestGone"), "not found",
		"missing symbol must be flagged dangling")
	assert.Contains(t, run(fixture+"::"), "empty symbol",
		"empty symbol after :: must be flagged dangling")
}
