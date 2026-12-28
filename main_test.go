// main_test.go

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/config"
	"github.com/peiman/ckeletin-go/.ckeletin/pkg/output"
	"github.com/peiman/ckeletin-go/cmd"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Env vars guarding the subprocess branches of the run()-level E2E tests.
// These live in package main (not cmd) because they assert on the error
// envelope that run() itself renders — the part no cmd-package test can see.
const (
	jsonInitErrorRunEnv   = "CKELETIN_TEST_JSON_INIT_ERROR_RUN"
	auditOpenFailRunEnv   = "CKELETIN_TEST_AUDIT_OPEN_FAIL_RUN"
	auditOpenFailPathEnv  = "CKELETIN_TEST_AUDIT_OPEN_FAIL_PATH"
	defaultAuditRunEnv    = "CKELETIN_TEST_DEFAULT_AUDIT_RUN"
	defaultAuditOffEnv    = "CKELETIN_TEST_DEFAULT_AUDIT_OFF"
	defaultAuditBadDirEnv = "CKELETIN_TEST_DEFAULT_AUDIT_BAD_DIR"
)

// isolateSubprocessEnv builds the environment for a re-exec subprocess with
// HOME and XDG_CONFIG_HOME pointing into dir, so a developer's real
// ~/.config/<app>/config.yaml can never leak into the test. os/exec keeps the
// LAST value for duplicate keys, so appending overrides the inherited ones.
func isolateSubprocessEnv(dir string, extra ...string) []string {
	env := append(os.Environ(),
		"HOME="+dir,
		"XDG_STATE_HOME="+filepath.Join(dir, "state"),
		"LOCALAPPDATA="+filepath.Join(dir, "state"),
		"XDG_CONFIG_HOME="+filepath.Join(dir, ".config"),
	)
	return append(env, extra...)
}

// unknownCommandRunEnv selects the subprocess that executes an unknown command.
const unknownCommandRunEnv = "CKELETIN_TEST_UNKNOWN_COMMAND_RUN"

// TestRun_UnknownCommandTextIsOnlyTheErrorLine guards usage errors that never
// reach PersistentPreRunE. Text mode must print exactly one Error line and
// must not add a raw zerolog JSON line from the default logger.
func TestRun_UnknownCommandTextIsOnlyTheErrorLine(t *testing.T) {
	if os.Getenv(unknownCommandRunEnv) == "1" {
		cmd.RootCmd.SetArgs([]string{"nosuch"})
		os.Exit(run())
	}

	home := t.TempDir()
	proc := exec.Command(os.Args[0], "-test.run=^TestRun_UnknownCommandTextIsOnlyTheErrorLine$")
	proc.Dir = home
	proc.Env = isolateSubprocessEnv(home, unknownCommandRunEnv+"=1")
	var stdout, stderr bytes.Buffer
	proc.Stdout = &stdout
	proc.Stderr = &stderr

	err := proc.Run()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, "stdout: %s\nstderr: %s", stdout.String(), stderr.String())
	assert.NotEqual(t, 0, exitErr.ExitCode())
	assert.Empty(t, stdout.String())
	assert.Equal(t, "Error: unknown command \"nosuch\" for \"ckeletin-go\"\n", stderr.String())
}

// outputFormatEnvVarUnderTest derives the environment variable viper maps to
// config.KeyAppOutputFormat (SetEnvPrefix + the "." -> "_" key replacer).
func outputFormatEnvVarUnderTest() string {
	return cmd.EnvPrefix() + "_" + strings.ToUpper(strings.ReplaceAll(config.KeyAppOutputFormat, ".", "_"))
}

