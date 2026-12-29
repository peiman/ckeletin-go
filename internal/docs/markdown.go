// internal/docs/markdown.go

package docs

import (
	"fmt"
	"io"
	"regexp"
	"strings"
)

// AppInfo contains information about the application needed for documentation generation
type AppInfo struct {
	BinaryName string
	EnvPrefix  string
}

// GenerateMarkdownDocs generates Markdown documentation for all configuration options
func (g *Generator) GenerateMarkdownDocs(w io.Writer, appInfo AppInfo) error {
	ew := &errWriter{w: w}

	// Write header
	ew.printf("# %s Configuration\n\n", appInfo.BinaryName)
	ew.printf("This document describes all available configuration options for %s.\n\n", appInfo.BinaryName)

	// Configuration sources
	ew.printf("## Configuration Sources\n\n")
	ew.printf("Configuration can be provided in multiple ways, in order of precedence:\n\n")
	ew.printf("1. Command-line flags\n")
	ew.printf("2. Environment variables (with prefix `%s_`)\n", appInfo.EnvPrefix)
	ew.printf("3. Configuration file\n")
	ew.printf("4. Project defaults\n")
	ew.printf("5. Framework defaults\n\n")

	// The guide travels with the project. Only live help should resolve user paths.
	ew.printf("### Finding the configuration file\n\n")
	ew.printf("Use `--config PATH` to select a file. Otherwise, %s checks the working directory first\n", appInfo.BinaryName)
	ew.printf("(`./config.yaml`, for example), then the user configuration directory.\n\n")
	ew.printf("In the default `xdg` mode, the YAML path is `$XDG_CONFIG_HOME/%s/config.yaml`.\n", appInfo.BinaryName)
	ew.printf("If `XDG_CONFIG_HOME` is unset or empty, use `~/.config/%s/config.yaml`.\n", appInfo.BinaryName)
	ew.printf("Use `--config-path-mode native` for the OS directory or `--config-path-mode both` to search XDG first.\n")
	ew.printf("Run `%s --help` to see the default search paths on this machine.\n\n", appInfo.BinaryName)

	// Configuration options
	ew.printf("## Configuration Options\n\n")

	// Table header
	ew.printf("| Key | Type | Default | Environment Variable | Description |\n")
	ew.printf("|-----|------|---------|---------------------|-------------|\n")

	// Table rows for each option
	registry := g.cfg.Registry()
	for _, opt := range registry {
		defaultVal := fmt.Sprintf("`%v`", opt.DefaultValueString())
		required := ""
		if opt.Required {
			required = " (Required)"
		}

		ew.printf("| `%s` | %s | %s | `%s` | %s%s |\n",
			opt.Key,
			opt.Type,
			defaultVal,
			opt.EnvVarName(appInfo.EnvPrefix),
			opt.DocsDescription(),
			required,
		)
	}

	// Example configuration file
	ew.printf("\n## Example Configuration\n\n")
	ew.printf("### YAML Configuration File (config.yaml)\n\n")
	ew.printf("```yaml\n")

	// Group options by top-level key for a nicer YAML structure
	if ew.err == nil {
		if err := generateYAMLContentFunc(w, registry); err != nil {
			return fmt.Errorf("failed to generate YAML content: %w", err)
		}
	}

	ew.printf("```\n\n")

	// Environment variables
	ew.printf("### Environment Variables\n\n")
	ew.printf("```bash\n")
	for _, opt := range registry {
		ew.printf("# %s\n", opt.DocsDescription())
		ew.printf("export %s=%s\n\n", opt.EnvVarName(appInfo.EnvPrefix), shellValue(opt.ExampleValueString()))
	}
	ew.printf("```\n")

	if ew.err != nil {
		return fmt.Errorf("failed to write markdown documentation: %w", ew.err)
	}
	return nil
}

var simpleShellValue = regexp.MustCompile(`^[a-zA-Z0-9_./,:+-]+$`)

// shellValue keeps the Bash export example a single literal value.
func shellValue(value string) string {
	if simpleShellValue.MatchString(value) {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
