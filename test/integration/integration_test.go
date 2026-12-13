// test/integration/integration_test.go
//
// Integration tests for full command execution
//
// These tests execute actual commands end-to-end to verify:
// - Complete command workflows
// - Flag parsing and precedence
// - Configuration loading
// - Output generation
// - Exit codes

package integration

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var binaryPath string

// getExitCode extracts the exit code from a command execution error.
// Returns 0 if err is nil, the exit code if err is an ExitError, or -1 otherwise.
func getExitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return -1
}

// TestMain builds the binary before running tests
func TestMain(m *testing.M) {
	// A git hook run from a worktree (pre-push runs these tests) exports
	// GIT_DIR, GIT_INDEX_FILE and the rest of GIT_*, pointing at the calling
	// repository. Every git, task and scaffold subprocess below inherits them
	// and then acts on that repository instead of its temp directory: it
	// rewrote the index, staged files and set core.bare=true on a real
	// checkout. Clear them once for the whole package; gitCmd stays as a
	// second guard for git calls.
	for _, kv := range os.Environ() {
		if name, _, ok := strings.Cut(kv, "="); ok && strings.HasPrefix(name, "GIT_") {
			_ = os.Unsetenv(name)
		}
	}

	// Build the binary with platform-specific name
	binaryName := "ckeletin-go-test"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}

	// Focused checks and coverage can run concurrently in the same checkout.
	dir, err := os.MkdirTemp("", "integration-cli-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create test directory: %v\n", err)
		os.Exit(1)
	}
	binaryPath = filepath.Join(dir, binaryName)
	cmd := exec.Command("go", "build", "-o", binaryPath, "../../main.go")
	if err := cmd.Run(); err != nil {
		_ = os.RemoveAll(dir)
		fmt.Fprintf(os.Stderr, "Failed to build test binary: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	_ = os.RemoveAll(dir)

	os.Exit(code)
}

func TestPingCommand(t *testing.T) {
	tests := []struct {
		name               string
		args               []string
		wantExitCode       int
		wantOutputContains string
	}{
		{
			name:               "Default ping",
			args:               []string{"ping"},
			wantExitCode:       0,
			wantOutputContains: "Pong",
		},
		{
			name:               "Ping with custom message",
			args:               []string{"ping", "--message", "Hello World"},
			wantExitCode:       0,
			wantOutputContains: "Hello World",
		},
		{
			name:               "Ping with color flag",
			args:               []string{"ping", "--color", "green"},
			wantExitCode:       0,
			wantOutputContains: "", // Output varies by terminal
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()

			// Check exit code
			exitCode := getExitCode(err)

			assert.Equal(t, tt.wantExitCode, exitCode,
				"exit code mismatch\nstdout: %s\nstderr: %s",
				stdout.String(), stderr.String())

			// Check output if specified
			if tt.wantOutputContains != "" {
				output := stdout.String()
				assert.Contains(t, output, tt.wantOutputContains,
					"output should contain expected text")
			}
		})
	}
}

func TestConfigValidateCommand(t *testing.T) {
	// Create temp directory for test config files
	tmpDir := t.TempDir()

	tests := []struct {
		name               string
		configContent      string
		configPerms        os.FileMode
		args               []string
		wantExitCode       int
		wantOutputContains string
	}{
		{
			name: "Valid config",
			configContent: `app:
  log_level: debug
`,
			configPerms:        0600,
			wantExitCode:       0,
			wantOutputContains: "Configuration is valid",
		},
		{
			name: "Invalid YAML",
			configContent: `app:
  invalid: [unclosed
`,
			configPerms:        0600,
			wantExitCode:       1,
			wantOutputContains: "Configuration is invalid",
		},
		{
			name: "Unknown keys (warning)",
			configContent: `app:
  log_level: info
  unknown_key: value
`,
			configPerms:        0600,
			wantExitCode:       1, // Warnings cause exit 1
			wantOutputContains: "Unknown configuration key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test config file
			configFile := filepath.Join(tmpDir, tt.name+".yaml")
			err := os.WriteFile(configFile, []byte(tt.configContent), tt.configPerms)
			require.NoError(t, err, "setup: failed to create config file")

			// Build command
			args := append([]string{"config", "validate", "--file", configFile}, tt.args...)
			cmd := exec.Command(binaryPath, args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err = cmd.Run()

			// Check exit code
			exitCode := getExitCode(err)

			assert.Equal(t, tt.wantExitCode, exitCode,
				"exit code mismatch\nstdout: %s\nstderr: %s",
				stdout.String(), stderr.String())

			// Check output
			if tt.wantOutputContains != "" {
				combinedOutput := stdout.String() + stderr.String()
				assert.Contains(t, combinedOutput, tt.wantOutputContains,
					"output should contain expected text")
			}
		})
	}
}