// TestRun_JSONModeInitError_EmitsErrorEnvelope guards the init-error contract
// for JSON mode that is NOT flag-driven only: when configuration loading
// fails, run() must already know it is in JSON mode so stdout carries exactly
// one error envelope and stderr stays silent — no raw pre-init logs, no plain
// "Error:" text. Pins the EARLY output-mode resolution site (flag OR env):
// remove it and main.go falls back to the text error path because the
// post-initConfig viper read never happens on this error path.
func TestRun_JSONModeInitError_EmitsErrorEnvelope(t *testing.T) {
	if mode := os.Getenv(jsonInitErrorRunEnv); mode != "" {
		// SUBPROCESS BRANCH: ping against an invalid config file; JSON mode
		// comes from the env var or the --output flag depending on the mode.
		args := []string{"ping"}
		if mode == "flag" {
			args = append(args, "--output", "json")
		}
		cmd.RootCmd.SetArgs(args)
		os.Exit(run())
	}

	tests := []struct {
		name     string
		mode     string
		extraEnv []string
	}{
		{
			name:     "env-driven JSON mode",
			mode:     "env",
			extraEnv: []string{outputFormatEnvVarUnderTest() + "=json"},
		},
		{
			name: "flag-driven JSON mode",
			mode: "flag",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP PHASE
			home := t.TempDir()
			configDir := filepath.Join(home, ".config", cmd.RootCmd.Name())
			require.NoError(t, os.MkdirAll(configDir, 0o700), "failed to create config dir")
			require.NoError(t, os.WriteFile(filepath.Join(configDir, "config.yaml"),
				[]byte("app:\n  log_level: NOT_A_LEVEL\n"), 0o600),
				"failed to write invalid config file")

			proc := exec.Command(os.Args[0], "-test.run=^TestRun_JSONModeInitError_EmitsErrorEnvelope$")
			proc.Dir = home
			proc.Env = isolateSubprocessEnv(home,
				append([]string{jsonInitErrorRunEnv + "=" + tt.mode}, tt.extraEnv...)...)
			var stdout, stderr bytes.Buffer
			proc.Stdout = &stdout
			proc.Stderr = &stderr

			// EXECUTION PHASE
			err := proc.Run()

			// ASSERTION PHASE
			var exitErr *exec.ExitError
			require.ErrorAs(t, err, &exitErr,
				"invalid config must exit non-zero\nstdout: %s\nstderr: %s", stdout.String(), stderr.String())
			assert.Equal(t, 1, exitErr.ExitCode(), "init failure must exit 1")

			var envelope output.JSONEnvelope
			require.NoError(t, json.Unmarshal(stdout.Bytes(), &envelope),
				"stdout must carry exactly one JSON error envelope, got: %s", stdout.String())
			assert.Equal(t, "error", envelope.Status)
			require.NotNil(t, envelope.Error, "error envelope must carry the error")
			assert.Contains(t, envelope.Error.Message, "configuration validation failed",
				"envelope must surface the config validation failure")

			assert.Empty(t, stderr.String(),
				"stderr must stay silent in JSON mode even when init fails (no raw logs, no Error: text)")
		})
	}
}

// TestRun_AuditOpenFailure_FailsClosed guards the audit-trail contract end to
// end: when file logging is explicitly enabled but the log file cannot be
// opened, the command must FAIL — never exit 0 with a success envelope and a
// silently missing audit file. JSON mode gets a proper error envelope on
// stdout with a silent stderr; text mode fails with the error on stderr.
func TestRun_AuditOpenFailure_FailsClosed(t *testing.T) {
	if mode := os.Getenv(auditOpenFailRunEnv); mode != "" {
		// SUBPROCESS BRANCH: enable file logging against an unopenable path.
		args := []string{
			"ping",
			"--log-file-enabled",
			"--log-file-path", os.Getenv(auditOpenFailPathEnv),
		}
		args = append(args, "--output", mode)
		cmd.RootCmd.SetArgs(args)
		os.Exit(run())
	}

	tests := []struct {
		name string
		mode string
	}{
		{name: "JSON mode emits error envelope", mode: "json"},
		{name: "text mode fails with error on stderr", mode: "text"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP PHASE
			home := t.TempDir()
			// A file where a directory is needed makes MkdirAll fail without
			// requiring root-only filesystem states.
			blocker := filepath.Join(t.TempDir(), "blocker")
			require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600),
				"failed to create blocker file")
			badPath := filepath.Join(blocker, "sub", "audit.log")

			proc := exec.Command(os.Args[0], "-test.run=^TestRun_AuditOpenFailure_FailsClosed$")
			proc.Dir = home
			proc.Env = isolateSubprocessEnv(home,
				auditOpenFailRunEnv+"="+tt.mode,
				auditOpenFailPathEnv+"="+badPath,
			)
			var stdout, stderr bytes.Buffer
			proc.Stdout = &stdout
			proc.Stderr = &stderr

			// EXECUTION PHASE
			err := proc.Run()

			// ASSERTION PHASE
			var exitErr *exec.ExitError
			require.ErrorAs(t, err, &exitErr,
				"unopenable audit log must exit non-zero, not silently succeed\nstdout: %s\nstderr: %s",
				stdout.String(), stderr.String())
			assert.Equal(t, 1, exitErr.ExitCode(), "audit open failure must exit 1")
			assert.NoFileExists(t, badPath, "the audit file genuinely cannot exist")

			if tt.mode == "json" {
				var envelope output.JSONEnvelope
				require.NoError(t, json.Unmarshal(stdout.Bytes(), &envelope),
					"stdout must carry exactly one JSON error envelope, got: %s", stdout.String())
				assert.Equal(t, "error", envelope.Status)
				require.NotNil(t, envelope.Error, "error envelope must carry the error")
				assert.Contains(t, envelope.Error.Message, "log file",
					"envelope must identify the log file as the failure")
				assert.Empty(t, stderr.String(), "stderr must stay silent in JSON mode")
			} else {
				assert.Empty(t, stdout.String(), "text mode must not print success output")
				assert.Contains(t, stderr.String(), "Error:",
					"text mode must report the failure on stderr")
				assert.Contains(t, stderr.String(), "log file",
					"text mode error must identify the log file as the failure")
			}
		})
	}
}

