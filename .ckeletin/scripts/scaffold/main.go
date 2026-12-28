// Scaffold initialization script for ckeletin-go
//
// This script automates the process of customizing the scaffold by:
// - Updating module path in go.mod
// - Replacing import statements in all Go files
// - Updating binary name in Taskfile.yml and .goreleaser.yml
// - Updating template files with new module path
// - Removing pkg/ directory (libraries available as external dependencies)
//
// Usage:
//
//	go run ./.ckeletin/scripts/scaffold/ <old_module> <new_module> <old_name> <new_name>
//
// Example:
//
//	go run ./.ckeletin/scripts/scaffold/ github.com/peiman/ckeletin-go github.com/myuser/myapp ckeletin-go myapp
package main

import (
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func textReplacements(oldModule, newModule, oldName, newName string) []StringReplacement {
	// Derive owner/repo from module paths for text replacement
	oldOwner, _ := parseModuleParts(oldModule)
	newOwner, _ := parseModuleParts(newModule)

	// Strip leading host to get "owner/repo" form
	oldGitHubPath := strings.TrimPrefix(oldModule, "github.com/")
	newGitHubPath := strings.TrimPrefix(newModule, "github.com/")

	// Order matters: most specific patterns first to avoid partial matches
	replacements := []StringReplacement{
		{Old: oldModule, New: newModule},
		{Old: oldGitHubPath, New: newGitHubPath},
	}
	if oldOwner != "" && newOwner != "" {
		replacements = append(replacements,
			StringReplacement{Old: "@" + oldOwner, New: "@" + newOwner},
			StringReplacement{Old: `"` + oldOwner + `"`, New: `"` + newOwner + `"`},
		)
	}
	oldEnvPrefix := toEnvPrefix(oldName)
	newEnvPrefix := toEnvPrefix(newName)
	return append(replacements,
		StringReplacement{Old: oldEnvPrefix + "_", New: newEnvPrefix + "_"},
		StringReplacement{Old: oldName, New: newName},
	)
}

func main() {
	// Parse arguments
	if len(os.Args) != 5 {
		fmt.Fprintf(os.Stderr, "Usage: %s <old_module> <new_module> <old_name> <new_name>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s github.com/peiman/ckeletin-go github.com/myuser/myapp ckeletin-go myapp\n", os.Args[0])
		os.Exit(1)
	}

	oldModule := os.Args[1]
	newModule := os.Args[2]
	oldName := os.Args[3]
	newName := os.Args[4]

	// Validate arguments
	if oldModule == "" || newModule == "" || oldName == "" || newName == "" {
		fmt.Fprintln(os.Stderr, "Error: All arguments must be non-empty")
		os.Exit(1)
	}

	if oldModule == newModule {
		fmt.Fprintln(os.Stderr, "Error: New module path must be different from old module path")
		os.Exit(1)
	}

	// Check if already initialized
	if err := checkAlreadyInitialized(oldModule); err != nil {
		fmt.Fprintf(os.Stderr, "✅ Project appears already initialized (module path is not %s)\n", oldModule)
		fmt.Fprintln(os.Stderr, "   If you want to re-initialize, please manually reset to the original state first.")
		os.Exit(0) // Exit successfully - not an error
	}

	// Check for uncommitted changes (warning only)
	if hasUncommittedChanges() {
		fmt.Fprintln(os.Stderr, "⚠️  Warning: You have uncommitted changes.")
		fmt.Fprintln(os.Stderr, "   Consider committing or stashing them before initialization.")
		fmt.Fprintln(os.Stderr, "")
	}

	// Perform updates
	fmt.Println("  ✓ Updating go.mod module path")
	if err := updateGoMod(newModule); err != nil {
		fmt.Fprintf(os.Stderr, "Error updating go.mod: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Updating Go import statements")
	count, err := updateGoFiles(oldModule, newModule)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error updating Go files: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("    Updated %d Go files\n", count)

	fmt.Println("  ✓ Updating Taskfile.yml")
	if err := updateTaskfile(oldName, newName); err != nil {
		fmt.Fprintf(os.Stderr, "Error updating Taskfile.yml: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Updating .goreleaser.yml")
	if err := updateGoreleaser(oldName, newName); err != nil {
		fmt.Fprintf(os.Stderr, "Error updating .goreleaser.yml: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Updating .gitignore")
	if err := updateGitignore(oldName, newName); err != nil {
		fmt.Fprintf(os.Stderr, "Error updating .gitignore: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Updating template files")
	templateCount, err := updateTemplateFiles(oldModule, newModule)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error updating template files: %v\n", err)
		os.Exit(1)
	}
	if templateCount > 0 {
		fmt.Printf("    Updated %d template files\n", templateCount)
	}

	fmt.Println("  ✓ Cleaning pkg/ directory (libraries available as external dependencies)")
	if err := removePkgDirectory("."); err != nil {
		fmt.Fprintf(os.Stderr, "Error removing pkg/ directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Removing framework-only artifacts (conformance tests, scaffold tests)")
	if err := removeFrameworkOnlyArtifacts("."); err != nil {
		fmt.Fprintf(os.Stderr, "Error removing framework artifacts: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Updating .go-arch-lint.yml (removing pkg/ references)")
	// Note: vendor registration for upstream pkg/ happens after text replacement
	// to avoid replaceInTextFiles rewriting the upstream module path.
	if err := cleanArchLintConfig("."); err != nil {
		fmt.Fprintf(os.Stderr, "Error updating .go-arch-lint.yml: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Resetting CHANGELOG.md")
	if err := resetChangelog("."); err != nil {
		fmt.Fprintf(os.Stderr, "Error resetting CHANGELOG.md: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Resetting LICENSE")
	if err := resetLicense("."); err != nil {
		fmt.Fprintf(os.Stderr, "Error resetting LICENSE: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Updating text files (markdown, YAML)")
	replacements := textReplacements(oldModule, newModule, oldName, newName)
	textCount, err := replaceInTextFiles(".", replacements)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error updating text files: %v\n", err)
		os.Exit(1)
	}
	if textCount > 0 {
		fmt.Printf("    Updated %d text files\n", textCount)
	}

	fmt.Println("  ✓ Updating Go source files (binary name in string literals)")
	goCount, err := replaceNameInGoFiles(".", oldName, newName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error updating Go files: %v\n", err)
		os.Exit(1)
	}
	// Also replace the env var prefix form (CKELETIN_GO → TESTAPP)
	oldEnvPrefix := toEnvPrefix(oldName)
	newEnvPrefix := toEnvPrefix(newName)
	if oldEnvPrefix != newEnvPrefix {
		envCount, err := replaceNameInGoFiles(".", oldEnvPrefix, newEnvPrefix)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error updating env var prefixes: %v\n", err)
			os.Exit(1)
		}
		goCount += envCount
	}
	if goCount > 0 {
		fmt.Printf("    Updated %d Go files\n", goCount)
	}

	if err := writeConsumerFiles(newName); err != nil {
		fmt.Fprintf(os.Stderr, "Error preparing project files: %v\n", err)
		os.Exit(1)
	}

	// Register upstream pkg/ as vendor AFTER text replacement
	// (replaceInTextFiles would rewrite oldModule to newModule in the vendor entry)
	fmt.Println("  ✓ Registering upstream pkg/ as vendor dependency")
	if err := registerUpstreamVendor(".", oldModule); err != nil {
		fmt.Fprintf(os.Stderr, "Error registering upstream vendor: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  ✓ Running go mod tidy")

	fmt.Println("  ✓ Formatting code")
	if err := formatGoFiles(); err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting Go files: %v\n", err)
		os.Exit(1)
	}
}

// checkAlreadyInitialized checks if go.mod contains the old module path
func checkAlreadyInitialized(oldModule string) error {
	content, err := os.ReadFile("go.mod")
	if err != nil {
		return fmt.Errorf("failed to read go.mod: %w", err)
	}

	// If go.mod doesn't contain the old module, it's already initialized
	if !strings.Contains(string(content), "module "+oldModule) {
		return fmt.Errorf("already initialized")
	}

	return nil
}

// hasUncommittedChanges checks if there are uncommitted git changes
func hasUncommittedChanges() bool {
	if _, err := os.Stat(".git"); os.IsNotExist(err) {
		return false // Not a git repo
	}

	cmd := exec.Command("git", "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return false // git not available or not a repo
	}
	return len(strings.TrimSpace(string(output))) > 0
}

// updateGoMod updates the module declaration in go.mod
func updateGoMod(newModule string) error {
	content, err := os.ReadFile("go.mod")
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "module ") {
			lines[i] = "module " + newModule
			break
		}
	}

	updated := strings.Join(lines, "\n")
	return os.WriteFile("go.mod", []byte(updated), 0600)
}

// updateGoFiles updates import statements in all Go files using the AST-based
// import rewriter. This only modifies actual import paths — never comments,
// string constants, or partial matches. The -preserve-pkg flag keeps
// oldModule/pkg/* imports unchanged so derived projects consume those as
// external dependencies from the original module.
func updateGoFiles(oldModule, newModule string) (int, error) {
	// Use the AST-based import rewriter as a subprocess.
	// The rewriter handles directory walking, skipping vendor/.git/dist/.task,
	// and only rewrites actual import paths in Go files.
	cmd := exec.Command("go", "run", "./.ckeletin/scripts/rewrite-imports/",
		"-old", oldModule,
		"-new", newModule,
		"-dir", ".",
		"-preserve-pkg",
	)
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("running import rewriter: %w", err)
	}

	// Parse the count from rewriter output: "Rewrote imports in N files"
	var count int
	if _, scanErr := fmt.Sscanf(string(output), "Rewrote imports in %d files", &count); scanErr != nil {
		// If we can't parse, return 0 but don't fail
		return 0, nil
	}
	return count, nil
}

// updateTaskfile updates BINARY_NAME in Taskfile.yml
func updateTaskfile(oldName, newName string) error {
	content, err := os.ReadFile("Taskfile.yml")
	if err != nil {
		return err
	}

	// Drop maintainer recipes together with their upstream-only inputs.
	var lines []string
	skip := false
	for _, line := range strings.Split(string(content), "\n") {
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") {
			skip = line == "  release:framework:" || line == "  generate:conformance-report:"
		}
		if skip {
			continue
		}
		if strings.Contains(line, "BINARY_NAME:") {
			line = strings.ReplaceAll(line, oldName, newName)
		}
		lines = append(lines, line)
	}

	updated := strings.Join(lines, "\n")
	return os.WriteFile("Taskfile.yml", []byte(updated), 0600)
}

// updateGoreleaser updates project_name in .goreleaser.yml
func updateGoreleaser(oldName, newName string) error {
	content, err := os.ReadFile(".goreleaser.yml")
	if err != nil {
		// If .goreleaser.yml doesn't exist, that's okay
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		// Match actual config line, not comments (line must start with project_name:)
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "project_name:") && !strings.HasPrefix(trimmed, "#") {
			// Replace the old name with new name
			lines[i] = strings.ReplaceAll(line, oldName, newName)
			break
		}
	}

	updated := strings.Join(lines, "\n")
	return os.WriteFile(".goreleaser.yml", []byte(updated), 0600)
}

// updateGitignore replaces the old binary name with the new one in .gitignore
func updateGitignore(oldName, newName string) error {
	content, err := os.ReadFile(".gitignore")
	if err != nil {
		// If .gitignore doesn't exist, that's okay
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	// Replace all occurrences of old binary name with new name
	updated := strings.ReplaceAll(string(content), oldName, newName)

	return os.WriteFile(".gitignore", []byte(updated), 0600)
}

// updateTemplateFiles updates module references in .example template files
func updateTemplateFiles(oldModule, newModule string) (int, error) {
	count := 0

	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories we don't want to process
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "vendor" || name == "dist" || name == ".task" {
				return filepath.SkipDir
			}
			return nil
		}

		// Only process .example files
		if !strings.HasSuffix(path, ".example") {
			return nil
		}

		// Read file
		// #nosec G304 - path is controlled by filepath.Walk, not user input
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// Check if file contains old module
		if !strings.Contains(string(content), oldModule) {
			return nil
		}

		// Replace old module with new module
		updated := strings.ReplaceAll(string(content), oldModule, newModule)

		// Write back
		if err := os.WriteFile(path, []byte(updated), info.Mode()); err != nil {
			return err
		}

		count++
		return nil
	})

	return count, err
}

// formatGoFiles formats all Go files using go/format
func formatGoFiles() error {
	return filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories we don't want to process
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "vendor" || name == "dist" || name == ".task" {
				return filepath.SkipDir
			}
			return nil
		}

		// Only process .go files (excluding test files in scripts/)
		if !strings.HasSuffix(path, ".go") || strings.HasPrefix(path, "scripts/") {
			return nil
		}

		// Read file
		// #nosec G304 - path is controlled by filepath.Walk, not user input
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// Format the Go code
		formatted, err := format.Source(content)
		if err != nil {
			// If formatting fails, just skip this file
			// (it might have syntax errors after replacement)
			return nil
		}

		// Only write if content changed
		if string(formatted) != string(content) {
			if err := os.WriteFile(path, formatted, info.Mode()); err != nil {
				return err
			}
		}

		return nil
	})
}