func TestDocsCommand(t *testing.T) {
	tests := []struct {
		name               string
		args               []string
		wantExitCode       int
		wantOutputContains string
	}{
		{
			name:               "Generate markdown docs",
			args:               []string{"docs", "config"},
			wantExitCode:       0,
			wantOutputContains: "Configuration Options",
		},
		{
			name:               "Generate YAML docs",
			args:               []string{"docs", "config", "--format", "yaml"},
			wantExitCode:       0,
			wantOutputContains: "app:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()

			exitCode := getExitCode(err)

			assert.Equal(t, tt.wantExitCode, exitCode,
				"exit code mismatch\nstderr: %s", stderr.String())

			if tt.wantOutputContains != "" {
				output := stdout.String()
				assert.Contains(t, output, tt.wantOutputContains,
					"output should contain expected text")
			}
		})
	}
}

func TestHelpCommand(t *testing.T) {
	tests := []struct {
		name               string
		args               []string
		wantExitCode       int
		wantOutputContains string
	}{
		{
			name:               "Root help",
			args:               []string{"--help"},
			wantExitCode:       0,
			wantOutputContains: "Available Commands",
		},
		{
			name:               "Ping help",
			args:               []string{"ping", "--help"},
			wantExitCode:       0,
			wantOutputContains: "ping",
		},
		{
			name:               "Config validate help",
			args:               []string{"config", "validate", "--help"},
			wantExitCode:       0,
			wantOutputContains: "Validate a configuration file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			var stdout bytes.Buffer
			cmd.Stdout = &stdout

			err := cmd.Run()

			exitCode := getExitCode(err)

			assert.Equal(t, tt.wantExitCode, exitCode, "exit code mismatch")

			if tt.wantOutputContains != "" {
				output := stdout.String()
				assert.Contains(t, output, tt.wantOutputContains,
					"output should contain expected text")
			}
		})
	}
}

func TestVersionFlag(t *testing.T) {
	cmd := exec.Command(binaryPath, "--version")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	err := cmd.Run()
	require.NoError(t, err, "version command should succeed")

	output := stdout.String()
	// CKSPEC-OUT-006: the version output MUST carry build identity — version,
	// commit, and build date (composed in cmd/root.go from ldflags-injected vars).
	hasVersion := strings.Contains(output, "version") || strings.Contains(output, "dev")
	assert.True(t, hasVersion,
		"version output should contain 'version' or 'dev', got: %s", output)
	assert.Contains(t, output, "commit", "version output must include build identity (commit), got: %s", output)
	assert.Contains(t, output, "built at", "version output must include build identity (build date), got: %s", output)
}