// dropEnv removes keys so a developer shell cannot override the case under test.
func dropEnv(env []string, keys ...string) []string {
	out := make([]string, 0, len(env))
next:
	for _, item := range env {
		for _, key := range keys {
			if strings.HasPrefix(item, key+"=") {
				continue next
			}
		}
		out = append(out, item)
	}
	return out
}

func TestRun_DefaultAuditFile(t *testing.T) {
	if os.Getenv(defaultAuditRunEnv) == "1" {
		args := []string{"ping", "--log-level", "error"}
		if os.Getenv(defaultAuditOffEnv) == "1" {
			args = append(args, "--log-file-enabled=false")
		}
		cmd.RootCmd.SetArgs(args)
		os.Exit(run())
	}

	logName := filepath.Join("state", "ckeletin-go", "logs", "app.log")
	envKeys := []string{
		cmd.EnvPrefix() + "_APP_LOG_FILE_ENABLED",
		cmd.EnvPrefix() + "_APP_LOG_FILE_PATH",
	}

	t.Run("fresh command", func(t *testing.T) {
		home := t.TempDir()
		// A caller can have its own file named logs, even on a writable volume.
		require.NoError(t, os.WriteFile(filepath.Join(home, "logs"), []byte("caller"), 0o600))
		proc := exec.Command(os.Args[0], "-test.run=^TestRun_DefaultAuditFile$")
		proc.Dir = home
		proc.Env = dropEnv(isolateSubprocessEnv(home, defaultAuditRunEnv+"=1"), envKeys...)
		var stdout, stderr bytes.Buffer
		proc.Stdout = &stdout
		proc.Stderr = &stderr

		require.NoError(t, proc.Run(), "stdout: %s\nstderr: %s", stdout.String(), stderr.String())

		file := filepath.Join(home, logName)
		info, err := os.Stat(file)
		require.NoError(t, err, "a fresh command must create the audit log")
		if runtime.GOOS != "windows" {
			dirInfo, dirErr := os.Stat(filepath.Dir(file))
			require.NoError(t, dirErr)
			assert.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm(), "log directory")
			assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "log file")
		}
	})

	t.Run("explicit false", func(t *testing.T) {
		home := t.TempDir()
		proc := exec.Command(os.Args[0], "-test.run=^TestRun_DefaultAuditFile$")
		proc.Dir = home
		proc.Env = dropEnv(isolateSubprocessEnv(home,
			defaultAuditRunEnv+"=1",
			defaultAuditOffEnv+"=1",
		), envKeys...)
		var stdout, stderr bytes.Buffer
		proc.Stdout = &stdout
		proc.Stderr = &stderr

		require.NoError(t, proc.Run(), "stdout: %s\nstderr: %s", stdout.String(), stderr.String())
		assert.NoFileExists(t, filepath.Join(home, logName))
	})
}

