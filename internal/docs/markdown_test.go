// internal/docs/markdown_test.go

package docs

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// failAfterWriter accepts writes until limit bytes have been written, then
// fails every subsequent write. Close is a no-op so the type doubles as an
// io.WriteCloser for output-file tests.
type failAfterWriter struct {
	limit int
	n     int
}

var errWriteFailed = errors.New("write failed: device full")

func (w *failAfterWriter) Write(p []byte) (int, error) {
	if w.n+len(p) > w.limit {
		return 0, errWriteFailed
	}
	w.n += len(p)
	return len(p), nil
}

func (w *failAfterWriter) Close() error { return nil }

// TestGenerateMarkdownDocs_WriteError verifies write failures propagate
// instead of being silently swallowed (a truncated artifact must not look
// like a success).
func TestGenerateMarkdownDocs_WriteError(t *testing.T) {
	// SETUP PHASE
	appInfo := AppInfo{BinaryName: "testapp", EnvPrefix: "TESTAPP"}
	cfg := Config{OutputFormat: FormatMarkdown, Registry: config.Registry}
	generator := NewGenerator(cfg)

	// Fails after the header, partway through the document
	w := &failAfterWriter{limit: 64}

	// EXECUTION PHASE
	err := generator.GenerateMarkdownDocs(w, appInfo)

	// ASSERTION PHASE
	require.Error(t, err, "a failing writer must surface an error")
	assert.ErrorIs(t, err, errWriteFailed)
}

// TestGenerateMarkdownDocs tests the basic structure of generated markdown documentation
func TestGenerateMarkdownDocs(t *testing.T) {
	// SETUP PHASE
	// Create output buffer
	var buf bytes.Buffer

	// Create test app info
	appInfo := AppInfo{
		BinaryName: "testapp",
		EnvPrefix:  "TESTAPP",
	}
	appInfo.ConfigPaths.DefaultPath = "/home/user/.testapp.yaml"
	appInfo.ConfigPaths.DefaultFullName = ".testapp.yaml"

	// Create generator
	cfg := Config{Writer: &buf, OutputFormat: FormatMarkdown, OutputFile: "", Registry: config.Registry}
	generator := NewGenerator(cfg)

	// EXECUTION PHASE
	err := generator.GenerateMarkdownDocs(&buf, appInfo)

	// ASSERTION PHASE
	require.NoError(t, err, "GenerateMarkdownDocs failed")

	output := buf.String()

	// Check header
	assert.True(t, strings.Contains(output, "# testapp Configuration"), "Missing header in output")

	// Check sections
	expectedSections := []string{
		"## Configuration Sources",
		"## Configuration Options",
		"## Example Configuration",
		"### YAML Configuration File",
		"### Environment Variables",
	}

	for _, section := range expectedSections {
		assert.True(t, strings.Contains(output, section), "Missing section: %s", section)
	}

	// Check configuration sources
	assert.True(t, strings.Contains(output, "Environment variables (with prefix `TESTAPP_`)"),
		"Missing environment variable prefix")

	// Path should be sanitized to use ~ instead of /home/user
	assert.True(t, strings.Contains(output, "Configuration file (~/.testapp.yaml)"),
		"Missing sanitized config file path")

	// Check table headers and basic structure
	tableHeaders := "| Key | Type | Default | Environment Variable | Description |"
	assert.True(t, strings.Contains(output, tableHeaders), "Missing table headers")

	// Check YAML section existence
	assert.True(t, strings.Contains(output, "```yaml"), "Missing YAML code block")

	// Check environment variables section
	assert.True(t, strings.Contains(output, "```bash"), "Missing bash code block for environment variables")
}

