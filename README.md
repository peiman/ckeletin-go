<div align="center">

![ckeletin-go](logo/ckeletin-go-banner.png)

**AI-first Go development framework. Ship production CLIs that AI agents build correctly.**

<!-- Row 1: Build Quality & Security -->
[![Build Status](https://github.com/peiman/ckeletin-go/actions/workflows/ci.yml/badge.svg)](https://github.com/peiman/ckeletin-go/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/codecov/c/github/peiman/ckeletin-go)](https://codecov.io/gh/peiman/ckeletin-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/peiman/ckeletin-go)](https://goreportcard.com/report/github.com/peiman/ckeletin-go)
[![CodeQL](https://github.com/peiman/ckeletin-go/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/peiman/ckeletin-go/security/code-scanning)

<!-- Row 2: Project Metadata -->
[![Version](https://img.shields.io/github/v/release/peiman/ckeletin-go)](https://github.com/peiman/ckeletin-go/releases)
[![License](https://img.shields.io/github/license/peiman/ckeletin-go)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/peiman/ckeletin-go.svg)](https://pkg.go.dev/github.com/peiman/ckeletin-go)
[![Go Version](https://img.shields.io/github/go-mod/go-version/peiman/ckeletin-go)](https://github.com/peiman/ckeletin-go/blob/main/go.mod)

<!-- Row 3: Community & Activity -->
[![GitHub stars](https://img.shields.io/github/stars/peiman/ckeletin-go?style=social)](https://github.com/peiman/ckeletin-go/stargazers)
[![Last Commit](https://img.shields.io/github/last-commit/peiman/ckeletin-go)](https://github.com/peiman/ckeletin-go/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

</div>

The version badge is the application release. The framework version a derived project fetches is in `.ckeletin/VERSION`. It is 0.2.24.

---

## TL;DR

ckeletin-go is an AI-first Go CLI framework with automated checks for common architectural mistakes. You get production-ready infrastructure with an updatable framework layer, so you can focus on your feature.

- **AI agents build correctly here** — `AGENTS.md`, `CLAUDE.md`, hooks, and automated enforcement mean agents follow your architecture, not fight it
- **Updatable framework** — `.ckeletin/` updates independently via `task ckeletin:update`. Your code is never touched. AI agent infrastructure improves automatically
- **Read the code in 5 minutes** — Ultra-thin commands (run functions ≤30 lines, enforced). No framework magic to decode
- **Ship with confidence** — ≥85% test coverage, automated architecture validation, GPL/AGPL blocking
- **One command setup** — `task init name=myapp module=...` updates 40+ files. Start coding in 2 minutes

```bash
git clone https://github.com/peiman/ckeletin-go.git && cd ckeletin-go
task setup && task init name=myapp module=github.com/you/myapp
task build && ./myapp ping
```

Or [open in GitHub Codespaces](https://github.com/codespaces/new?hide_repo_select=true&repo=peiman/ckeletin-go) for a pre-configured environment with all tools installed.

---

## Who Is This For?

**You use AI coding agents and need them to produce correct code.**
The layered AI configuration — `AGENTS.md`, `CLAUDE.md`, hooks, enforcement — means agents work within your architecture, not around it. This is what "agent-ready" actually looks like.

**You want to make your own codebase agent-ready.**
Study the pattern: `AGENTS.md` → behavioral rules → automated hooks → machine-checkable enforcement. It works in any project.

**Your boss needs a CLI tool by next sprint. You've never built one.**
Clone, `task init`, and you have production-ready infrastructure in 2 minutes. The ADRs teach you the patterns as you build.

**You're a senior dev who's tired of rebuilding the same scaffolding.**
The updatable framework means you set up once and receive improvements over time. The enforced patterns mean your code stays clean even as the team grows.

---

## Agent-Ready Architecture

Most scaffolds produce code that AI agents can write *in* but not write *well in*. Agents guess at conventions, misconfigure flags, and drift from intended patterns. The [enforcement audit](.ckeletin/docs/adr/014-adr-enforcement-policy.md#enforcement-audit) shows which mistakes tools catch and which decisions need review.

### The AI Configuration Stack

```
AGENTS.md          → Universal project guide (any AI assistant)
CLAUDE.md          → Claude Code-specific behavioral rules
.claude/rules/     → Granular rules loaded automatically
.claude/hooks.json → Auto-installs tools, validates commits
task check         → Single gateway that catches all violations
```

**`AGENTS.md`** is the project guide every agent reads: commands, where code goes, hard rules, and troubleshooting. Provider files do not restate it.

**`CLAUDE.md`** imports `AGENTS.md` and adds only Claude Code behavior (how to edit files, hooks, unused variables).

**Hooks and enforcement** close the loop. SessionStart hooks auto-install tools. Pre-commit hooks validate changes. `task check` runs the same quality gates regardless of who wrote the code.

### Why This Matters

- **Determinism**: `task test` always runs the right flags. Agents don't guess `go test -race -coverprofile=... -count=1 ./...`
- **Architectural memory**: ADRs explain *why* patterns exist, preventing agents from optimizing away guardrails they don't understand
- **Enforcement** is tracked in the [framework audit](.ckeletin/docs/adr/014-adr-enforcement-policy.md#enforcement-audit), including decisions that still need human judgment.
- **Framework evolution**: `task ckeletin:update` improves the AI configuration alongside everything else

### Using With AI Agents

**Claude Code**: Reads `CLAUDE.md`, which imports `AGENTS.md`. Hooks fire on session start. No configuration needed.

**Cursor / Copilot / Codex**: Read `AGENTS.md` directly. `.cursorrules` and `.github/copilot-instructions.md` point at the same file.

**The pattern is reusable.** The `AGENTS.md` → rules → hooks → enforcement approach works in any codebase. ckeletin-go is a reference implementation.

---

## What You Get

ckeletin-go is both a **scaffold** (fork, customize, ship) and a **framework** (updatable infrastructure that keeps working for you):

```
myapp/
├── .ckeletin/              # FRAMEWORK — updated via `task ckeletin:update`
│   ├── Taskfile.yml        # Quality checks, build tasks, validation
│   ├── pkg/                # Config registry, logger, testutil packages
│   ├── scripts/            # Enforcement scripts (architecture, patterns, security)
│   └── docs/adr/           # Framework ADRs (000-099)
│
├── cmd/                    # YOUR commands (ultra-thin, run funcs ≤30 lines)
├── internal/               # YOUR business logic
├── pkg/                    # YOUR public reusable packages
├── docs/adr/               # YOUR ADRs (100+)
├── Taskfile.yml            # YOUR task aliases + custom tasks
└── .golangci.yml           # YOUR tool configs (customize freely)
```

**The scaffold** gets you started: clone, `task init`, customize `cmd/` and `internal/`, ship.

**The framework** keeps working: enforced architecture, validated patterns, type-safe config, structured logging — all updated independently of your code via `task ckeletin:update`.

**AI agents improve with the framework.** When `.ckeletin/` updates, the AI configuration stack — validation scripts, enforcement rules, task definitions — evolves with it. Your agent gets more effective over time without you changing anything.

## Built with ckeletin-go? Show it

<!-- ckeletin:keep-upstream-names -->
[![Built with ckeletin-go](https://raw.githubusercontent.com/peiman/ckeletin-go/main/logo/built-with-ckeletin-go.svg)](https://github.com/peiman/ckeletin-go)

This credit can be removed.

The image means this project is built on ckeletin-go. It does not mean ckeletin-go endorsed or reviewed the project. Use the image unchanged and link it to the repository above. The badge is a credit, not the licence notice.

Markdown:

```markdown
[![Built with ckeletin-go](https://raw.githubusercontent.com/peiman/ckeletin-go/main/logo/built-with-ckeletin-go.svg)](https://github.com/peiman/ckeletin-go)
```

HTML:

```html
<a href="https://github.com/peiman/ckeletin-go">
  <img src="https://raw.githubusercontent.com/peiman/ckeletin-go/main/logo/built-with-ckeletin-go.svg" alt="Built with ckeletin-go" height="20">
</a>
```

Plain text, for a file nobody renders:

```text
Built with ckeletin-go · https://github.com/peiman/ckeletin-go
```

Projects that use it are listed in [SHOWCASE.md](SHOWCASE.md).
<!-- /ckeletin:keep-upstream-names -->

---

## Quick Start

1. **Clone and set up tools:**
   ```bash
   git clone https://github.com/peiman/ckeletin-go.git
   cd ckeletin-go
   task setup
   ```

2. **Initialize with your project details:**
   ```bash
   task init name=myapp module=github.com/you/myapp
   ```
   This updates module path, imports (40+ files), binary name, and config — automatically.

3. **Build and run:**
   ```bash
   task build
   ./myapp ping
   ```

**Alternative:** [Open in GitHub Codespaces](https://github.com/codespaces/new?hide_repo_select=true&repo=peiman/ckeletin-go) — all tools pre-installed, ready to go.

---

## Architecture

ckeletin-go follows a principled architecture with automated enforcement:

- **Layered architecture** — 4-layer pattern (Entry → Command → Business Logic → Infrastructure) with validation ([ADR-009](.ckeletin/docs/adr/009-layered-architecture-pattern.md))
- **JSON rendering** — Presentation code uses `.ckeletin/pkg/render` with only the Go standard library. Commands use `.ckeletin/pkg/output` for Cobra integration. Existing output callers keep their API ([ADR-015](.ckeletin/docs/adr/015-rendering-boundary.md)).
- **Ultra-thin commands** — Delegate business logic to `internal/`. Aim for 30 lines per `run*` function. New functions over 35 lines need a justified exemption ([ADR-001](.ckeletin/docs/adr/001-ultra-thin-command-pattern.md))
- **Centralized configuration** — Type-safe registry with auto-generated constants ([ADR-002](.ckeletin/docs/adr/002-centralized-configuration-registry.md))
- **Dependency injection** — Over mocking, for testability ([ADR-003](.ckeletin/docs/adr/003-dependency-injection-over-mocking.md))
- **Dual-tool license compliance** — Source + binary analysis ([ADR-011](.ckeletin/docs/adr/011-license-compliance.md))
- **Dev-only commands** — Via build tags ([ADR-012](.ckeletin/docs/adr/012-dev-commands-build-tags.md))
- **Enforcement audit** — See which decisions automated checks cover and where reviewers still need to exercise judgment ([ADR-014](.ckeletin/docs/adr/014-adr-enforcement-policy.md))

All architectural decisions are documented in **[Architecture Decision Records](docs/adr/)**.

---

## Key Features

- **Modular Command Structure**: Add, remove, or update commands without breaking the rest
- **Layered Architecture**: Enforced 4-layer pattern with automated validation to prevent drift
- **Structured Logging**: Zerolog dual output (console + file) for debugging and production
- **Bubble Tea UI**: Optional interactive terminal UIs
- **Single-Source Configuration**: Defaults in config files, overrides via env vars and flags
- **Enterprise License Compliance**: Dual-tool checking with automatic GPL/AGPL blocking ([ADR-011](.ckeletin/docs/adr/011-license-compliance.md))
- **Task Automation**: One Taskfile for all build, test, and lint commands
- **High Test Coverage**: ≥85% enforced by CI. Hundreds of real tests
- **Beautiful Check Output**: `pkg/checkmate` — thread-safe, TTY-aware terminal output library

---

## Getting Started

### Prerequisites

- **Go**: Version specified in `.go-version` (the single source of truth)
- **Task**: Install from [taskfile.dev](https://taskfile.dev/#/installation)
- **Git**: For version control

### Build from Source

```bash
git clone https://github.com/peiman/ckeletin-go.git
cd ckeletin-go
task setup && task build
```

### Using the Scaffold

```bash
task init name=myapp module=github.com/myuser/myapp
```

This single command updates module path, imports (40+ files), binary name, and config. Then:

```bash
task check    # Run quality checks
task build    # Build your binary
./myapp --version
```

---

## Configuration

Viper-based configuration with a centralized registry ([ADR-002](.ckeletin/docs/adr/002-centralized-configuration-registry.md)). Precedence (highest to lowest): command-line flags → environment variables → config file → defaults.

Use `--config PATH` to select a file. Otherwise, the CLI checks the working
directory first. In the default XDG mode it then looks under
`$XDG_CONFIG_HOME/myapp/` or, if that variable is unset or empty,
`~/.config/myapp/`. Run `myapp --help` to see the search paths on your machine.

```yaml
# config.yaml
app:
  log_level: "debug"
  ping:
    output_message: "Hello World!"
```

```bash
export MYAPP_APP_LOG_LEVEL="debug"           # Environment override
./myapp ping --message "Hi there!" --color yellow  # Flag override
```

By default, `myapp` writes its audit log under the current user's state directory.
On macOS and Linux, look in `$XDG_STATE_HOME/myapp/logs/app.log` or
`~/.local/state/myapp/logs/app.log` if the variable is missing or relative.
On Windows, look in `%LOCALAPPDATA%\myapp\logs\app.log` (fallback
`%USERPROFILE%\AppData\Local`). The `<user-state>` shown in help represents
this location. No log directory is needed in the caller's folder.

Use `--log-file-path`, `MYAPP_APP_LOG_FILE_PATH` or `app.log.file_path` to choose
a different file. Explicit relative paths still resolve from the working directory.
An inaccessible destination stops the command before it runs.

See [Configuration Reference](docs/configuration.md) for all options, auto-generated docs, and config templates.

---

## Commands

Built-in commands: `ping` (demo), `config validate` (file + per-option validation), `docs config` (config reference docs), `catalog` (machine-readable command catalog), and `completion` (shell completions). Dev builds (`task build:dev`) add `check` (quality gates) and the `dev` group (`config`, `doctor`, `progress`). Environment health checks run via `task doctor`.

```bash
./myapp ping --message "Hello!" --color cyan
./myapp config validate
./myapp catalog
task doctor
```

`./myapp --output json catalog` lists dispatched commands in `data.commands`
and inherited flags in `data.global_flags`. For parser controls, look up
`data.parser_exits` by `path`. The empty array means the root. The root
reports `--help`, `--version` and the `help` command. The `["ping"]` row
reports `--help`. Use `--output json --version` on its own. Both
`ping --version` and `--version ping` fail.

When present, `data.root_flags` describes ordinary options local to the root.
With the default Cobra traversal, they apply to a root invocation only.
These two extension fields are optional. Clients should allow unknown
fields and consult command help when metadata is absent. Existing generated
projects own `cmd/catalog.go` and its tests. A framework update leaves
those files unchanged.

For a command with one positional argument, use
`withPositional(cmd, "id", true)` in the command layer before registration.
Pass the bare command name in `Use` and leave `Args` unset. The helper sets
the help label and validation, and publishes the name and requiredness in
`positional_args`. Set `ValidArgs` first for a fixed choice list, as in
`completion`. With custom validators the field is omitted. Check command
help before assuming a missing field means no arguments.

Add new commands with `task generate:command name=mycommand`. See [Command Reference](docs/commands.md) for details.

---

## Development Workflow

All commands defined in `Taskfile.yml` — used identically in local dev, pre-commit hooks, and CI:

```bash
task check     # Run all quality checks (mandatory before commits)
task test      # Run tests with coverage
task build     # Build the binary
task format    # Format all Go code
task doctor    # Check environment health
```

See [Development Workflow](docs/development-workflow.md) for the full reference including tools, license compliance, CI, and releases.

---

## Framework Updates

Your project code and the framework layer are independent:

```bash
task ckeletin:test:upgrade               # Check the installed updater and configuration generators
task ckeletin:update:dry-run             # Preview changes (safe)
task ckeletin:update:check-compatibility # Prepare, build and test in a temporary copy
task ckeletin:update                     # Apply update (creates a commit)
task ckeletin:update discard_local=1     # Discard a committed local framework edit
```

The updater ships its own veto and generator tests. [Keep your project assertions](docs/framework-updates.md#keeping-project-tests-when-the-updater-changes) when migrating older tests.

After an update, `task validate:constants` scans your commands for hardcoded lookup keys.
If it flags `getConfigValueWithFlags`, keep the flag name and use the generated
constant for the third argument. See [ADR-005](.ckeletin/docs/adr/005-auto-generated-config-constants.md#enforcement).

Projects with [only framework settings](docs/framework-updates.md#projects-without-command-options) can omit `internal/config/commands`. If present, the package must compile.

Set [`PREVIEW_TASK`](docs/framework-updates.md#step-2-check-compatibility) to require a project task in the temporary copy before replacement. The default preview prepares the candidate, builds the application and tests the framework.

A local edit under `.ckeletin/` stops the update until you keep it or pass `discard_local=1` for a committed difference. Uncommitted changes always stop. Project defaults live in `internal/projectdefaults/ckeletin-project.toml`, outside the framework tree.

| Framework (`.ckeletin/`) | Project (yours) |
|--------------------------|-----------------|
| `Taskfile.yml` — Quality checks, build tasks | `Taskfile.yml` — Your aliases + custom tasks |
| `pkg/config/` — Configuration registry | `cmd/*.go` — Your commands |
| `pkg/logger/` — Zerolog dual-output logging | `internal/` — Your business logic |
| `scripts/` — Validation and check scripts | `pkg/` — Your public packages |
| `docs/adr/000-099` — Framework decisions | `docs/adr/100+` — Your decisions |

See [Framework Update Guide](docs/framework-updates.md) for the safe update workflow, breaking change handling, and how AI agents can manage updates.

---

## Contributing

The Consumer acceptance PR check builds this commit in a new application and
exercises updates from released projects. See the [shared suite](https://github.com/peiman/ckeletin/tree/main/acceptance)
and [recovery steps](docs/framework-updates.md#recovering-an-interrupted-update).

1. Fork & create a feature branch
2. Make changes, run `task check`
3. Commit with [Conventional Commits](https://www.conventionalcommits.org/) format
4. Open a PR against `main`

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

---

## License

MIT License. See [LICENSE](LICENSE).