// TestConfigLoading tests configuration loading from files
func TestConfigLoading(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name               string
		configContent      string
		args               []string
		wantExitCode       int
		wantOutputContains string
	}{
		{
			name: "Load config with custom message",
			configContent: `app:
  log_level: info
  ping:
    output_message: "Custom Config Message"
    output_color: "blue"
`,
			args:               []string{"ping"},
			wantExitCode:       0,
			wantOutputContains: "Custom Config Message",
		},
		{
			name: "Config file with defaults",
			configContent: `app:
  log_level: debug
`,
			args:               []string{"ping"},
			wantExitCode:       0,
			wantOutputContains: "Pong", // Default message
		},
		{
			name: "Config file with complex nested structure",
			configContent: `app:
  log_level: warn
  ping:
    output_message: "Nested Config Test"
    output_color: "green"
    ui: false
`,
			args:               []string{"ping"},
			wantExitCode:       0,
			wantOutputContains: "Nested Config Test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create config file
			configFile := filepath.Join(tmpDir, "config.yaml")
			err := os.WriteFile(configFile, []byte(tt.configContent), 0600)
			require.NoError(t, err, "setup: failed to create config file")

			// Run command with config file
			args := append([]string{"--config", configFile}, tt.args...)
			cmd := exec.Command(binaryPath, args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err = cmd.Run()

			// Check exit code
			exitCode := getExitCode(err)

			assert.Equal(t, tt.wantExitCode, exitCode,
				"exit code mismatch\nstdout: %s\nstderr: %s",
				stdout.String(), stderr.String())

			// Check output
			if tt.wantOutputContains != "" {
				output := stdout.String()
				assert.Contains(t, output, tt.wantOutputContains,
					"output should contain expected text")
			}

			// Cleanup for next test
			os.Remove(configFile)
		})
	}
}

// TestEnvironmentVariables tests configuration via environment variables
func TestEnvironmentVariables(t *testing.T) {
	tests := []struct {
		name               string
		envVars            map[string]string
		args               []string
		wantExitCode       int
		wantOutputContains string
	}{
		{
			name: "Set message via env var",
			envVars: map[string]string{
				"CKELETIN_GO_APP_PING_OUTPUT_MESSAGE": "Env Var Message",
			},
			args:               []string{"ping"},
			wantExitCode:       0,
			wantOutputContains: "Env Var Message",
		},
		{
			name: "Set log level via env var",
			envVars: map[string]string{
				"CKELETIN_GO_APP_LOG_LEVEL": "debug",
			},
			args:         []string{"ping"},
			wantExitCode: 0,
			// Debug messages should appear in stderr
		},
		{
			name: "Multiple env vars",
			envVars: map[string]string{
				"CKELETIN_GO_APP_PING_OUTPUT_MESSAGE": "Multi Env Test",
				"CKELETIN_GO_APP_PING_OUTPUT_COLOR":   "cyan",
			},
			args:               []string{"ping"},
			wantExitCode:       0,
			wantOutputContains: "Multi Env Test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			// Set environment variables
			cmd.Env = os.Environ()
			for k, v := range tt.envVars {
				cmd.Env = append(cmd.Env, k+"="+v)
			}

			err := cmd.Run()

			// Check exit code
			exitCode := getExitCode(err)

			assert.Equal(t, tt.wantExitCode, exitCode,
				"exit code mismatch\nstdout: %s\nstderr: %s",
				stdout.String(), stderr.String())

			// Check output
			if tt.wantOutputContains != "" {
				output := stdout.String()
				assert.Contains(t, output, tt.wantOutputContains,
					"output should contain expected text")
			}
		})
	}
}