func TestRun_DefaultAuditUnwritable(t *testing.T) {
	if mode := os.Getenv(defaultAuditBadDirEnv); mode != "" {
		args := []string{"ping"}
		args = append(args, "--output", mode)
		cmd.RootCmd.SetArgs(args)
		os.Exit(run())
	}

	for _, mode := range []string{"json", "text"} {
		t.Run(mode, func(t *testing.T) {
			home := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(home, "state"), []byte("x"), 0o600))

			proc := exec.Command(os.Args[0], "-test.run=^TestRun_DefaultAuditUnwritable$")
			proc.Dir = home
			proc.Env = dropEnv(isolateSubprocessEnv(home, defaultAuditBadDirEnv+"="+mode),
				cmd.EnvPrefix()+"_APP_LOG_FILE_ENABLED",
				cmd.EnvPrefix()+"_APP_LOG_FILE_PATH",
			)
			var stdout, stderr bytes.Buffer
			proc.Stdout = &stdout
			proc.Stderr = &stderr

			err := proc.Run()

			var exitErr *exec.ExitError
			require.ErrorAs(t, err, &exitErr,
				"unwritable audit directory must exit non-zero\nstdout: %s\nstderr: %s",
				stdout.String(), stderr.String())
			assert.Equal(t, 1, exitErr.ExitCode())
			assert.NotContains(t, stdout.String(), "panic")
			assert.NotContains(t, stderr.String(), "panic")
			if mode == "json" {
				var envelope output.JSONEnvelope
				require.NoError(t, json.Unmarshal(stdout.Bytes(), &envelope), stdout.String())
				assert.Equal(t, "error", envelope.Status)
				require.NotNil(t, envelope.Error)
				assert.Contains(t, envelope.Error.Message, "log file")
				assert.Empty(t, stderr.String())
				assert.Equal(t, 1, strings.Count(stdout.String(), `"status"`))
			} else {
				assert.Contains(t, stderr.String(), "log file")
			}
		})
	}
}

func TestMainFunction(t *testing.T) {
	// Define test cases
	tests := []struct {
		name     string
		cmd      string
		cmdError error
		wantCode int
	}{
		{
			name:     "Success scenario",
			cmd:      "success",
			cmdError: nil,
			wantCode: 0,
		},
		{
			name:     "Failure scenario",
			cmd:      "fail",
			cmdError: fmt.Errorf("simulated failure"),
			wantCode: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP PHASE
			// Save the original RootCmd
			originalRoot := cmd.RootCmd
			// Create a test root command
			testRoot := &cobra.Command{Use: "test"}
			// Replace global RootCmd with our test root
			cmd.RootCmd = testRoot
			// Restore after the test
			defer func() { cmd.RootCmd = originalRoot }()

			// Add a dummy command with the specified behavior
			testRoot.AddCommand(&cobra.Command{
				Use: tt.cmd,
				RunE: func(cmd *cobra.Command, args []string) error {
					return tt.cmdError
				},
			})

			// Set command arguments
			testRoot.SetArgs([]string{tt.cmd})

			// EXECUTION PHASE
			code := run()

			// ASSERTION PHASE
			if code != tt.wantCode {
				t.Errorf("expected exit code %d, got %d", tt.wantCode, code)
			}
		})
	}
}

func TestRun_JSONMode_Error(t *testing.T) {
	originalRoot := cmd.RootCmd
	defer func() { cmd.RootCmd = originalRoot }()

	output.SetOutputMode("json")
	output.SetCommandName("fail")
	defer func() {
		output.SetOutputMode("")
		output.SetCommandName("")
	}()

	testRoot := &cobra.Command{Use: "test", SilenceErrors: true}
	testRoot.AddCommand(&cobra.Command{
		Use: "fail",
		RunE: func(c *cobra.Command, args []string) error {
			return fmt.Errorf("simulated failure")
		},
	})
	testRoot.SetArgs([]string{"fail"})
	cmd.RootCmd = testRoot

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	code := run()

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)

	assert.Equal(t, 1, code)

	var envelope output.JSONEnvelope
	err := json.Unmarshal(buf.Bytes(), &envelope)
	assert.NoError(t, err, "stdout should contain valid JSON, got: %s", buf.String())
	assert.Equal(t, "error", envelope.Status)
	assert.NotNil(t, envelope.Error)
	assert.Contains(t, envelope.Error.Message, "simulated failure")
}

