# Contributing to ckeletin-go

Thank you for your interest in contributing to ckeletin-go! This document provides guidelines and steps for contributing to this project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Adding a New Command](#adding-a-new-command)
- [Adding a Configuration Option](#adding-a-configuration-option)
- [Testing Requirements](#testing-requirements)
- [Code Quality Standards](#code-quality-standards)
- [Submitting Changes](#submitting-changes)
- [Code Review Process](#code-review-process)

## Code of Conduct

Be respectful, professional, and constructive in all interactions. This project aims to foster an inclusive and welcoming environment for all contributors.

## Getting Started

### Prerequisites

- Go — `.go-version` is the minimum (also reflected in `go.mod`). CI installs that version. A newer toolchain passes `task check`.
- Git
- A GitHub account

### Initial Setup

1. **Fork and clone the repository:**
   ```bash
   git clone https://github.com/YOUR_USERNAME/ckeletin-go.git
   cd ckeletin-go
   ```

2. **Install development tools:**
   ```bash
   task setup
   ```
   This installs:
   - Task runner
   - goimports (code formatting)
   - golangci-lint (linting)
   - gotestsum (test runner)
   - govulncheck (vulnerability scanning)
   - lefthook (git hooks)

3. **Verify your setup:**
   ```bash
   task check
   ```
   This should pass all quality checks.

4. **Read the architecture documentation:**
   - `README.md` - Project overview
   - `AGENTS.md` - Project guide (commands, where code goes, hard rules, troubleshooting)
   - `CLAUDE.md` - Imports `AGENTS.md`; Claude Code behavior only
   - `.ckeletin/docs/adr/*.md` - Framework ADRs (000-099)
   - `docs/adr/*.md` - Project ADRs (100+)

## Framework vs Project Code

ckeletin-go separates **framework code** (reusable infrastructure) from **project code** (your custom CLI):

| Directory | Owner | What Lives Here |
|-----------|-------|-----------------|
| `.ckeletin/` | **Framework** — updated via `task ckeletin:update` | Taskfile, pkg/ (catalog, config, logger, output, testutil), scripts, ADRs 000-099 |
| `cmd/` | **Project** — yours to edit | Ultra-thin CLI commands (run functions ≤30 lines) |
| `internal/` | **Project** — yours to edit | Business logic packages |
| `pkg/` | **Project** — yours to edit | Public reusable packages (standalone, no `internal/` imports) |
| `docs/adr/` | **Project** — yours to edit | Your ADRs (100+) |
| `Taskfile.yml` | **Project** | Your task aliases + custom tasks |

**Do not edit `.ckeletin/` directly** — your changes will be overwritten by framework updates. If you need to customize framework behavior, open an issue upstream.

**Two-tier ADR system:**
- Framework ADRs (000-099) in `.ckeletin/docs/adr/` — decisions about the framework itself
- Project ADRs (100+) in `docs/adr/` — your project-specific decisions

### AI Agent Compatibility

The framework includes AI agent configuration (`AGENTS.md`, a thin `CLAUDE.md` that imports it, `.claude/rules/`, `.claude/settings.json`) so agents work within the enforced patterns. When contributing, changes to commands or conventions belong in `AGENTS.md`. `CLAUDE.md` stays a pointer plus Claude Code-only behavior.

## Development Workflow

### Before You Start Coding

1. **Create a feature branch:**
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Understand the codebase structure:**
   ```
   ckeletin-go/
   ├── .ckeletin/              # FRAMEWORK (updated via task ckeletin:update)
   │   ├── pkg/config/         # Configuration registry, constants, validation
   │   ├── pkg/logger/         # Logging infrastructure (Zerolog)
   │   ├── scripts/            # Validation and build scripts
   │   ├── docs/adr/           # Framework ADRs (000-099)
   │   └── Taskfile.yml        # Framework task definitions
   ├── cmd/                    # YOUR ultra-thin CLI commands (run funcs ≤30 lines)
   ├── internal/               # YOUR business logic
   │   ├── <feature>/          # Feature packages
   │   ├── config/commands/    # Command configuration metadata
   │   └── ui/                 # UI components
   ├── pkg/                    # YOUR public reusable packages
   ├── docs/adr/               # YOUR project ADRs (100+)
   └── Taskfile.yml            # YOUR task aliases + custom tasks
   ```

3. **Review relevant ADRs:**
   - [ADR-001](.ckeletin/docs/adr/001-ultra-thin-command-pattern.md) - Command structure
   - [ADR-002](.ckeletin/docs/adr/002-centralized-configuration-registry.md) - Configuration
   - [ADR-003](.ckeletin/docs/adr/003-dependency-injection-over-mocking.md) - Testing approach
   - [ADR-009](.ckeletin/docs/adr/009-layered-architecture-pattern.md) - Layered architecture
   - [ADR-010](.ckeletin/docs/adr/010-package-organization-strategy.md) - Package organization

### During Development

1. **Format your code frequently:**
   ```bash
   task format
   ```

2. **Run tests as you go:**
   ```bash
   task test
   ```

3. **Check for linting issues:**
   ```bash
   task lint
   ```

### Before Committing

**This is mandatory - all checks must pass:**

```bash
task check
```

This runs:
- ✅ Format verification
- ✅ Linting (go vet + golangci-lint)
- ✅ Pattern enforcement (ultra-thin commands, no scattered SetDefaults)
- ✅ Dependency verification
- ✅ Vulnerability scanning
- ✅ Tests with coverage requirements

Pre-commit hooks will also run automatically via Lefthook.

## Adding a New Command

Follow the **ultra-thin command pattern** ([ADR-001](.ckeletin/docs/adr/001-ultra-thin-command-pattern.md)):

> **TDD is mandatory in this project.** Write failing tests *before* the
> implementation, and commit tests together with the
> implementation as one atomic commit. See [AGENTS.md](AGENTS.md) → Testing.

### Step 1: Scaffold the Command

```bash
task generate:command name=mycommand
```

This creates a command that already works. It maps `app.mycommand.message` through `config.KeyAppMycommandMessage`, prints that message, and returns an error when the message is empty. `--output json` carries the message in the envelope because the command passes the executor’s result to `ui.RenderSuccess`.

- `cmd/mycommand.go` - Ultra-thin CLI wrapper
- `internal/mycommand/mycommand.go` - Executor (Config, NewExecutor, Execute)
- `internal/mycommand/mycommand_test.go` - Table-driven tests (testify)
- `internal/config/commands/mycommand_config.go` - Configuration metadata

The task regenerates `.ckeletin/pkg/config/keys_generated.go` and formats the tree. The generator adds `internal/mycommand` to `.go-arch-lint.yml`. `ping` remains the demo for color and the optional UI.

### Step 2: Customize the command

1. Run `go run . mycommand --message hello` and `go run . --output json mycommand --message hello` to see the generated behavior. Add a failing case for the change you want to `internal/mycommand/mycommand_test.go`. Use `go test ./internal/mycommand` to confirm the failure.
2. Declare any new options in `internal/config/commands/mycommand_config.go`. Run `task generate:config:key-constants` after adding or renaming keys. Commit the generated constants with the provider. See [the application setting example](AGENTS.md#add-an-application-setting).
3. In `cmd/mycommand.go`, use `getConfigValueWithFlags` and the generated constants to populate `mycommand.Config`. Keep flag parsing and rendering in this layer.
4. Implement the behavior in `internal/mycommand/mycommand.go`. The executor takes a progress reporter and returns a result or an error. For diagnostic logging, keep the generated `logger.Component("mycommand")` call. Direct imports of external logging packages violate [ADR-009](.ckeletin/docs/adr/009-layered-architecture-pattern.md).
5. Check the command in both output modes and verify its flags in `go run . --output json catalog`.

### Step 3: Validate and Test

```bash
# Validate ultra-thin pattern
task validate:commands

# Run tests
task test

# Run all checks
task check
```

### Step 4: Update Documentation

- Add command usage to `README.md`
- Add entry to `CHANGELOG.md` under `[Unreleased]`

## Adding a Configuration Option

To add a configuration option to an **existing** command:

### Step 1: Add to Config Options

Edit `internal/config/commands/<command>_config.go`:

```go
func CommandOptions() []config.ConfigOption {
	return []config.ConfigOption{
		// Existing options...
		{
			Key:          "app.command.new_option",
			DefaultValue: "default",
			Description:  "Description of the new option",
			Type:         "string",
			Example:      "example",
			Validation:   nil, // Optional: add validation function
		},
	}
}
```

### Step 2: Regenerate Constants

```bash
task generate:config:key-constants
```

### Step 3: Update Command Config Struct

Edit `internal/<command>/<command>.go`:

```go
type Config struct {
	// Existing fields...
	NewOption string
}
```

### Step 4: Wire in Command

Edit `cmd/<command>.go`:

```go
cfg := command.Config{
	// Existing fields...
	NewOption: getConfigValueWithFlags[string](cmd, "new-option", config.KeyAppCommandNewOption),
}
```

Update `FlagOverrides` in metadata if needed.

### Step 5: Update Tests

Add test cases covering the new option.

## Testing Requirements

### Coverage Requirements

| Package Type | Minimum Coverage | Target Coverage |
|-------------|------------------|-----------------|
| Overall | 85% | 90%+ |
| `cmd/*` | 80% | 90%+ |
| `.ckeletin/pkg/config` | 80% | 90%+ |
| `.ckeletin/pkg/logger` | 80% | 90%+ |
| Other packages | 70% | 80%+ |

### Testing Principles

Follow [ADR-003](.ckeletin/docs/adr/003-dependency-injection-over-mocking.md):

1. **Write tests first (TDD)** — failing test, then implementation, committed together
2. **Use dependency injection** over mocking frameworks
3. **Inject concrete implementations** via constructors
4. **Use table-driven tests** for multiple scenarios
5. **Use `testify/assert` and `testify/require`** for assertions
6. **Follow AAA pattern**: Arrange (Setup) → Act (Execute) → Assert

### Example Test Structure

```go
func TestFeature(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		{
			name:     "valid input",
			input:    "test",
			expected: "test_processed",
			wantErr:  false,
		},
		{
			name:    "invalid input",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP
			// (arrange test data, dependencies)

			// EXECUTE
			got, err := ProcessFeature(tt.input)

			// ASSERT
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, got)
		})
	}
}
```

### Running Tests

```bash
# Run all tests with coverage
task test

# Run tests with race detection
task test:race

# View detailed coverage
task ckeletin:test:coverage:text

# Generate HTML coverage report
task test:coverage:html

# Run integration tests
task test:integration
```

## Code Quality Standards

### Formatting

- **Always use `goimports`** (via `task format`)
- Follow standard Go formatting conventions
- Keep line length reasonable (~120 characters)

### Linting

All code must pass:
- `go vet ./...`
- `golangci-lint run`

Common issues to avoid:
- Unused variables or imports
- Error handling without logging
- Missing godoc comments on exported functions
- Ineffective assignments

### Logging

Use the framework logger for structured diagnostics. Import `.ckeletin/pkg/logger` under your module path.

```go
log := logger.Component("login")

// Good: Structured logging
log.Info().
    Str("user", username).
    Int("attempts", count).
    Msg("User login successful")

// Bad: Unstructured logging
log.Info().Msg("User " + username + " login successful")

// Bad: Using fmt.Println
fmt.Println("User login")  // ❌ Never use this
```

### Error Handling

```go
// Good: Wrapped errors with context
if err != nil {
    log.Error().Err(err).Str("file", path).Msg("Failed to read file")
    return fmt.Errorf("failed to read file %s: %w", path, err)
}

// Bad: Generic errors
if err != nil {
    return err
}
```

### Configuration

**Never hardcode config keys:**

```go
// Good: Type-safe constants
message := viper.GetString(config.KeyAppPingOutputMessage)

// Bad: Hardcoded strings
message := viper.GetString("app.ping.output_message")  // ❌
```

**Never call `viper.SetDefault()` directly:**

```go
// Bad: Scattered SetDefault calls
viper.SetDefault("app.my.value", "default")  // ❌ Fails check-defaults

// Good: Use the registry
// Add to internal/config/commands/<command>_config.go
```

## Submitting Changes

### Commit Message Format

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>: <concise summary>

- <bullet point detail 1>
- <bullet point detail 2>
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation only
- `test`: Adding or updating tests
- `refactor`: Code change that neither fixes a bug nor adds a feature
- `perf`: Performance improvement
- `build`: Changes to build system or dependencies
- `ci`: CI configuration changes
- `chore`: Other changes that don't modify src or test files

**Examples:**

```
feat: add JSON output format to docs command

- Implemented JSON marshaling for config documentation
- Added --format flag with json/yaml/markdown options
- Updated tests to cover JSON format
- Added example to README
```

```
fix: correct color rendering in non-TTY environments

- Fixed color detection logic in logger
- Added fallback for when TERM is not set
- Improved test coverage for color scenarios
```

### Pull Request Process

1. **Ensure all checks pass:**
   ```bash
   task check
   ```

2. **Update CHANGELOG.md:**
   Add your changes under the `[Unreleased]` section:
   ```markdown
   ## [Unreleased]

   ### Added
   - New feature description

   ### Fixed
   - Bug fix description
   ```

3. **Create a pull request:**
   - Use a clear, descriptive title
   - Reference any related issues
   - Describe what changed and why
   - Include screenshots for UI changes

4. **Address review feedback:**
   - Respond to all comments
   - Make requested changes
   - Re-run `task check` after changes

## Code Review Process

### What Reviewers Look For

1. **Architectural Compliance:**
   - ✅ Commands are ultra-thin (run functions ≤30 lines, enforced by `task validate:commands`)
   - ✅ No direct `viper.SetDefault()` calls
   - ✅ Configuration uses generated constants
   - ✅ Business logic is in `internal/` packages

2. **Code Quality:**
   - ✅ All tests pass with adequate coverage
   - ✅ Code is formatted (`task format`)
   - ✅ No linting issues (`task lint`)
   - ✅ Proper error handling and logging

3. **Testing:**
   - ✅ New features have tests
   - ✅ Bug fixes have regression tests
   - ✅ Coverage meets requirements

4. **Documentation:**
   - ✅ Public functions have godoc comments
   - ✅ README updated if needed
   - ✅ CHANGELOG.md updated
   - ✅ Complex logic has explanatory comments

### Review Timeline

- Initial review: Within 2-3 business days
- Follow-up reviews: Within 1-2 business days
- Merge: After approval and all checks pass

## Questions or Need Help?

- **Issues:** Open an issue on GitHub for bugs or feature requests
- **Discussions:** Use GitHub Discussions for questions
- **Documentation:** Check `docs/adr/` for architectural guidance

Thank you for contributing to ckeletin-go!