// TestConfigPrecedence tests the precedence of config sources (flags > env > config file > defaults)
func TestConfigPrecedence(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a config file
	configContent := `app:
  log_level: info
  ping:
    output_message: "Config File Message"
    output_color: "blue"
`
	configFile := filepath.Join(tmpDir, "config.yaml")
	err := os.WriteFile(configFile, []byte(configContent), 0600)
	require.NoError(t, err, "setup: failed to create config file")

	tests := []struct {
		name               string
		envVars            map[string]string
		args               []string
		wantOutputContains string
	}{
		{
			name:               "Config file only",
			envVars:            map[string]string{},
			args:               []string{"--config", configFile, "ping"},
			wantOutputContains: "Config File Message",
		},
		{
			name: "Env var overrides config file",
			envVars: map[string]string{
				"CKELETIN_GO_APP_PING_OUTPUT_MESSAGE": "Env Var Message",
			},
			args:               []string{"--config", configFile, "ping"},
			wantOutputContains: "Env Var Message",
		},
		{
			name: "CLI flag overrides env var and config file",
			envVars: map[string]string{
				"CKELETIN_GO_APP_PING_OUTPUT_MESSAGE": "Env Var Message",
			},
			args:               []string{"--config", configFile, "ping", "--message", "CLI Flag Message"},
			wantOutputContains: "CLI Flag Message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binaryPath, tt.args...)
			var stdout bytes.Buffer
			cmd.Stdout = &stdout

			// Set environment variables
			cmd.Env = os.Environ()
			for k, v := range tt.envVars {
				cmd.Env = append(cmd.Env, k+"="+v)
			}

			err := cmd.Run()
			require.NoError(t, err, "command should succeed")

			output := stdout.String()
			assert.Contains(t, output, tt.wantOutputContains,
				"output should contain expected text")
		})
	}
}

// TestMultiCommandWorkflow tests complex multi-command workflows
func TestMultiCommandWorkflow(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("Create config, validate it, then use it", func(t *testing.T) {
		// Step 1: Create a config file
		configContent := `app:
  log_level: debug
  ping:
    output_message: "Workflow Test"
    output_color: "green"
`
		configFile := filepath.Join(tmpDir, "workflow-config.yaml")
		err := os.WriteFile(configFile, []byte(configContent), 0600)
		require.NoError(t, err, "setup: failed to create config file")

		// Step 2: Validate the config
		validateCmd := exec.Command(binaryPath, "config", "validate", "--file", configFile)
		var validateStdout bytes.Buffer
		validateCmd.Stdout = &validateStdout

		err = validateCmd.Run()
		require.NoError(t, err, "config validation should succeed: %s", validateStdout.String())

		assert.Contains(t, validateStdout.String(), "valid",
			"validation output should confirm config is valid")

		// Step 3: Use the validated config
		pingCmd := exec.Command(binaryPath, "--config", configFile, "ping")
		var pingStdout bytes.Buffer
		pingCmd.Stdout = &pingStdout

		err = pingCmd.Run()
		require.NoError(t, err, "ping command should succeed")

		assert.Contains(t, pingStdout.String(), "Workflow Test",
			"ping output should contain expected message")
	})

	t.Run("Generate docs then validate config", func(t *testing.T) {
		// Step 1: Generate documentation
		docsCmd := exec.Command(binaryPath, "docs", "config")
		var docsStdout bytes.Buffer
		docsCmd.Stdout = &docsStdout

		err := docsCmd.Run()
		require.NoError(t, err, "docs generation should succeed")

		assert.Contains(t, docsStdout.String(), "Configuration",
			"docs should contain configuration info")

		// Step 2: Create a config based on docs
		configContent := `app:
  log_level: info
`
		configFile := filepath.Join(tmpDir, "docs-based-config.yaml")
		err = os.WriteFile(configFile, []byte(configContent), 0600)
		require.NoError(t, err, "setup: failed to create config file")

		// Step 3: Validate the config
		validateCmd := exec.Command(binaryPath, "config", "validate", "--file", configFile)
		var validateStdout bytes.Buffer
		validateCmd.Stdout = &validateStdout

		err = validateCmd.Run()
		require.NoError(t, err, "config validation should succeed: %s", validateStdout.String())
	})
}

func TestConcurrentGateKeepsItsOwnBinary(t *testing.T) {
	// A second focused run in this checkout must not remove our executable.
	before, err := os.Stat(binaryPath)
	require.NoError(t, err)
	suite, err := os.Executable()
	require.NoError(t, err)
	cmd := exec.Command(suite, "-test.run=^TestVersionFlag$")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	after, err := os.Stat(binaryPath)
	require.NoError(t, err)
	assert.True(t, os.SameFile(before, after))
}