// ARCH-006 guards both halves of startup. A small main can still hide work in run or init.
func TestEntryOnlyBootstraps(t *testing.T) {
	source, err := os.ReadFile("main.go")
	require.NoError(t, err)
	module, err := exec.Command("go", "list", "-f", "{{.Module.Path}}", ".").Output()
	require.NoError(t, err)
	require.True(t, bootstrapOnly(string(source), strings.TrimSpace(string(module))),
		"ARCH-006: main.go should only execute the root command and forward its status")
}

func TestEntryRejectsExtraWork(t *testing.T) {
	const source = `package main
import ("os"; "app/cmd"; "app/.ckeletin/pkg/output")
// A comment is harmless.
func run() int { return output.Execute(cmd.RootCmd) }
func main() { os.Exit(run()) }
`
	require.True(t, bootstrapOnly(source, "app"))
	for _, edit := range [][2]string{
		{"return output", "_ = 20 * 25 / 100; return output"},
		{"os.Exit", `_ = os.Getenv("MODE") == "fast"; os.Exit`},
		{"run())", "run() + 1)"},
		{"func main()", "func init() {}\nfunc main()"},
		{"app/cmd", "other/cmd"},
	} {
		assert.False(t, bootstrapOnly(strings.Replace(source, edit[0], edit[1], 1), "app"), edit[1])
	}
}

// Compare parsed declarations without comments or source positions. Module paths
// follow the application name chosen during initialization.
func bootstrapOnly(source, module string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", source, parser.SkipObjectResolution)
	if err != nil || file.Name.Name != "main" {
		return false
	}
	var imports, functions []string
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || spec.Name != nil {
			return false
		}
		imports = append(imports, path)
	}
	for _, decl := range file.Decls {
		if group, ok := decl.(*ast.GenDecl); ok && group.Tok == token.IMPORT {
			continue
		}
		var buf bytes.Buffer
		if err := format.Node(&buf, token.NewFileSet(), decl); err != nil {
			return false
		}
		functions = append(functions, buf.String())
	}
	want := []string{"os", module + "/cmd", module + "/.ckeletin/pkg/output"}
	slices.Sort(want)
	slices.Sort(imports)
	slices.Sort(functions)
	return slices.Equal(imports, want) && slices.Equal(functions, []string{
		"func main() {\n\tos.Exit(run())\n}",
		"func run() int {\n\treturn output.Execute(cmd.RootCmd)\n}",
	})
}

// Exercise package initialization with a broken embedded overlay, before
// run() or a test can replace any in-memory defaults.
func TestRun_UnknownProjectDefault(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a CLI with a different embedded project file")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "defaults.toml")
	require.NoError(t, os.WriteFile(path, []byte("[defaults]\nunknown_project_option = true\n"), 0o600))
	overlay := filepath.Join(dir, "overlay.json")
	data, err := json.Marshal(map[string]map[string]string{
		"Replace": {"internal/projectdefaults/ckeletin-project.toml": path},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(overlay, data, 0o600))
	binary := filepath.Join(dir, "demo.exe")
	out, err := exec.Command("go", "build", "-overlay", overlay, "-o", binary, ".").CombinedOutput()
	require.NoError(t, err, "%s", out)

	proc := exec.Command(binary, "--output", "json", "ping")
	proc.Dir, proc.Env = dir, isolateSubprocessEnv(dir)
	stdout, err := proc.Output()
	var failure *exec.ExitError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, 1, failure.ExitCode(), "%s", failure.Stderr)
	assert.Empty(t, failure.Stderr)
	var envelope output.JSONEnvelope
	require.NoError(t, json.Unmarshal(stdout, &envelope))
	assert.Equal(t, "error", envelope.Status)
	require.NotNil(t, envelope.Error)
	assert.Contains(t, envelope.Error.Message, "unknown_project_option")

	help := exec.Command(binary, "--help")
	help.Dir, help.Env = dir, isolateSubprocessEnv(dir)
	out, err = help.CombinedOutput()
	require.NoError(t, err, "%s", out)
	assert.Contains(t, string(out), "Usage:")
}