// TestGenerateMarkdownDocs_ProjectDefaultMatchesOverride is the generator half
// of the project-defaults overlay. docs config must publish the same default
// the process uses, which is the project file when one is set.
func TestGenerateMarkdownDocs_ProjectDefaultMatchesOverride(t *testing.T) {
	opts, err := config.EffectiveRegistry([]byte("[defaults]\n\"app.log_level\" = \"error\"\n"))
	require.NoError(t, err)

	var buf bytes.Buffer
	appInfo := AppInfo{BinaryName: "testapp", EnvPrefix: "TESTAPP"}
	generator := NewGenerator(Config{
		Writer:       &buf,
		OutputFormat: FormatMarkdown,
		Registry:     func() []config.ConfigOption { return opts },
	})

	require.NoError(t, generator.GenerateMarkdownDocs(&buf, appInfo))
	output := buf.String()
	assert.Contains(t, output, "| `app.log_level` | string | `error` |")
	assert.NotContains(t, output, "| `app.log_level` | string | `warn` |")
	assert.Contains(t, output, "4. Project defaults")
	assert.Contains(t, output, "5. Framework defaults")
}

func TestMarkdownExportQuotesShellValues(t *testing.T) {
	for _, tc := range []struct{ example, want string }{
		{"json", "json"},
		{"Hello World!", "'Hello World!'"},
		{"$HOME", "'$HOME'"},
		{"Ada's demo", `'Ada'\''s demo'`},
	} {
		t.Run(tc.example, func(t *testing.T) {
			var buf bytes.Buffer
			generator := NewGenerator(Config{Registry: func() []config.ConfigOption {
				return []config.ConfigOption{{Key: "app.message", Type: "string", Example: tc.example}}
			}})
			require.NoError(t, generator.GenerateMarkdownDocs(&buf, AppInfo{EnvPrefix: "DEMO"}))
			assert.Contains(t, buf.String(), "export DEMO_APP_MESSAGE="+tc.want+"\n")
		})
	}
}

func TestGenerateMarkdownDocs_NoFlagSaysConfigOrEnvironmentOnly(t *testing.T) {
	opt := config.ConfigOption{
		Key:          "app.example_only",
		DefaultValue: "x",
		Description:  "Example setting",
		Type:         "string",
		NoFlag:       true,
	}
	var buf bytes.Buffer
	generator := NewGenerator(Config{
		Writer:       &buf,
		OutputFormat: FormatMarkdown,
		Registry:     func() []config.ConfigOption { return []config.ConfigOption{opt} },
	})

	require.NoError(t, generator.GenerateMarkdownDocs(&buf, AppInfo{BinaryName: "testapp", EnvPrefix: "TESTAPP"}))
	output := buf.String()
	assert.Contains(t, output, "`app.example_only`")
	assert.Contains(t, output, "config file or environment only")
}

// TestGenerateMarkdownDocs_YAMLError tests how markdown generation handles YAML errors
func TestGenerateMarkdownDocs_YAMLError(t *testing.T) {
	// SETUP PHASE
	// Create a test app info
	appInfo := AppInfo{
		BinaryName: "testapp",
		EnvPrefix:  "TESTAPP",
	}

	// Create a buffer
	var buf bytes.Buffer

	// Create a generator with a custom generator function
	expectedErr := errors.New("yaml generation error")

	// Store the original function
	origGenerateYAMLContent := generateYAMLContentFunc

	// Replace with a mock implementation that returns an error
	generateYAMLContentFunc = func(w io.Writer, registry []config.ConfigOption) error {
		return expectedErr
	}

	// Restore the original function after the test
	defer func() {
		generateYAMLContentFunc = origGenerateYAMLContent
	}()

	generator := NewGenerator(Config{Writer: &buf, OutputFormat: FormatMarkdown, OutputFile: "", Registry: config.Registry})

	// EXECUTION PHASE
	err := generator.GenerateMarkdownDocs(&buf, appInfo)

	// ASSERTION PHASE
	require.Error(t, err, "Expected error for YAML generation, got nil")
	assert.True(t, strings.Contains(err.Error(), expectedErr.Error()),
		"Expected error to contain %q, got %q", expectedErr, err.Error())
}

