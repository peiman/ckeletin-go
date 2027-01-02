# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `task validate:constants` now flags literal configuration keys passed directly to `getConfigValueWithFlags` in command files. Replace the third argument with the generated constant. The check travels with framework updates.

- JSON `catalog` now lists help and version controls in `parser_exits` and ordinary root-only options in `root_flags` when present. Strict decoders must allow the new fields. See the [command guide](README.md#commands).

- `task ckeletin:test:upgrade` checks project vetoes and configuration generation using the installed framework. [Migration notes](docs/framework-updates.md#keeping-project-tests-when-the-updater-changes) explain how existing projects can share the fixture and retain their own assertions.

- The JSON catalog describes the optional shell for `completion` and lists its accepted values. New projects can register one positional argument with `withPositional`.

### Changed

- The conformance check compares the framework audit with the numbered decisions and flags missing enforcement details. It also rejects a Full rating when the audit row or the decision’s ADR-001-style list identifies a gap.

- The conformance report targets spec 0.20.0. CL-001 separates the root changelog check from the review of which history maintainers treat as authoritative.

- The catalog omits the optional `exclusive_groups` and `value_count` fields. Callers cannot infer flag relationships or total positional counts from their absence.

- Framework releases run conformance against the current spec before committing or tagging the prepared version. A failed gate restores the previous version and changelog.

- Adopt spec 0.17.0. Cobra handles help, the version flag and usage errors before logging starts. The documentation check now compares delivered bytes with the audit record.

- Presentation code now writes JSON through the standard-library renderer. Commands and existing consumers can keep using the output API.
- The spec 0.16.0 report identifies declarations and the spec digest. Check results and human review have separate evidence. A reviewer may approve the changelog unchanged.

### Fixed

- `task test:coverage` now runs the main test suite once for both coverage checks. A package still needs its own tests for project coverage. The patch check also counts hits from other packages.

- Patch coverage uses the locally fetched `origin/main` before local `main`. Set `BASE_BRANCH` for another target. A missing base or failed comparison now stops the check instead of passing an empty patch.

- GitHub releases show the tagged section of `CHANGELOG.md` under **What changed** without a second list of commits. Before tagging, add one dated section for that version and review its contents. The release job stops if the section is missing, empty or duplicated. Existing projects own their release workflow and GoReleaser configuration.

- `task validate:commands` accepts non-English exemption reasons on or next to the marker. It ignores markers in Go strings and block comments. If a file relied on a header such as a copyright notice, add a reason explaining the exception.

- New Go projects generate portable configuration guides. `docs config` explains the search order without saving the author's local directory. `--help` still shows the resolved paths. Existing projects own the documentation generator, so a framework update leaves it unchanged.

- New commands generated with `task generate:command` pass the layer check without a manual logging fix.

- Framework updates accept configuration constants regenerated from committed application options. Manual changes still stop the update. Register application keys in `internal/config/commands/`.

- Update previews exclude routine project renames. The dry run compares upstream revisions. The compatibility check shows prepared changes, including migrated support files, and skips the update recommendation when nothing would change.

- `task init` now writes the application’s environment prefix in the configuration guide and examples. Generated Bash exports preserve spaces and punctuation. Existing projects own their documentation and renderer. After adopting the renderer change, rerun `task generate:docs:config` and review the prefixes in `docs/examples/`.

- The SBOM check distinguishes findings at the configured severity threshold from Grype errors. Both still fail the check. An empty report directory now triggers generation. Run `task check:sbom:vulns` for the full details.

- Default audit logs now use per-user application state, so commands work in read-only directories. Explicit destinations still take precedence. Existing logs stay where they are.

- Projects without `internal/config/commands` can regenerate framework keys and schemas. If the package exists, a broken import still stops generation and the update preview.

- Concurrent checks save timing history through separate temporary files. On Windows, writers that shared a timestamp could lose the entire history.

- The guide check catches direct provider instructions beside a file reference and accepts neutral text such as `nextCursor`. Other wording still needs review.

- Windows and macOS pull requests now check that the report generator accepts a valid proof and rejects invalid ones.

- Conformance rejects a missing or blank `AGENTS.md`. The guide test runs in a temporary project and leaves the working copy in place. Reviewers assess completeness without requiring specific English headings.

- Provider guide checks now catch links that still say `AGENTS.md` but point at another file, even when a working import is present.

- The conformance mapping names the regression tests for missing proof and dangling test references.

- `task generate:conformance-report` rejects incomplete mappings offline using the pinned spec manifest. Release checks still require the current spec.

- Report invalid project defaults in the requested output format. A typo in the embedded file no longer panics at startup or blocks help.

- Check Go test imports for gomock, mockery and testify/mock even when Semgrep skips test files. The Semgrep rule now covers mockery and files outside the main package directories.

- The architecture test now creates its own temporary package and checks the exact linter diagnostic. It leaves existing packages alone. The layer report classifies `internal/progress` as infrastructure, following ADR-009.

- Check the startup code in `main.go`. The entry test catches configuration reads, extra work and changes to the command exit status even in a short file.

- Check exact Go directory names and parse public imports. The package check catches raw-string imports and ignores comments.

- Restrict business packages to infrastructure and the Go standard library. The layering check now rejects direct imports of logging, configuration and terminal libraries.

- Audit the full `config validate` report after delivery. In JSON, read warning and failure reports from `error.details`. The `data` field is now null on failure. Successful reports stay in `data`.

- Record the shell, destination, byte count and SHA-256 digest after a completion script is written. If audit startup fails, the command returns an error before writing the script.

- Audit generated documentation after delivery with its destination, size and SHA-256 digest. Failed writes no longer claim delivery.
- Validate all release dates and comparison links. Correct the date of v0.6.0 to match its publication.
- Exercise the project coverage floor with 849 and 850 covered statements out of 1,000.

## [0.14.2] - 2026-12-15

### Fixed

- The Go release job now generates build provenance for the platform archives and `checksums.txt`. A read-only job verifies the published downloads against the release tag and commit. Previously, GitHub could skip provenance generation when publishing with the default token.
- GoReleaser ignores `framework-v*` tags when choosing the CLI version for snapshot builds.
- GitHub release notes link to the comparison between tags at the repository root. The link is omitted when no previous tag or GitHub repository is available.

### Changed

- The shared consumer checks and the weekly Task installer now use GitHub Actions that run on Node 24. The framework remains at 0.2.24.

## [0.14.1] - 2026-12-14

### Fixed

- Framework 0.2.24 compares an installed release with the commit that introduced its version once upstream advances. Work between releases could make a clean installation look modified or hide a committed local edit.
- On Windows, the updater now reads the upstream version by commit ID. An unreadable or empty version stops the update on every platform.
- Updates preserve the permissions of `.go-arch-lint.yml` and leave the file in place when nothing changes. A dependency path ending in `pkg/**` no longer triggers removal of the local package component.

### Changed

- Consumer checks now exercise upgrades from a released application, protect committed edits that match unreleased upstream changes and verify file permissions on the first repeated update.

**Upgrading an existing project**

An untouched 0.2.23 installation can install `framework-v0.2.24` without discarding changes. Projects on 0.2.20 through 0.2.22 still run the older updater. Review the [migration notes](https://github.com/peiman/ckeletin-go/releases/tag/v0.14.0) if it reports `local_difference`.

## [0.14.0] - 2026-12-13

### Security

- **Go toolchain bumped to 1.26.12**: `.go-version` and `go.mod` pick up GO-2026-7052 in `net/http`. `govulncheck` reported it as reachable on 1.26.11 after the Charm patch bump. CI installs this version from `.go-version`.

### Changed

- The README says the version badge is the application release, and names framework 0.2.23. The "built with" credit sits after the project story.

### Added

- The upstream PR check exercises fresh and released applications, update retries and interrupted checkout recovery against the proposed commit. The conformance report covers spec 0.15.0.

- **A "built with ckeletin-go" credit.** The image, the copy-paste lines, and the project list are in the README and `SHOWCASE.md`. A new project keeps the credit. The link still points at ckeletin-go.

- **`task release:framework` writes the framework version.** Feature commits leave notes under `[Unreleased]` and do not edit `.ckeletin/VERSION`. The command bumps that version, moves the notes under the new heading, commits, and tags `framework-vX.Y.Z`. `push=1` publishes the commit and the tag. App tags stay `vX.Y.Z` and are what publish binaries.

### Fixed

- Windows updates use temporary paths shared by Git Bash and Go, extract previews with the system tar and emit valid JSON with CRLF version files. The conformance fixture uses local data on every platform. The required consumer check now includes fresh applications and updater tests on Windows and macOS.

- `task ckeletin:update` reports `prepare_failed` and `committed: false` when checkout, rewriting, dependency resolution, generation, migration or staging fails.

- Framework updates preserve application files and staged work. The UI records JSON payloads in the audit log and records success only after writing the output. Conformance rejects unmet requirements and spec version drift.

- **Framework logging and the reference root.** JSON mode records status and result lines in the log file. `Ask` requires a newline. A log line has each key once. An empty file level is debug. Two processes can share a log file. A panic keeps its stack in the log file. The console time format uses the product prefix. A display can hold the console. `SetEnvPrefix`, `SetStartupCheck`, `SetConfigStatusLevel`, and `SetExtendedRootFlags` are how an application adopts the reference root.

- **Framework output checks and prompts.** The output allowlist rejects a repeated path and `count=0`, ignores comments, and catches writes to stderr. It always reads `.ckeletin-output-allowlist`. `output.Ask` reads one answer on a terminal and refuses otherwise. An audit record of a result or status write keeps at most 4096 bytes.

- **A lint failure with no file location shows the tool's own message.** A loader or cache error from `golangci-lint` names no `.go` file. The check used to report only "found issues".

- **Framework 0.2.19**: a rendered error that returns nil is audited. An output allowlist line without a pin fails. `ckeletin:update commit=false` still runs the build and the tests.

## [0.13.5] - 2026-11-23

### Fixed

- **Framework 0.2.18**: usage errors keep their real message when an output alias sits below the root. Env-driven JSON mode covers those errors. A success envelope no longer hides a later error. `ckeletin:update` does not skip hooks. The Windows test job waits 40 minutes.

## [0.13.4] - 2026-11-23

### Fixed

- **Framework 0.2.17**: `--format` (an alias of `--output`) drives logger silence, and alias text shows warnings when config says json. A command that renders `status: error` exits non-zero; a rendered success exits 0. `--output json` on a parse error prints one JSON envelope with `command` null. An unknown command in text mode prints only `Error: …`. A panic becomes that same error document and a non-zero exit. Shadow lines are not copied to stderr at debug. `output.Setup` is the derived-app wiring. `output.Coded` sets `error.code`. An empty console-time-format environment variable clears the timestamp. The output-pattern check does not skip every directory named `ui`.

## [0.13.3] - 2026-11-23

### Fixed

- **Framework 0.2.16**: the audit-file test closes the log before Windows deletes its temp directory.

## [0.13.2] - 2026-11-23

### Fixed

- **Framework 0.2.15**: a second logger init closes the previous audit file, and the post-update migration writes LF line endings.

## [0.13.1] - 2026-11-23

### Fixed

- **Framework 0.2.14**: restoring the logger closes the audit file, so Windows can delete a test directory. The framework changelog check ignores Git's CRLF warning. The post-update migration prints UTF-8 on Windows.

## [0.13.0] - 2026-11-23

### Added

- **Framework 0.2.3**: `task ckeletin:update` stops when `.ckeletin/` has uncommitted changes or a committed local difference, shows the diff, and does not replace the tree. `discard_local=1` discards a committed difference and says so. Project defaults belong in `internal/projectdefaults/ckeletin-project.toml`, outside `.ckeletin/`, and override only the framework default.

- **Framework 0.2.2**: `task validate:commands:baseline` records a project's existing long `run*` functions in `.ckeletin-command-baseline`, so a project can adopt the 35-line limit and then shrink them one at a time. Recorded functions warn; growth, stale entries and new long functions fail. See ADR-001.

### Changed

- **Conformance report is spec 0.14.0.** The envelope status and the process exit agree, and `command` is the full path without the program name. The published report was spec 0.13.1.

- **Go toolchain bumped to 1.26.11**: `.go-version` and `go.mod` pick up the standard-library fixes through 1.26.11. CI installs this version from `.go-version`, so `task setup:latest` can build current tools such as grype. grype v0.122.1 needs Go ≥ 1.26.10, and 1.26.9 with `GOTOOLCHAIN=local` failed the install.

- **Framework 0.2.13**: the audit log is on by default. `app.log.file_enabled` was false. A fresh command writes `./logs/<app>.log` (directory 0700, file 0600). `--log-file-enabled=false` still turns it off. An unwritable log directory exits non-zero with one JSON error envelope and does not panic. The console log level defaults to warn. `app.log_level` was `info`. `app.log.console_level` still wins when it is set. When both are empty the console level is warn. `app.log.file_level` does not follow `app.log_level`; empty or invalid stays debug. A fresh command no longer prints info lines unless the level is lowered. With file logging on, "File logging enabled" is a debug line, so it is not on stderr at info or warn. `logger.Component` and `logger.SetDefaultFields` write to that same console and audit file. `--log-level`, `--log-level-console`, and `--log-level-file` are the standard flags for `app.log_level`, `app.log.console_level`, and `app.log.file_level`. The environment variables are `CKELETIN_GO_APP_LOG_LEVEL`, `CKELETIN_GO_APP_LOG_CONSOLE_LEVEL`, and `CKELETIN_GO_APP_LOG_FILE_LEVEL`. A flag wins over the environment, which wins over the config file. In JSON mode, a successful command that wrote nothing prints one success envelope with `data` null. A command marked exempt, including shell completion, prints its own output instead. `task check` runs the output-pattern scan. `.ckeletin-output-allowlist` names any extra path that must write directly. `task check:fast` runs the binary license scan, so a pull request cannot merge a dependency the source scan would miss.

- **Framework 0.2.12**: a nested command's JSON envelope uses the full path without the program name (`docs config`, not `config`). `--version --output json` reports `"command": "version"`. Console log lines follow `app.log.console_time_format` (default RFC3339; empty omits only the console timestamp). Invalid `--output` exits 2. Business logic reports through `progress.Reporter`. Only `cmd/` and the presentation packages import `pkg/output`.

- **Dependency updates**: indirect Go modules `charmbracelet/x/ansi` 0.11.9, `go-cmp` 0.7.0, `go-colorful` 1.4.1, `go-colorable` 0.1.16, `go-runewidth` 0.0.31, `go-toml` 2.4.3, `go-internal` 1.16.0, `go-diff` 1.4.0, and `xo/terminfo` 1.2.0. `golang.org/x/exp` is no longer required. `github/codeql-action/upload-sarif` is 4.39.0. Direct modules were already current.

- **Framework 0.2.1**: `task check` tells you when upstream `.ckeletin/VERSION` is a newer semver. The notice does not fail the build. `task ckeletin:check-update format=json` prints `current`, `latest`, and `update_available`. `task ckeletin:update` prints `CKELETIN_UPDATE_RESULT` with the version before and after.

### Fixed

- **Framework 0.2.11**: `task check` runs the framework changelog gate before the binary prints `All N Checks Passed`. A missing `.ckeletin/CHANGELOG.md` entry fails the command without a green summary.

- **Framework 0.2.10**: `mkdir -p … || return` is not a lock. `mkdir -p` succeeds when the directory already exists. `--parents` and a short cluster such as `-pm` are the same. `mkdir "$LOCK" || exit` and `if mkdir "$LOCK"` are still locks. `mkdir -p` of a path named like a lock is still flagged.

- **Framework 0.2.9**: the license check and the license report export `GOROOT` from `go env GOROOT` before they run `go-licenses`. A module whose toolchain is newer than the Go that built the tool no longer fails with "Package fmt does not have module info".

- **Framework 0.2.9**: `task ckeletin:check:release:drift` reports a GoReleaser config that is valid but deprecated as deprecated. GoReleaser v2.15 exits 1 for that case. A config goreleaser rejects is still invalid.

- **Framework 0.2.9**: the framework changelog gate ignores `.ckeletin/cache/`. `task check` rewrites `.ckeletin/cache/.last-update-check`, and that stamp is not a framework change. The directory stays gitignored.

- **Framework 0.2.8**: `task check` flags a shell script that uses `mkdir` as a lock. Two concurrent `mkdir` calls can both succeed on ubuntu-26.04. The check names the noclobber replacement. Creating a directory with `mkdir -p` still passes.

- **Framework 0.2.8**: `task test:scaffold` allows 40 minutes. The scaffold tests run two nested `task check`s, which do not finish inside Go's 10 minute default.

- **Framework 0.2.7**: the update notice reads the upstream version on Windows. Git Bash was rewriting the `git show` argument, so the notice stayed silent even after a successful fetch.

- **Framework 0.2.6**: a CRLF checkout is not a local framework edit, so `task ckeletin:update` no longer stops on line endings alone. The update notice no longer wraps `git fetch` in Windows `timeout.exe`, which skipped the fetch and left the notice silent.

- The nightly and release test matrix installs yq 4.53.3, including on Windows, because the evidence-count check calls it.

- **Framework 0.2.5**: adding a project config key no longer fails the framework changelog gate. Regenerating `.ckeletin/pkg/config/keys_generated.go` is not a framework change. Any other change under `.ckeletin/` still needs a changelog edit.

- On `main`, CI keeps the `task check` output and the structure test reads that file. The full check runs once.

- Conformance evidence no longer states how many requirement IDs are mapped. `task conform` rejects a handwritten count, including one that still matches, so the sentence cannot go stale when a requirement is added.

- Global `--help` and `catalog` show a project default from `internal/projectdefaults/ckeletin-project.toml` on the root flags (`--log-level`, `--output`, and the other registry-backed global flags). Bare `--version` stays text unless `--output json` is passed. `--config` and `--config-path-mode` are unchanged. A flag, an environment variable, or a config file still wins.

- Command `--help` shows a project default from `internal/projectdefaults/ckeletin-project.toml` as the flag default. `dev config` reports that value as the default. Generated config docs do the same. A flag, an environment variable, or a config file still wins.

- **Framework 0.2.4**: a config file mode of 0644 no longer prints a permissions note at Info on every command. The note is Debug. Group-writable still warns. World-writable is still an error.

- **Framework 0.2.4**: golangci-lint is pinned to v2.15.0. A project overrides any tool pin with `CKELETIN_TOOL_<NAME>` in its own Taskfile, or on the task command line. Unset, the framework default is used. An update still replaces `.ckeletin/Taskfile.yml`.

- **Framework 0.2.4**: a framework update leaves a Go file marked `ckeletin:keep-upstream-names` unchanged, so the rename tools' fixtures keep the upstream module path. The test tasks run `.ckeletin/scripts` by path.

- **Framework 0.2.4**: `docs config` and `config.schema.json` publish a project default from `internal/projectdefaults/ckeletin-project.toml`. The registry keeps the framework default.

- **Framework 0.2.4**: a config option with `NoFlag` is config file or environment only. It stays in the registry and the generated docs, and flag registration does not create a flag for it.

## [0.12.0] - 2026-10-16

### Security

- **Dependency updates**: Go modules `go-isatty` 0.0.24, `testify` 1.12.1, `golang.org/x/text` 0.43.0, and `golang.org/x/sys` 0.49.0. GitHub Actions moved to current tags, including `actions/cache` v6 and `actions/setup-go` v7. `arduino/setup-task` stays on v2: v3 is GPL-3.0 and its July dependency-review failure could not be reproduced from expired logs. Dependabot now groups minor and patch updates and allows 10 open PRs, so one major bump cannot block the queue.
- **Go toolchain bumped to 1.26.9**: `.go-version` and `go.mod` pick up the standard-library fixes through 1.26.9, including the reachable `net/http` advisories present on 1.26.4. CI installs this version from `.go-version`, so `task setup:latest` can build current tools such as grype.

### Changed

- **Framework 0.2.0**: `.ckeletin/VERSION` moves off 0.1.0, and `.ckeletin/CHANGELOG.md` is the record a derived CLI receives on `task ckeletin:update`. `task generate:command` now lives in the framework Taskfile; the project task forwards it and passes `name`. `task check` fails when `.ckeletin/` changes without that changelog. Edits under `.ckeletin/docs/` are exempt. The update re-applies the derived project's module path and binary name in framework markdown, YAML, and Go tests, so checking out the same version does not fail that gate.
- **`task generate:command` emits a working command**: The generated command maps one string option through a `config.Key*` constant, refuses an empty value, and prints it with `ui.RenderSuccess`, so `--output json` carries the message. The generator registers `internal/<name>` in `.go-arch-lint.yml`, and `name=<name>` is passed through to the generator. `ping` stays the demo for color and the optional UI.
- **Agent guides**: `AGENTS.md` is the only project guide. `CLAUDE.md` imports it and keeps only Claude Code behavior. `.cursorrules`, `.github/copilot-instructions.md`, and `.claude/rules/task-commands.md` point at `AGENTS.md` instead of restating the rules.

### Added

- **`.license-ignore` for the source license check**: A module go-licenses cannot classify (for example MIT-0) never gets a license name, so `LICENSE_ALLOWED` cannot allow it. List its module path, one per line, in a repo-root `.license-ignore`. Each path is an extra `--ignore`. A module that is not listed still fails the check. This repository does not ship that file.
- **`catalog` command (CKSPEC-AGENT-006)**: Emits the CLI's command surface — commands, flags, and globals — as machine-readable JSON derived from the live Cobra command tree, so agents discover capabilities without parsing `--help` text. Conformance published against spec v0.8.0 (40/40 requirements met).
- **Complete `--version` output (CKSPEC-OUT-006)**: Now reports four fields — version, commit, build date, and working-tree state (clean/dirty/unknown) — and supports `--version --output json` (previously a latent `unknown command` error). Uninjected builds degrade to `unknown` instead of empty strings.
- **Validators for numeric and constrained config options**: Positive-integer validation for the `app.log.sampling_*` and `app.log.file_max_*` options, plus validators for `app.log.color_enabled` and `app.docs.output_format`, catch invalid values at startup.

### Changed

- **Dependency and tooling refresh**: Module updates (`golang.org/x/sys` 0.46, `x/text` 0.38, `go-runewidth` 0.0.24 with fresher Unicode width tables, `go-toml` 2.3.1, `locafero` 0.12.0 — direct dependencies were already current); tool pins bumped to golangci-lint 2.12.2, lefthook 2.1.9 (**v2 module path** `github.com/evilmartians/lefthook/v2` — install commands updated; run `lefthook install` once after syncing), goimports 0.45.0, yq 4.53.3, syft 1.45.1, and Task 3.51.1 in CI.
- **BREAKING — `pkg/checkmate` public API**: The exported `MockPrinter.Calls` field is replaced by the thread-safe `AllCalls()` accessor, and the unused `Theme.CategoryWidth`/`Theme.CategoryChar` fields are removed. `Theme.SummaryChar` is now actually applied to the summary-box border.
- **`pkg/checkmate` honors explicit themes on non-TTY writers**: A theme passed via `WithTheme` is no longer silently replaced by `MinimalTheme` when the writer is not a terminal; `ForceColors` now only retains a *default* theme and is documented as not forcing ANSI emission (color output is decided by the renderer for the writer).
- **The 30-line command rule is now a failing gate**: `run*` functions in `cmd/` pass at ≤30 lines, warn at 31–35, and fail `task check` above 35 (previously only an advisory warning at 80 lines per file); `ckeletin:allow-custom-command` markers without a justification also fail. ADR-001 documents the enforced contract; downstream projects inherit it via framework sync.

### Fixed

- **Layering check installs go-arch-lint v1.18.0** instead of `@latest`. Through v1.19.0 that linter reports false violations on Windows, so the worktree layering fixture skips there. Linux and macOS still run it. The unwritable-directory audit-log fixture also skips on Windows, because mode `0500` does not remove the owner's write access. The fail-closed case where a path component is a file still runs.
- **`check` classifies govulncheck the same way as the shell gate**: `ckeletin-go check` used to report every govulncheck failure as vulnerabilities found. Exit 3 is a finding, including a trace that mentions `dial tcp` or `timeout`. A different exit status is a network failure only when the output names the connectivity problem, and that failure is reported as a network error. Any other failure still counts as a finding.
- **`task check` accepts a newer Go and rescans a stale SBOM**: `.go-version` is the minimum toolchain. CI installs that version. A newer local Go passes; an older one fails. The SBOM scan regenerates a CycloneDX file that is older than `go.mod`, `go.sum`, or `.go-version`, and rebuilds the binary first when that is older than the module. `reports/sbom/` stays gitignored.
- **Integration tests no longer inherit `GIT_*`**: Git commands in the integration suite drop `GIT_DIR` and the other `GIT_*` variables. Under a hook in a worktree those variables point at the calling repository, so a temp-dir `git init` could set `core.bare=true` there and `git config` could write the test identity into it.
- **Vulnerability checks follow govulncheck's exit status**: A findings report exits 3. `check-vuln-fast.sh` and `check-deps.sh` used to grep that report for the word `timeout` and treat a call stack (`http2bufferedWriterTimeoutWriter`) as a network failure, so the pre-commit scan could exit 0 with vulnerabilities present. Exit 3 is now always a finding. A network failure is a different exit status whose text names the connectivity problem.
- **File-walking checks no longer descend into Claude Code worktrees**: `.claude/worktrees/` holds full nested module checkouts; stale copies there failed `task format`/`task check` (goimports walked in, and `task format` would even rewrite the foreign worktree's files) and broke `validate:layering` ("not attached to any component"). A shared scanner-exclusion list (`lib/check-output.sh`) now prunes excluded directories and any nested `go.mod`, go-arch-lint excludes `.claude/`, and a regression test pins the contract for format, layering, and SAST. Downstream projects inherit the script fix via framework sync plus a post-update migration for their `.go-arch-lint.yml` (reported by the daana-cli team — scanners that error on unbuildable nested code may silently skip it, degrading coverage behind a green summary).
- **JSON output mode keeps the audit log alive**: `--output json` previously disabled zerolog globally, silencing the audit log file along with stderr — contradicting the documented contract and dropping the shadow logs cited as CKSPEC-OUT-004 evidence. Only the console writer is disabled now; the audit file receives all entries. Env-var- and config-file-driven JSON mode are equally clean: pre-init log output is buffered and discarded in JSON mode (replayed to stderr in text mode), and init errors render the standard error envelope regardless of how JSON mode was activated.
- **A requested audit log that cannot be created fails the command**: When file logging is explicitly enabled but the log file cannot be opened (bad path, unwritable directory), the command now exits with an error instead of silently continuing without an audit trail — previously the warning was unobservable in JSON mode.
- **`config validate` runs semantic per-option validation**: Invalid values — e.g. a bad log level, color, or output format — now fail validation; previously this step was skipped entirely, so such configs passed. Errors caused by registry defaults (not present in the user's file) are labeled as such.
- **`docs config` propagates write errors**: Generators previously discarded write failures, so a truncated artifact (disk full, I/O error) could be reported as success — including a `success` JSON envelope. Write errors now fail the command.
- **`dev doctor` reads the minimum Go version from `.go-version`**: The hardcoded minimum had drifted behind the project requirement, green-lighting toolchains that could not build the module.
- **Progress UI failures are no longer silent**: If the interactive renderer cannot start (e.g. no TTY), the handler warns once per failure streak and resets for retry instead of permanently swallowing all subsequent progress events — and a renderer failure can no longer strand a concurrent progress call waiting forever.
- **`completion` help shows the actual binary name**: Shell examples previously rendered with an empty binary name because the help text was captured before the name was injected.
- **`docs config` YAML output is deterministic**: Group keys are sorted instead of relying on Go map iteration order, so regenerated documentation is byte-stable.
- **`pkg/checkmate` rendering no longer panics**: Negative padding from long summary titles and out-of-range progress percentages are clamped, failure-icon alignment uses visible width, and `New(WithTheme(nil))` and zero-value printers are safe.
- **`check` summary box aligns with multibyte characters**: Border math uses display width instead of byte length.
- **`dev doctor` compares Go versions numerically**: Lexicographic string comparison treated 1.9 as newer than 1.26.
- **Logger race and UTF-8 safety**: `SetConsoleLevel`/`SetFileLevel` and `SetMaxLogLength` are now race-free, string truncation (log sanitization and config-value limits) backs off to a rune boundary so it cannot emit invalid UTF-8, and the sampling init status message goes to the configured writer instead of writing before the logger is assigned.
- **Progress `TeaHandler` is reusable after `Stop`**: Calling `Start` again no longer panics, matching the contract of the other handlers.
- **Check scripts no longer fail silently**: Constants generation writes via a temp location so `keys_generated.go` cannot be corrupted by an interrupted run, coverage checks surface stderr and preserve the user's coverage file, and `install_tools.sh` installs the Taskfile-pinned tool versions instead of `@latest`.

### Security

- **`app.log.file_path` validated as an attack surface (ADR-004)**: Log file paths containing traversal components or resolving through symlinks are rejected at config load.
- **CI supply chain pinned tighter**: SHA-pinned `attest-build-provenance` in the provenance workflow, actionlint installed from a pinned release with sha256 verification, `.github/workflows/` no longer excluded from gitleaks secret scanning, the `cmd/` gosec exclusion narrowed to G204 only, and a single `.github/TASK_VERSION` consumed by all workflows.

## [0.11.0] - 2026-06-04

### Added

- **Self-enforcing CKSPEC conformance with machine-readable reports**: `task conform` parses `conformance-mapping.yaml` with a real YAML parser (mikefarah `yq`) and fails the build on an invalid mapping. ckeletin-go now publishes a deterministic `conformance-report.json` — `yq` extracts the data and the formatting is canonicalized, so it is byte-stable across tool versions and carries no timestamp — which the spec repo *aggregates* instead of hand-authoring each implementation's report. New requirements **CKSPEC-ENF-008** (anchored evidence), **ENF-009** (conformance release gate), and **ENF-010** (published machine-readable report); the spec advanced to v0.7.0.
- **Conformance release gate + weekly drift detector** (CKSPEC-ENF-009): a CI conformance job gates releases (the release job depends on it), and a scheduled run opens a deduplicated issue when the project drifts from the latest spec.
- **Framework staleness signals**: `task check` reports release-infrastructure drift (GoReleaser deprecations, stale pins) and nudges when `.ckeletin/` is behind upstream.
- **Single-sourced test environment setup**: one extension point shared by all `test:*` tasks (closes #95).

### Changed

- **BREAKING — `docs config` output-file flag renamed to `--output-file`**: The flag that writes generated documentation to a file is now `--output-file` (previously `--output`), so the global `--output` flag consistently selects the output _format_. Update any scripts that use `docs config --output <path>`. (Previously `docs config --output json` created a file literally named `json`.)
- **`config validate --output json` and `check --output json` now exit non-zero on failure**: Previously they exited `0` even when validation or checks failed, reporting the result only in the JSON envelope's `status`. Pipelines that gate on the process exit code will now correctly detect failures. The output is still exactly one JSON envelope.
- **Environment variables for non-string config are now honored**: Boolean, integer, float, and list config values supplied via environment variables (e.g. `CKELETIN_GO_APP_PING_UI=true`) now take effect; previously they were silently dropped to the type's zero value.
- **CI restructured into reusable workflows**: the cross-platform (ubuntu/macOS/windows) test matrix now runs nightly (change-guarded) and gates releases on tags, rather than on every merge; conformance runs as a standalone ~2-minute job, and PRs use a fast single-platform check.
- **Dependencies updated**: GitHub Actions (`setup-go`, `cache`, `codeql-action`, `goreleaser-action`, `upload-artifact`) and Go module dependencies bumped to current versions.

### Fixed

- **`config validate --output json` emits exactly one JSON envelope**: It no longer interleaves human-readable text with the JSON envelope, restoring the one-envelope-per-command contract for machine consumers.
- **`completion zsh|fish|powershell` generate the correct shell script**: The command previously ignored its argument and always emitted a bash script; each shell now gets its own script, and an unsupported shell is rejected.
- **Unparseable config values are no longer silently ignored**: A value that cannot be coerced to its declared type (e.g. a mistyped boolean like `…=yse`) is now logged at `WARN` (with the key and offending value) instead of silently becoming the zero value.
- **`task check` enforces the 85% project coverage threshold**: The coverage gate (`check-coverage-project.sh`) now runs as part of `task check`; previously overall coverage was measured but never gated.
- **Refreshed stale documentation**: Corrected the Go version reference (now points at `.go-version` as the source of truth) and the default config path (`~/.config/<binary>/config.yaml`), and documented the `app.output_format` and `app.check.*` configuration options.
- **Claude Code hooks now fire and work with current Claude Code**: Hooks were moved into `.claude/settings.json` so they actually run (closes #96); the PreToolUse commit-attribution guard now reads `.tool_input.command` and `exit 2`s to block (it had been silently inert against the current hook schema); the SessionStart tool-installer also runs on resume and clear, not just fresh startup.
- **Scaffold and test reliability**: Removed a hidden dependency on a built `./ckeletin-go` binary in the dependency-check test; scoped the scaffold pre-push hook to the framework and enforced hook/forwarding consistency (closes #100); made the test-environment prelude portable on Windows; and use a reliable subcommand probe in the `check` task.

### Security

- **Go toolchain bumped to 1.26.4** (via 1.26.3): picks up patched standard-library CVEs.

## [0.10.0] - 2026-04-14

### Added

- **Conformance generator (`task conform`)**: Automated CKSPEC conformance reporting — reads `conformance-mapping.yaml`, runs checks against all 35 spec requirements, validates completeness, and produces feedback signals. Supports `--json` for machine-readable output. 35/35 requirements met.
- **15 violation tests**: Prove enforcement mechanisms catch violations (CKSPEC-ENF-006). Cover architecture layering, CLI framework isolation, business logic isolation, output patterns, file organization, mock framework detection, and conformance infrastructure. Behind `//go:build conformance` tag.
- **CKSPEC-ARCH-003 enforcement**: `depOnAnyVendor:false` in `.go-arch-lint.yml` enables real vendor import checking. `canUse` rules now enforced — Cobra restricted to cmd/ layer. All legitimate vendors registered.
- **`.package-organization-allow` support**: Projects where `pkg/` intentionally wraps `internal/` (facade pattern) can create this file to exclude specific paths from the import check.
- **`task test:scaffold`**: Scaffold integration tests behind build tag for explicit invocation.
- **JSON output mode (`--output json`)**: Global persistent flag that switches all CLI output to a consistent JSON envelope (`{"status", "command", "data", "error"}`). Every command using `ui.RenderSuccess` gets JSON for free; complex commands can implement `ui.JSONResponder` for custom shapes. Stderr is silenced in JSON mode for clean programmatic consumption.
- **Config JSON Schema export**: `task generate:config:schema` produces `config.schema.json` from the config registry, enabling agents and tools to validate config files without reading Go source.
- **Cross-agent configuration**: Added `.cursorrules` (Cursor) and `.github/copilot-instructions.md` (GitHub Copilot) with essential project rules pointing to `AGENTS.md` as the source of truth.

### Changed

- **Shadow logs demoted to Debug**: `RenderSuccess`/`RenderError` shadow logs and operational status logs across `internal/` now use `log.Debug()` instead of `log.Info()`/`log.Error()`, preventing audit-stream noise on the console (ADR-013 compliance).
- **SBOM scans built binary**: `generate-sbom.sh` now uses `syft file:./binary` instead of `syft dir:.`, scanning only what ships. Eliminates false CVE positives from stale module cache artifacts. `PROJECT_NAME` derived from Taskfile, not hardcoded.
- **Scaffold tests moved to pre-push**: `task check` dropped from ~90s to ~19s. Scaffold integration tests (`TestScaffoldInit`, `TestFrameworkUpdate`) behind `//go:build scaffold` tag — run on pre-push and CI, skipped during development.
- **Scaffold init excludes framework artifacts**: `task init` now removes `test/conformance/`, `scaffold_init_test.go`, and `conformance-mapping.yaml` — downstream projects don't get framework development concerns.
- **CONVENTIONS.md deprecated**: Replaced with a deprecation notice pointing to `AGENTS.md` as the single source of truth for all project conventions.
- **`task setup` scoped to core tools**: Now installs only pinned dev tools. Optional security/audit tools (`grype`, `gitleaks`, etc.) no longer block setup on network failures. Use `task setup:all` for everything or `task setup:security` for just audit tools.

### Fixed

- **Goreleaser v2 deprecations**: `archives.format` → `formats`, `snapshot.name_template` → `version_template`, `brews` → `homebrew_casks`, cosign → `--bundle --new-bundle-format`. `goreleaser check` passes clean.
- **CI env var wiring**: `GITHUB_TOKEN` falls back to `secrets.GITHUB_TOKEN` when project-specific secret isn't set. `HOMEBREW_TAP_OWNER` now passed to goreleaser.
- **macOS bash 3.2 compatibility**: Replaced `read -r -d ''` (bash 4+) with `read -r` in update task.
- **`task check` fallback**: Falls back to `check:bash` when binary lacks `check` subcommand (dev build tag not present).
- **Post-update migration**: Warns about missing framework packages in `.go-arch-lint.yml` infrastructure component.
- **Stale scaffold binary**: Added `scaffold` to `.gitignore`. Prevented SBOM from picking up go1.26.1 stdlib via stale binary.
- **Framework update detects missing task forwardings**: `task ckeletin:update` now warns when new framework tasks lack project-level aliases in `Taskfile.yml`, with exact YAML to add.
- **Go version bumped to 1.26.2**: `.go-version` and `go.mod` synced to match installed toolchain.

## [0.9.1] - 2026-04-02

### Fixed

- SBOM vulnerability scan no longer blocks releases due to stale grype database
- Windows CI: fixed file locking in concurrent timing persistence tests
- CI: corrected fabricated SHA pins for cosign-installer and scan-action

## [0.9.0] - 2026-04-02

### Added

- **Agent-ready architecture**: Layered AI configuration stack (`AGENTS.md` → `CLAUDE.md` → `.claude/rules/` → hooks → `task check`) enables AI coding agents to produce correct, well-structured code within enforced architectural patterns
- **Framework versioning**: `.ckeletin/VERSION` tracks framework version; `task ckeletin:version` displays it
- **Framework update dry-run**: `task ckeletin:update:dry-run` previews framework changes without applying them
- **Framework health check**: `task ckeletin:health` shows version, local modifications, update availability, and import consistency
- **Pre-update compatibility check**: `task ckeletin:update:check-compatibility` tests latest framework against your code before committing
- **Improved command generator**: `task generate:command name=<name>` now scaffolds the full pattern — `cmd/`, `internal/`, tests, and config — in one command (was 8 manual steps)
- **Config-time validation**: Invalid config values (colors, log levels) are now caught at startup with clear error messages, not during command execution
- **AST-based import rewriting**: Framework updates and scaffold init now use `go/ast` for import path rewriting instead of `sed`, eliminating corruption of comments and string constants
- **XDG Base Directory compliance**: Platform-aware config, cache, and data paths (Linux XDG spec, macOS conventions, Windows standard paths)
- **Parallel check execution**: `--parallel` flag for `ckeletin-go check` runs checks concurrently within categories
- **Hybrid Go check command**: 23 checks across 6 categories with `--fail-fast` support and beautiful terminal output via `pkg/checkmate`
- **Scaffold workflow**: `task init name=myapp module=...` initializes a new project; `task ckeletin:update` pulls framework improvements
- **Development-only commands** (build tag `dev`):
  - `dev config` — configuration inspector (list, show, export, validate, search)
  - `dev doctor` — environment health checker
  - `dev progress` — development progress display
- **Golden file testing**: `task test:golden` for CLI output snapshot testing with cross-platform normalization
- **Fast quality checks**: `task check:fast` for rapid iteration (~2-3 min vs ~5-8 min)
- **Conventional commit enforcement**: Lefthook `commit-msg` hook validates commit message format
- **Binary signing**: Releases signed with keyless cosign via OIDC for supply chain verification
- **SBOM vulnerability scanning**: Release artifacts scanned with grype before publishing
- **SLSA provenance**: Cryptographic attestation of build environment for releases
- **Weekly fuzz testing**: Automated CI workflow runs fuzz tests every Sunday

### Changed

- **README restructured**: Leads with Smart + AI-agent readiness; new "Agent-Ready Architecture" and "Who Is This For?" sections; framework story integrated throughout
- **AGENTS.md reframed**: Positioned as a reusable reference implementation pattern for agent-ready codebases
- **`task build` defaults to dev builds**: Use `task build:prod` for production (previous behavior)
- **`task test` includes dev command tests**: Use `task test:prod` for production-only testing
- **Framework/project separation**: Framework code in `.ckeletin/`, tasks namespaced as `ckeletin:*`
- **Config path defaults**: XDG-style paths (`$XDG_CONFIG_HOME/<app>/config.yaml`) replace legacy `~/.<app>.yaml`
- **Go version**: Updated to 1.26.1
- **Windows support clarified**: Core functionality supported; interactive features may have limitations

### Security

- **Cosign binary signing** for release verification
- **SBOM scanning** at release time catches high-severity vulnerabilities
- **SLSA provenance** enables cryptographic build verification
- **Semgrep SAST** now runs on pull requests (previously main-only)
- **Atomic timing writes** prevent data corruption on concurrent check runs

### Removed

- **`.cursor/rules/` directory**: Consolidated into `CLAUDE.md`
- **Legacy `~/.<app>.yaml` config path**: Replaced by XDG-style paths

## [0.8.0] - 2025-11-15

### Added

- **Test Quality Improvements**:
  - Added `testify/assert` and `testify/require` for cleaner test assertions
  - Created `internal/testutil` package with standardized platform skip helpers:
    - `SkipOnWindows(t)` - Skip tests on Windows
    - `SkipOnWindowsWithReason(t, reason)` - Skip with custom message
    - `SkipOnNonWindows(t)` - Skip on non-Windows platforms
    - `SkipOnPlatform(t, platform)` - Skip on specific platform
  - Added `getExitCode()` helper in integration tests to eliminate duplicate error handling code
  - Created comprehensive `docs/testing-guide.md`:
    - Test patterns (table-driven, SETUP-EXECUTION-ASSERTION)
    - Platform-specific testing guidelines
    - Anti-patterns to avoid
    - Integration testing patterns
    - ADR-003 compliance examples
  - **Integrated race detection into quality checks**: `task check` now runs `test:race` automatically to catch concurrency bugs
  - **Achieved 100% coverage on cmd/ package**: Added test for `runPing` wrapper function (cmd/ping_test.go:222-256)
  - **Added ADR-000 task naming validator**: Automatically enforces `action:target` pattern
    - New task: `task validate:task-naming` (integrated into `task check`)
    - Provides smart suggestions for violations (e.g., "fuzz" → "Did you mean 'test:fuzz'?")
    - Detects typos using pattern matching (e.g., "tset:race" → "Did you mean 'test:race'?")
    - Prevents naming drift and guides contributors to correct patterns
  - **Added fuzz testing for config parsing**:
    - `FuzzValidateConfigValue` in internal/config/limits_test.go - tests string limits, nested structures, type conversions
    - `FuzzValidate` in internal/config/validator/validator_test.go - end-to-end YAML parsing with malformed input
    - `FuzzFindUnknownKeys` in internal/config/validator/validator_test.go - recursive key traversal with special characters
    - New task commands: `task test:fuzz`, `task test:fuzz:config`, `task test:fuzz:validator`
    - Configurable duration: `task test:fuzz FUZZTIME=1h` (default: 10s per function)
    - Not included in `task check` (manual/exploratory testing only)
  - **Enhanced `task doctor` with Go version compatibility checking**:
    - Detects when dev tools (go-licenses, golangci-lint, gotestsum, govulncheck) were built with older Go version
    - Shows warning with specific tools and their build versions: `⚠️ built with go1.25.3 (current: go1.25.4)`
    - Suggests rebuild command: `task setup`
    - Prevents compatibility issues (e.g., go-licenses failing with "package does not have module info" errors)
    - Added documentation in CLAUDE.md about rebuilding tools after Go upgrades

- **Automated scaffold initialization** (`task init`):
  - Single command to customize module path and binary name: `task init name=myapp module=github.com/myuser/myapp`
  - Automatically updates 40+ files including all Go imports, configs, and templates
  - Cross-platform pure Go implementation (Windows/Linux/macOS)
  - Includes formatting and validation
  - Comprehensive integration test ensures reliability
  - Eliminates 15-20 minutes of manual find/replace work
  - Example: `task init name=mycompany-cli module=github.com/mycompany/mycompany-cli`
- **ADR-009: Layered Architecture Pattern**:
  - Documents 4-layer architecture (Entry → Command → Business Logic → Infrastructure)
  - Explains dependency rules and framework independence
  - Automated enforcement via go-arch-lint
  - New task: `task validate:layering` checks layer dependencies
  - Integrated into `task check` quality pipeline
  - Configuration: `.go-arch-lint.yml` defines components and allowed dependencies
  - Prevents architectural drift through CI validation
  - Note: Adding new business logic packages requires updating `.go-arch-lint.yml`
- **ADR-010: Package Organization Strategy**:
  - Documents CLI-first package organization (no `pkg/`, all implementation in `internal/`)
  - Explains why ckeletin-go is a CLI application, not a library
  - Automated enforcement via validation script
  - New task: `task validate:package-organization` checks directory structure
  - Integrated into `task check` quality pipeline
  - Validates: No Go code in `pkg/`, only `main.go` at root, all packages in expected locations
  - Prevents accidental public API surface expansion
  - Complements ADR-009 layering rules
- **ADR-001 & ADR-002 Extensions - Implementation Patterns**:
  - Extended ADR-001 with two implementation patterns:
    - **Command Metadata Pattern**: Declarative command definitions in `internal/config/commands/`, factory functions for construction
    - **Executor Pattern**: Business logic in `internal/*/executor.go` with `Execute()` method for framework independence
  - Extended ADR-002 with Type-Safe Config Consumption pattern:
    - Commands use `getConfigValueWithFlags[T]()` helper with generated constants
    - Config passed as typed structs to executors (e.g., `ping.Config`)
    - New task: `task validate:config-consumption` enforces pattern
    - Prevents direct `viper.Get*()` calls in command files (except whitelisted: helpers.go, root.go, flags.go)
  - Removed 3 TODO markers from ARCHITECTURE.md, replaced with ADR pattern references
  - Added validation to Pattern Enforcement table

### Changed

- **Test code improvements**:
  - Replaced `panic()` with proper error handling in `TestMain` (integration tests)
  - Removed commented-out test code in `internal/logger/logger_test.go`
  - Standardized platform-specific skip patterns across test files
  - Updated `internal/config/security_test.go` and `internal/config/validator/validator_test.go` to use `testutil` helpers
- Updated Go version from 1.24 to 1.25 in go.mod and CI workflow
- Updated CI test matrix to test against Go 1.24.x and 1.25.x
- **Task naming pattern refactoring** (ADR-000 compliance):
  - Refactored all task names to follow `action:target[:subvariant]` pattern
  - Updated all documentation (ADRs, README.md, CONTRIBUTING.md, cmd/README.md) to use new task names
  - Examples: `check-defaults` → `validate:defaults`, `deps:check` → `check:deps`, `release:test` → `test:release`
  - Improved discoverability with consistent action-based grouping (all `check:*`, `validate:*`, `generate:*`, etc.)
- **README.md refactoring** (SSOT/DRY compliance):
  - Documented new `task doctor` command for environment diagnostics
  - Documented `config validate` command with exit codes and security features
  - Updated Architecture section to emphasize project vision and principles
  - Simplified task lists to reference `task --list` and Taskfile.yml (avoiding duplication)
  - Simplified configuration section to reference ADR-002 and generated docs
  - Added references to ADR-000 for task-based workflow documentation
  - Updated module path customization to reflect auto-detection
  - Applied SSOT/DRY principles throughout - README now references canonical sources instead of duplicating content

### Security

- Added explicit permissions to lint-workflows.yml following principle of least privilege (CodeQL security recommendation)

### Fixed

- **ADR-000 compliance in CI**:
  - Updated test-matrix job in `.github/workflows/ci.yml` to use `task` commands instead of direct `go` commands
  - Changed `go build -v ./...` → `task build`
  - Changed `go test -v -race ./...` → `task test:race` (Unix/macOS)
  - Changed `go test -v ./...` → `task test` (Windows)
  - Added `task setup` step to install dev dependencies (gotestsum, etc.) before running tests
  - Ensures CI and local development use identical commands (Single Source of Truth)

- **ADR-006 logging compliance**:
  - Added missing `component` field to 5 log statements in `internal/ui/ui.go` (lines 51, 66, 79, 87, 103)
  - All logs in internal/ui package now consistently include component field for improved filtering and debugging

- Fixed CI build failure by updating Taskfile to install golangci-lint v2 (required for .golangci.yml v2 configuration)
- Fixed Go standard library vulnerabilities (GO-2025-4007, GO-2025-4009, GO-2025-4010, GO-2025-4011) by upgrading to Go 1.25
- **Configuration discovery improvements**:
  - Config search now includes current directory (`./.ckeletin-go.yaml`) with higher priority than home directory
  - Application no longer requires `$HOME` environment variable (gracefully falls back to current directory search only)
  - Updated configuration search documentation to match actual implementation
- **Runtime log-level adjustment now functional**:
  - `logger.SetConsoleLevel()` and `logger.SetFileLevel()` now rebuild the logger stack to apply level changes
  - Added comprehensive tests verifying runtime level changes affect actual log filtering
  - Logger now stores writer references for dynamic rebuilding
- **Configuration validation**:
  - Fixed incorrect config keys in example files (`docs/examples/advanced-config.yaml`, `docs/examples/production-config.yaml`)
  - Changed `app.docs.format` → `app.docs.output_format` and `app.docs.output` → `app.docs.output_file`
  - Added validation script (`scripts/validate-example-configs.sh`) to catch config key errors
- **Documentation path sanitization**:
  - Generated documentation now uses `~` notation instead of exposing user-specific paths like `/Users/username`
  - Added `sanitizeConfigPath()` helper to replace home directories with tilde notation
  - Prevents user-specific information leakage in version-controlled documentation
- **Exit code documentation**:
  - Updated `config validate` command documentation to accurately reflect exit codes (0 for valid, 1 for errors or warnings)

## [0.7.0] - 2025-10-29

### Added

- **GoReleaser for automated releases** (see [ADR-008](.ckeletin/docs/adr/008-release-automation-with-goreleaser.md)):
  - Multi-platform builds: Linux, macOS, Windows (amd64 and arm64)
  - Automated GitHub releases with changelog
  - Optional Homebrew tap support (configurable via HOMEBREW_TAP_OWNER env var)
  - Checksum generation (SHA256) for build verification
  - SBOM (Software Bill of Materials) in SPDX format for security compliance
  - New Taskfile tasks: `release:check`, `release:test`, `release:build`, `release:clean`
  - Snapshot builds for local testing without git tags
  - Professional release artifacts (tar.gz, zip archives)
  - Template variables for single source of truth (module path, binary name, repo URLs)
  - Zero hardcoded values - all customization via environment variables or auto-detection
- **Dual logging system** with console and file outputs:
  - Console: User-friendly, colored INFO+ messages for developers
  - File: Detailed JSON DEBUG+ logs for debugging and auditing
  - New configuration options: `--log-console-level`, `--log-file-enabled`, `--log-file-path`, `--log-file-level`, `--log-color`
  - FilteredWriter pattern for independent per-output level control
  - Secure file permissions (0600) and automatic directory creation
  - Cleanup function to ensure proper file closure
  - Only 12% performance overhead, zero allocations
- **Log rotation with lumberjack**:
  - Automatic rotation when file exceeds max size
  - Configurable backup retention (count and age)
  - Optional gzip compression of rotated logs
  - New flags: `--log-file-max-size`, `--log-file-max-backups`, `--log-file-max-age`, `--log-file-compress`
- **Log sampling for high-volume scenarios**:
  - Reduce log volume during traffic spikes
  - Configurable burst and sampling rates
  - New flags: `--log-sampling-enabled`, `--log-sampling-initial`, `--log-sampling-thereafter`
- **Runtime log level adjustment**:
  - Change console/file log levels without restarting
  - Functions: `logger.SetConsoleLevel()`, `logger.SetFileLevel()`, `logger.GetConsoleLevel()`, `logger.GetFileLevel()`
- Performance benchmarking infrastructure with `task bench` commands and baseline documentation
- Architecture Decision Records (ADRs) documenting 7 key architectural patterns
- 20+ integration tests for error scenarios and edge cases
- SessionStart hook for automatic development tool installation

### Fixed

- Type switch bug in `boolDefault()` where zero values of int64/int32/int16/int8 incorrectly evaluated to true
- Benchmark name conversion using `strconv.Itoa()` instead of `string(rune())` for readable output

### Changed

- Test coverage improved to 89.4% overall with 40+ integration tests
- **Logger initialization** now supports dual output (console + file)
- **Backward compatibility maintained**: `--log-level` flag still works as before
- Updated ADR-006 with dual logging implementation details

### Security

- Fixed vulnerability in mapstructure dependency:
  - Upgraded `github.com/go-viper/mapstructure/v2` from v2.2.1 to v2.3.0
  - Resolves GO-2025-3787: potential information leak in logs when processing malformed data
- **Log files created with secure 0600 permissions** (owner read/write only)

## [0.6.0] - 2025-05-18

### Added

- Added centralized configuration system:
  - Created `internal/config/registry.go` as single source of truth for all configuration
  - Implemented automatic documentation generation with `docs config` command
  - Added task commands for generating both Markdown and YAML documentation
  - Added check-defaults.sh script to detect direct viper.SetDefault() calls
- Improved environment variable handling:
  - Added EnvPrefix() function to generate consistent environment variable prefixes
  - Created ConfigPaths() helper to centralize all config file paths/names
  - Ensured binary name changes automatically update environment variable prefixes
- Enhanced YAML configuration handling:
  - Improved YAML generation with proper nested structure
  - Updated documentation to use consistent YAML format
  - Added comprehensive tests to verify YAML structure
- Enhanced developer guidance:
  - Updated testing rules with clear table-driven test examples
  - Added explicit test phase separation guidelines (setup, execution, assertion)
  - Improved workflow rules for quality checks
- Implemented Options Pattern for command configuration:
  - Added `DocsConfig` with functional options in the docs command
  - Created `WithOutputFormat` and `WithOutputFile` configuration options
  - Updated tests to use the new pattern and improve coverage
- Enhanced UI testing capabilities:
  - Added program factory pattern to `DefaultUIRunner` for better testability
  - Created `NewDefaultUIRunner` and `NewTestUIRunner` factory functions
  - Added special test mode to `RunUI` to simulate successful execution
  - Improved UI test coverage with comprehensive test cases
- Added ckeletin-go specific conventions to CONVENTIONS.md:
  - Documented separation of concerns between commands and business logic
  - Clarified centralized configuration patterns
  - Added guidelines for Options Pattern and Interface Abstractions
  - Provided error handling best practices

### Changed

- Improved test coverage:
  - Added tests for config file path handling in root.go
  - Enhanced command testing for edge cases
  - Achieved higher coverage across core components
  - Converted tests to table-driven format with phase separation
  - Added clear setup, execution, and assertion phases for all tests
  - Increased UI package coverage from 73.2% to 76.6%
  - Improved RunUI coverage from 33.3% to 53.3%
- Migrated Cursor rules architecture:
  - Transitioned from monolithic `dot.cursorrules` file to modular `.cursor/rules/` directory
  - Created separate `.mdc` files for each rule category
  - Improved organization with targeted rule files by domain
  - Made rules more discoverable with specific file names
- Refactored Viper initialization to use a centralized, idiomatic Cobra/Viper pattern with `PersistentPreRunE` and command inheritance.
- Introduced `setupCommandConfig` helper for consistent command configuration across all commands.
- Added `getConfigValueWithFlags[T]` generic helper for type-safe and simplified configuration retrieval.
  - Enhanced to support string, bool, int, float64, and string slice types
  - Added comprehensive tests for all type handling scenarios
  - Improved flag overriding behavior with proper type conversions
- Removed redundant per-command Viper initialization logic.
- Updated the `ping` command and template to follow the new pattern.
- Improved documentation and code comments to reinforce centralized configuration management.
- Enhanced test coverage for the new configuration pattern and helpers.

### Security

- Added explicit permissions to GitHub Actions workflows:
  - Limited permissions to minimum required for each job
  - Added separate permission blocks for build and release jobs
  - Fixed CodeQL security warning about missing permissions
- Fixed environment variable injection vulnerability in GitHub Actions:
  - Added proper environment variable sanitization and quoting
  - Used GitHub Environment File syntax instead of direct variable setting
  - Improved handling of user-controlled input in workflow files
  - Fixed CodeQL security warning about environment injection

## [0.5.0] - 2025-04-22

### Added

- Added this CHANGELOG.md file to track changes between releases
- Added comprehensive dependency management system:
  - New Taskfile tasks: `deps:verify`, `deps:outdated`, and `deps:check`
  - Integrated dependency verification in pre-commit hooks
  - Dependency checks included in the CI pipeline
  - New section in README about dependency management
- Added project specification as `.cursorrules`:
  - Comprehensive project guidelines in LLM-friendly format
  - Documentation of commit conventions and changelog requirements
  - Explicit coding standards and implementation patterns
  - Clear collaboration and quality requirements
- Renamed `.cursorrules` to `dot.cursorrules` for better usability:
  - Added documentation in README about Cursor AI integration
  - Added `.cursorrules` to `.gitignore` for customization flexibility
  - Users can now copy the template and adapt it to their needs
- Enhanced git commit convention documentation in `dot.cursorrules`:
  - Added specific instructions for AI assistants on how to present commit messages
- Improved binary name handling:
  - Updated completion command to use binaryName variable
  - Added clear documentation about BINARY_NAME in Taskfile.yml
  - Added explanatory comments in .gitignore
  - Enhanced README with "Single Source of Truth" section

### Changed

- Updated Go version from 1.23.3 to 1.24.0
- Updated CI workflow to use Go 1.24.x
- Enhanced `task check` to include dependency verification
- Updated all outdated dependencies to their latest versions:
  - bubbletea: v1.2.4 → v1.3.4
  - lipgloss: v1.0.0 → v1.1.0
  - zerolog: v1.33.0 → v1.34.0
  - cobra: v1.8.1 → v1.9.1
  - viper: v1.19.0 → v1.20.1

## [0.4.0] - 2025-01-05

### Added

- Added conventions documentation (CONVENTIONS.md)
- Enhanced test coverage for ping command

### Changed

- Extracted and enhanced Ping Command logic for better maintainability
- Updated README to include instructions for changing module name

### Fixed

- Fixed CI workflow to require version prefix 'v' for proper Go modules versioning

## [0.3.0] - 2024-12-09

### Added

- Support for dynamic binary name via ldflags
- Shell completion generation command
- Enhanced 'ping' command with better UI and configuration management

### Changed

- Refactored internal structure for better testability and reliability
- Updated CI and release workflows
- Improved README with detailed project introduction, features, and usage instructions

### Fixed

- Added missing comments in main.go

## [0.2.0] - 2024-11-29

### Added

- Release workflow for automated builds
- Improved test coverage

### Changed

- Renamed taskfile.yml to Taskfile.yml (standard naming convention)
- Refactored CI configuration
- Enhanced logging system
- Modularized ping command structure

### Fixed

- Fixed multiple CI release workflow issues
- Fixed CI app name variable handling
- Fixed version tag interpretation in CI

## [0.1.0] - 2024-11-27

### Added

- Initial project structure with Go modules
- Command-line interface using Cobra and Viper
- Basic ping command implementation
- Configuration management
- Structured logging with Zerolog
- Basic test framework
- CI/CD setup with GitHub Actions
- Documentation in README.md

### Fixed

- ESC and CTRL-C key handling for properly exiting the program

## [0.0.1] - 2024-07-30

### Added

- Initial commit with basic project setup
- Configuration handling
- Test coverage setup
- Error logging improvements

[Unreleased]: https://github.com/peiman/ckeletin-go/compare/v0.14.2...HEAD
[0.14.2]: https://github.com/peiman/ckeletin-go/compare/v0.14.1...v0.14.2
[0.14.1]: https://github.com/peiman/ckeletin-go/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/peiman/ckeletin-go/compare/v0.13.5...v0.14.0
[0.13.5]: https://github.com/peiman/ckeletin-go/compare/v0.13.4...v0.13.5
[0.13.4]: https://github.com/peiman/ckeletin-go/compare/v0.13.3...v0.13.4
[0.13.3]: https://github.com/peiman/ckeletin-go/compare/v0.13.2...v0.13.3
[0.13.2]: https://github.com/peiman/ckeletin-go/compare/v0.13.1...v0.13.2
[0.13.1]: https://github.com/peiman/ckeletin-go/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/peiman/ckeletin-go/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/peiman/ckeletin-go/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/peiman/ckeletin-go/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/peiman/ckeletin-go/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/peiman/ckeletin-go/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/peiman/ckeletin-go/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/peiman/ckeletin-go/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/peiman/ckeletin-go/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/peiman/ckeletin-go/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/peiman/ckeletin-go/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/peiman/ckeletin-go/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/peiman/ckeletin-go/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/peiman/ckeletin-go/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/peiman/ckeletin-go/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/peiman/ckeletin-go/releases/tag/v0.0.1