// TestGenerateMarkdownDocs_EmptyRegistry tests how the markdown generator handles an empty registry
func TestGenerateMarkdownDocs_EmptyRegistry(t *testing.T) {
	// SETUP PHASE
	// Create test app info
	appInfo := AppInfo{
		BinaryName: "testapp",
		EnvPrefix:  "TESTAPP",
	}
	appInfo.ConfigPaths.DefaultPath = "/home/user/.testapp.yaml"
	appInfo.ConfigPaths.DefaultFullName = ".testapp.yaml"

	// Create buffer
	var buf bytes.Buffer

	// Create a generator config with a custom registry function that returns empty registry
	cfg := Config{
		Writer:       &buf,
		OutputFormat: FormatMarkdown,
		OutputFile:   "",
		Registry: func() []config.ConfigOption {
			return []config.ConfigOption{}
		},
	}
	generator := NewGenerator(cfg)

	// EXECUTION PHASE
	err := generator.GenerateMarkdownDocs(&buf, appInfo)

	// ASSERTION PHASE
	require.NoError(t, err, "GenerateMarkdownDocs failed with empty registry")

	output := buf.String()

	// Check the document still has structure
	expectedSections := []string{
		"# testapp Configuration",
		"## Configuration Sources",
		"## Configuration Options",
		"## Example Configuration",
		"### YAML Configuration File",
		"### Environment Variables",
	}

	for _, section := range expectedSections {
		assert.True(t, strings.Contains(output, section), "Missing section with empty registry: %s", section)
	}

	// Check table headers still exist
	tableHeaders := "| Key | Type | Default | Environment Variable | Description |"
	assert.True(t, strings.Contains(output, tableHeaders), "Missing table headers with empty registry")

	// Check that the blocks are properly closed
	assert.True(t, strings.Contains(output, "```yaml") && strings.Contains(output, "```bash"),
		"Missing code blocks with empty registry")
}

// TestMarkdownGenerationNoUserPaths tests that generated docs don't contain user-specific paths
// This test will initially FAIL - generated docs contain actual user paths like /Users/peiman/
func TestMarkdownGenerationNoUserPaths(t *testing.T) {
	// SETUP PHASE
	var buf bytes.Buffer

	// Simulate a user-specific path
	appInfo := AppInfo{
		BinaryName: "test-app",
		EnvPrefix:  "TEST_APP",
	}
	appInfo.ConfigPaths.DefaultPath = "/Users/someuser/.test-app.yaml"
	appInfo.ConfigPaths.DefaultFullName = ".test-app.yaml"

	cfg := Config{
		Writer:       &buf,
		OutputFormat: FormatMarkdown,
		Registry:     func() []config.ConfigOption { return []config.ConfigOption{} },
	}

	gen := NewGenerator(cfg)

	// EXECUTION PHASE
	err := gen.GenerateMarkdownDocs(&buf, appInfo)

	// ASSERTION PHASE
	require.NoError(t, err, "GenerateMarkdownDocs failed")

	output := buf.String()

	// Should NOT contain user-specific paths
	assert.False(t, strings.Contains(output, "/Users/"),
		"Generated markdown should not contain /Users/ paths")
	assert.False(t, strings.Contains(output, "someuser"),
		"Generated markdown should not contain usernames")

	// SHOULD contain generic placeholder
	assert.True(t, strings.Contains(output, "$HOME") || strings.Contains(output, "~"),
		"Generated markdown should use $HOME or ~ for home directory")
}

func TestNewAppInfo(t *testing.T) {
	info := NewAppInfo("testapp", "TESTAPP", "/home/user/.config/testapp")

	assert.Equal(t, "testapp", info.BinaryName)
	assert.Equal(t, "TESTAPP", info.EnvPrefix)
	assert.Equal(t, filepath.Join("/home/user/.config/testapp", "config.yaml"),
		info.ConfigPaths.DefaultPath)
	assert.Equal(t, "config.yaml", info.ConfigPaths.DefaultFullName)
}

func TestNewAppInfo_NoDefaultDir(t *testing.T) {
	info := NewAppInfo("testapp", "TESTAPP", "")

	assert.Empty(t, info.ConfigPaths.DefaultPath,
		"without a default config dir there is no default path")
	assert.Equal(t, "config.yaml", info.ConfigPaths.DefaultFullName,
		"the local project config name is always set")
}
