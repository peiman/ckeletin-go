# Framework Changelog

All notable changes to the ckeletin framework layer (`.ckeletin/`) are documented here.

This changelog follows [Keep a Changelog](https://keepachangelog.com/) format.
Only framework changes are tracked here — project-level changes belong in the root `CHANGELOG.md`.

## [Unreleased]

### Added

- `task validate:constants` now flags literal configuration keys passed directly to `getConfigValueWithFlags` in command files. Replace the third argument with the generated constant. The check travels with framework updates. New tests check that it leaves command source unchanged and reports a missing command directory when invoked directly.

- Framework updates now carry the tests for project vetoes and optional configuration. Run `task ckeletin:test:upgrade` to check both. Existing applications keep their own integration tests and can migrate their setup to `upgradecheck.Setup`.

- Catalog commands can carry ordered positional arguments with names, requiredness and optional choices. The field is omitted for commands without structured metadata.

- Regression tests cover generated project documentation, upstream links and the callable release gate.

- Version comparisons identify the upstream revision. Update results identify the selected commit even when the framework version stays the same. Equal versions no longer imply that the framework files match.

- Set `PREVIEW_TASK` in the project Taskfile to run a consumer check against the candidate during compatibility checks and before replacement. A rejection leaves the current framework in place.

### Fixed

- `task test:coverage` now runs the main test suite once for both coverage checks. A package still needs its own tests for project coverage. The patch check also counts hits from other packages. The updater can still test the installed framework without the development tools `gotestsum` and `gocovmerge`.

- Patch coverage uses the locally fetched `origin/main` before local `main`. Set `BASE_BRANCH` for another target. A missing base or failed comparison now stops the check instead of passing an empty patch.

- `task validate:commands` accepts non-English exemption reasons on or next to the marker. It ignores markers in Go strings and block comments. If a file relied on a header such as a copyright notice, add a reason explaining the exception.

- The command generator now uses `logger.Component` in business logic. Existing commands are unchanged.

- Framework updates accept configuration constants regenerated from committed application options. Manual changes still stop the update. Register application keys in `internal/config/commands/`.

- Update previews exclude routine project renames. The dry run compares upstream revisions. The compatibility check shows prepared changes, including migrated support files, and skips the update recommendation when nothing would change. The regression test distinguishes Git line-ending warnings from reported changes.

- Scaffold Markdown and YAML examples use the application's environment prefix. Initialization and updates now match the CLI for names starting with a digit. Updates leave application-owned guides and examples untouched.

- The SBOM check distinguishes findings at the configured severity threshold from Grype errors. Both still fail the check. An empty report directory now triggers generation. Run `task check:sbom:vulns` for the full details.

- Default audit logs now use per-user application state, so commands work in read-only directories. Explicit destinations still take precedence. Existing logs stay where they are. Projects with audit tests that expect `./logs` should set `XDG_STATE_HOME` and `LOCALAPPDATA` to a test directory and check `<app>/logs/app.log` there. Pass the output mode explicitly in audit failure tests.

- Projects without `internal/config/commands` can regenerate framework keys and schemas. If the package exists, a broken import still stops generation and the update preview.

- A compatibility check could pass even when configuration generation or framework tests would fail during installation. Preview and direct updates now run these steps in a copy before replacement. The installed updater provides this protection after upgrading.

- The shell lock check now skips lines without `mkdir` before starting Bash subprocesses. This reduces the time spent scanning scripts on Windows.

- The development installer reads actual version defaults from the Taskfile and installs both tools needed by `task test`, including `gocovmerge`. It respects Go's configured binary directory.

- Framework updates preserve the upstream repository and badge in the scaffold writer when applying a consumer name.

- In the reference project, `task check` also enforces 85% statement coverage on the upload profile including scripts. Codecov reports line coverage separately. Generated projects keep their existing coverage gate.

- The conformance report generator now resolves the project directory and evidence files consistently when Windows uses a short directory name.

- Package validation now reports indirect imports from public packages into private code in the same module. It checks the default and `dev` builds separately.

- Removed a duplicate pattern for negated grep commands in the conformance script. ShellCheck now accepts the command list. The accepted prefixes are unchanged.

- The conformance gate compares requirement IDs in one pass. It reports missing and unknown IDs separately and stops if it cannot read the mapping.

- Update comparisons and previews consume the entire archive, including trailing padding. Failures report both exit codes. A failed comparison stops the update with `archive_failed` before replacement.

- A stopped update prints its JSON result on a fresh line even when a nested task ends with a terminal color reset.

- Report generation now rejects missing violation proof before replacing the current report. References to missing violation tests also stop generation.

- Report generation checks the target spec before emitting JSON. Missing or unknown requirement IDs stop generation and leave the previous report intact. New applications omit the reference manifest.

- Conformance prints failed checks after review suggestions so the failing command stays visible when CI shows only the end of the log.

- A reference release cannot accept a derived project's no-op or a cached spec when the live manifest is unavailable.

- Conformance reports flag missing checks and missing violation tests for enforcement claims. They prompt review of whether stronger enforcement is feasible and treat structural and compile-time enforcement as equally strong.

- New applications start with their own README and agent guide. Framework release tasks, upstream benchmarks, the plugin proposal and reference-only CI setup stay out of the generated project.

- Leave nested repositories, linked worktrees, modules and vendor trees out of formatting, command validation and package checks.

- Update checks follow the upstream default branch. The JSON update result distinguishes keeping a replacement from committing it and reports the installed version on a stop.

- Updates, dry runs and compatibility checks now follow the upstream default branch even when an older `main` branch still exists.

- Count all statements in the Go project coverage profile, including demo packages and terminal display code. `MIN_COVERAGE` can raise the 85% floor. Lower or invalid values now stop the check.

- Check exact Go directory names and parse public imports. The package check catches raw-string imports and ignores comments.

- Record the delivered error message when a command returns `ErrRendered`. Presentation renderers can use `output.EnvelopeWriter` to audit JSON writes and attach command-specific details to a structured error.

- The audit log records failures after delivery, includes JSON results from the command adapter and preserves long output in ordered chunks. Suppressed text in JSON mode no longer appears as delivered.

- Task builds report an unknown version when Git metadata is unavailable. The build timestamp remains available.

### Changed

- Use `config.Current()` to read command settings through a read-only interface. ADR-009 describes how to register a business package and keep its external dependencies in shared services.

- `pkg/render` now owns JSON envelopes and completed writes. `pkg/output` keeps its existing API and handles Cobra integration. Updating a recognized lint configuration adds the renderer without rewriting application imports.
- The upstream conformance command checks the spec digest and reports mapping checks separately from verified behavior. Derived projects still skip upstream declarations.

## [0.2.24] - 2026-12-13

### Fixed

- When a newer version is available, compare the installed framework with the mainline commit that introduced its version. Later development commits with the same version could falsely flag a clean installation or hide a real edit.
- Resolve the upstream commit before reading its version on Windows. An unreadable or empty upstream version stops the update.
- Keep the permissions of `.go-arch-lint.yml` through migration. A dependency path ending in `pkg/**` no longer triggers removal of the local package component.

## [0.2.23] - 2026-12-13

### Fixed

- Framework preview and update now create native temporary paths on Windows. Preview uses the system tar, and update reports emit valid JSON with CRLF version files.

- `task init` removes the upstream consumer acceptance workflow before rewriting repository names. Application CI remains in place.

- `task ckeletin:update` reports `prepare_failed` and `committed: false` when checkout, rewriting, dependency resolution, generation, migration or staging fails.

- Compatibility checks build a temporary copy. Updates preserve application JSON files and unrelated staged work, and validate before committing. Conformance rejects unmet requirements and spec version drift.

### Added

- **A "built with ckeletin-go" credit.** The image is `logo/built-with-ckeletin-go.svg`. New projects keep that credit. `task init` does not rename the link. The project list is `SHOWCASE.md`, and init removes it.

## [0.2.22] - 2026-11-27

### Fixed

- **Tests cover the reporter, the startup check, and a failed log write.** `output.NewReporter` writes each kind of line. `SetStartupCheck` is exercised. A log writer that fails is returned to the caller.
- **The output check runs on macOS `/bin/bash`.** The scanner no longer puts a backtick inside a command substitution. The framework release writes the changelog with LF, so Windows does not glue the new heading to the previous one.

## [0.2.21] - 2026-11-27

### Fixed

- **`output.Ask` refuses in JSON mode even when the streams are a terminal.** The test uses a fake terminal, so removing the JSON-mode check lets the prompt run.
- **`output.Ask` accepts only a line that ends.** End of input without a newline returns `no answer`.
- **JSON mode records status and result lines.** They are not written to the streams. The log file keeps them.
- **A log-file line has each key once.** A later `component` replaces the default.
- **An empty `app.log.file_level` is valid.** It means debug, as ADR-006 says.
- **Two processes can share one log file.** It is opened for append, including when the file is created or rotated. A rotated file is compressed from a read-only handle. A path whose parent is a file is an error.
- **A panic keeps its stack in the log file.** The process exits 1.
- **The console time format uses the product prefix only.**
- **An interactive display can hold the console.** `logger.HoldConsole` keeps console lines off stderr until `logger.ReleaseConsole`. The log file still receives each line. JSON mode stays silent.
- **The reference root can be adopted without editing it.** `SetEnvPrefix`, `SetStartupCheck`, `SetConfigStatusLevel`, and `SetExtendedRootFlags` are the extension points. `help` and `completion` still run when the config file cannot be read, and the logger opens no file.

## [0.2.20] - 2026-11-25

### Fixed

- **The output allowlist checks every line.** A second line for the same path is malformed. `count=0` is malformed. A match inside a comment is not a write. A write to `os.Stderr` is. The check always reads `.ckeletin-output-allowlist`. An environment variable does not swap the file.
- **A long result or status write does not fill the audit log.** The record keeps the first 4096 bytes, `truncated`, and the real size. The user's stream still receives the whole write.
- **`output.Ask` asks on a terminal.** It writes the question on the status stream and reads one line. JSON mode, or a stream that is not a terminal, returns an error that names what to pass instead. The answer is not recorded.

## [0.2.19] - 2026-11-25

### Added

- **`release` is a task action.** `task release:framework` is the framework release. It is allowed by the task-naming check.

### Fixed

- **A rendered error that returns nil is audited.** The process still exits 1. The audit event carries the rendered message and that exit code. `Rendered(code)` is audited too.
- **An allowlist entry without `count=` or `lines=` fails.** The rejection names the line, whether or not the file prints. A directory entry says to pin each file.
- **`task ckeletin:update commit=false` still builds and tests.** It no longer prints "Committing" before saying the update was left staged.

## [0.2.18] - 2026-11-23

### Fixed

- **An alias below the root does not replace the real usage error.** The unresolved `--output` probe defines only that flag and the alias. `--format` on a subcommand no longer becomes `unknown flag: --format`.
- **Environment JSON mode covers parse errors.** With no flag, a pre-resolution failure still reads the output env var and can print one envelope.
- **A success envelope does not hide a later error.** The error is audited. A command-rendered error is audited too, and it is not printed a second time.
- **A panic keeps the command that had resolved.** The previous run's command is cleared at the start of `Execute`.
- **The output allowlist rejects a stale or unpinned entry.** A missing file, a count that no longer matches, and a line without `count=` or `lines=` fail the check.
- **`task ckeletin:update` does not pass `--no-verify`.** `commit=false` leaves the update staged.

### Changed

- **The Windows test job waits 40 minutes.** The tests were finishing and the job was then cancelled at 20 minutes, which skipped the release.

## [0.2.17] - 2026-11-23

### Changed

- **One output setup for a derived root.** `output.Setup` registers `--output`, binds it to `app.output_format`, resolves the mode, starts the logger, records failures on the audit log, and closes that log when `Execute` returns. The reference root uses it. `UseOutputMode` writes the resolved mode into `app.output_format`, so an alias flag drives console silence the same way config json does.
- **Envelope status and the exit code agree** when the command rendered the document itself. A rendered error exits non-zero. A rendered success exits 0.
- **A parse error sees `--output json`.** The envelope has `command` null when no command resolved. A usage error does not print a raw log line when no logger is installed.
- **`Execute` recovers a panic** into one error envelope, or `Error: panic: …` in text mode, and a non-zero exit.
- **Shadow lines stay in the audit file.** `--log-level debug` does not print them again on stderr. `logger.Component` before `Init` uses the sinks `Init` installs. An empty `APP_LOG_CONSOLE_TIME_FORMAT` clears the console timestamp. `output.Coded` sets `error.code`.
- **Output-pattern exclusions are exact paths.** A directory named `ui` is scanned. An allowlist line may pin `count=` or `lines=`, and a new print in that file fails.

## [0.2.16] - 2026-11-23

### Fixed

- **The audit-file test closes the log before deleting its directory.** `TestInitClosesPreviousAuditFile` registered the directory cleanup before the close, so Windows could not remove `app.log`.

## [0.2.15] - 2026-11-23

### Fixed

- **A second logger init closes the previous audit file.** `Init` used to replace the handle and leave the old one open. Windows then could not delete `./logs/<app>.log` when a test called `Init` more than once.
- **The post-update migration writes LF.** On Windows, `Path.write_text` was turning the architecture file into CRLF.

## [0.2.14] - 2026-11-23

### Fixed

- **Windows can remove a test directory after the logger ran.** `RestoreLoggerState` closes the audit file. With the audit log on by default, lumberjack kept `./logs/<app>.log` open and Windows refused to delete it.
- **The changelog check does not print Git's CRLF warning.** `git diff` on Windows warned that `.ckeletin/cache/.last-update-check` would be converted, so the exempt path showed up in the output.
- **The post-update migration prints on Windows.** Python was using cp1252 and could not encode the check mark in the status line.

## [0.2.13] - 2026-11-23

### Changed

- **The audit log is on by default.** `app.log.file_enabled` was false. A fresh command creates `./logs/<app>.log` (directory 0700, file 0600). Set the key, or pass `--log-file-enabled=false`, to turn it off. An unwritable log directory fails the command: JSON mode writes one error envelope, the exit code is non-zero, and the process does not panic.
- **The console log level defaults to warn.** `app.log_level` was `info`. ADR-006 already said warn, and the registry now agrees. `app.log.console_level` wins when it is set. When both keys are empty the console level is warn. `app.log.file_level` does not follow `app.log_level`. An empty or invalid file level stays debug. This changes what a fresh command prints on stderr.

### Fixed

- **"File logging enabled" is a debug line.** With the file on, Init no longer prints that status at info. It is on stderr only at debug, and it is still in the audit file when the file level is debug.

### Added

- **`task check:fast` runs the binary license scan.** The source scan can miss a disallowed license. A pull request that only runs the fast check can no longer merge one.
- **Output-pattern check is part of `task check`.** `validate-output-patterns.sh` runs in the framework check a derived app executes, not only in the reference check binary. `.ckeletin-output-allowlist` lists extra paths that write directly, each with a reason. A missing or malformed file fails on its own. A new `fmt.Println` under `internal/` that is not listed fails.
- **JSON mode fills in an empty success.** A command that succeeds and writes no envelope gets one success envelope with `data` null. A command annotated `ckeletin:out-002-exempt` prints its native output instead. `EnvelopeExemptions` lists those commands and the reason. Shell completion is exempt.
- **Standard log-level flags.** `output.RegisterLogLevelFlags` registers persistent `--log-level`, `--log-level-console`, and `--log-level-file`, bound to `app.log_level`, `app.log.console_level`, and `app.log.file_level`. A changed flag wins over `<PREFIX>_APP_LOG_LEVEL`, `<PREFIX>_APP_LOG_CONSOLE_LEVEL`, and `<PREFIX>_APP_LOG_FILE_LEVEL`, which win over the config file, which wins over the default. The reference prefix is `CKELETIN_GO`. The bind runs before `logger.Init`.
- **Component loggers share the console and the audit file.** `logger.Component(name)` writes `component` set to that name. It does not open a second file. `SetConsoleLevel` and `SetFileLevel` apply to a component logger created before or after the change. `logger.SetDefaultFields` copies fields onto later lines. A field on the event with the same key wins. There is no per-component level key.

## [0.2.12] - 2026-11-22

### Added

- **Console timestamps can be turned off.** `app.log.console_time_format` (`config.KeyAppLogConsoleTimeFormat`) is a Go time layout. The default is RFC3339, so an application that does not set it keeps the same console line. An empty value, including an empty project default, omits the console timestamp. The level token is then the first field. The audit file still has a timestamp. `SetConsoleLevel` keeps the layout captured at `Init`. Colour is unchanged. There is no flag. Set it from the config file, the environment, or `config.ApplyProjectDefaultsTOML`.
- **The global output switch lives in the framework.** `output.RegisterOutputFlag` registers persistent `--output text|json` and resolves the mode once, flag then alias flag then environment then config file then default, before `logger.Init`. `WithAliasFlag` treats a command's existing flag as the same switch. An invalid value is one error and exit code 2 (`output.ExitInvalidOutput`) for every command. `.ckeletin/pkg/output` imports Cobra for this. That package is the `output` component in `.go-arch-lint.yml`, and only that component, besides `commands`, may import Cobra. Business packages and infrastructure still cannot.
- **One entry point for the process exit.** `output.Execute` runs the command. JSON mode writes one error envelope when the command did not already render one. Text mode writes `Error: …` on stderr. `SetAfterRun(logger.Cleanup)` keeps the audit file open until that write finishes. `output.Rendered(code)` wraps `ErrRendered` with an exit code. `ExitCoder` is honoured. The default remains 1. Exit 0 is not paired with `status: "error"`.
- **Business logic reports through `progress.Reporter`.** `Step`, `Status`, `Warn`, and `Done` carry no stream or format. `output.NewReporter` implements them on the status and result writers. `progress.Recorder` is the test double. The `output` component is not common, so business logic cannot import `pkg/output`. `commands` and `presentation` can. `task ckeletin:update` moves an old `.go-arch-lint.yml` onto that split. `internal/ui`, `internal/check`, and `internal/docs` move to `presentation`. Any other file that still imports the writers is reported and left in place. Generated commands follow the same split: the executor takes a `progress.Reporter` and returns the result, and the command renders it.
- **Text writers.** `output.Result`, `output.Status`, `Resultf`, `Statusf`, `Success`, and `Progressf`. Result text goes to stdout, status text to stderr, and both follow `SetOut` and `SetErr`. A successful write is shadow-logged afterwards with `command` and `stream`. A failed write is not. JSON mode drops result and status text so stdout stays the envelope. `Progressf` strips ANSI control codes when stderr is not a terminal.

### Changed

- **A nested command's JSON envelope names the whole path.** `command` is the path without the program name (`docs config`, `config validate`), not the leaf (`config`, `validate`). A top-level command stays its own name. `--version` reports `"command": "version"`. A failure before a command resolves uses JSON null. A failure after a parent resolved uses that parent's path. This changes machine-readable output for nested commands.

### Fixed

- **A derived presentation layer can import the upstream `pkg` module.** `task init` deletes the local `pkg/` tree and allows `business` and `infrastructure` to import it as `ckeletin-pkg`. `presentation` needs the same allow: `internal/ui` and `internal/check` import `pkg/checkmate`.

## [0.2.11] - 2026-11-06

### Fixed

- **`task check` no longer says every check passed and then fails the changelog gate.** The binary prints `All N Checks Passed` and exits. The framework changelog gate now runs before that binary, so a missing `.ckeletin/CHANGELOG.md` entry fails the command without a green summary. The bash and fast paths already ran the gate before their summary.

## [0.2.10] - 2026-11-06

### Fixed

- **`mkdir -p` followed by `|| return` or `|| exit` is not a lock.** `mkdir -p` succeeds when the directory already exists, so that failure is not another holder. `--parents` and a short cluster such as `-pm` are the same, including inside `if` or `until`. `mkdir "$LOCK" || exit` and `if mkdir "$LOCK"` are still locks. `mkdir -p` of a path named like a lock is still flagged.

## [0.2.9] - 2026-11-04

### Fixed

- **The license check uses this module's Go toolchain.** `go-licenses` classifies the standard library by the `GOROOT` of the Go that built the tool. When `go.mod` selects a newer toolchain, every standard-library package was reported as having no module info. The source check and the license report now export `GOROOT` from `go env GOROOT` before they run the tool.
- **A deprecated GoReleaser config is not called invalid.** GoReleaser v2.15 exits 1 when the config is valid and uses deprecated properties. The drift check reports that as deprecated. A real validation failure is still invalid.
- **The update-check stamp is not a framework change.** `.ckeletin/cache/` is gitignored. The changelog gate ignores it too, so a tracked `.ckeletin/cache/.last-update-check` rewritten by `task check` does not demand a changelog edit. Any other change under `.ckeletin/` still does.

## [0.2.8] - 2026-10-28

### Added

- **A check for mkdir used as a lock.** `task check` fails when a tracked shell script, Taskfile, or GitHub workflow takes a lock with `mkdir`. On ubuntu-26.04 two of those calls can both succeed. The exclusive form is noclobber: `( set -C; printf '%s\n' "$$" > "$LOCK" ) 2>/dev/null`. `mkdir -p` of a directory still passes.
- **`task test:scaffold` allows 40 minutes.** Those tests run two nested `task check`s. Go's 10 minute default stops the package while the second check is still running. The task still exits when the tests finish.

## [0.2.7] - 2026-10-25

### Fixed

- **The update notice can read the upstream version on Windows.** Git Bash rewrites a `git show` argument shaped like `remote/branch:path`, so the notice never saw `.ckeletin/VERSION` and stayed silent. The check resolves the commit, then reads the version from that commit id.

## [0.2.6] - 2026-10-24

### Fixed

- **A CRLF checkout is not a local framework edit.** The update guard compares text after stripping carriage returns. A Windows checkout that only differs by line endings no longer stops `task ckeletin:update`. A real content change still stops it.
- **The update notice fetches on Windows.** `timeout.exe` is not GNU `timeout`. Wrapping `git fetch` in it skipped the fetch, so the notice stayed silent and the JSON check reported no latest version. The fetch uses GNU `timeout` or `gtimeout` only.

## [0.2.5] - 2026-10-23

### Fixed

- **A derived project can add a config key without a framework changelog edit.** `.ckeletin/pkg/config/keys_generated.go` is regenerated from that project's registry. The changelog gate ignores that file. Any other change under `.ckeletin/` still needs a changelog edit. Docs under `.ckeletin/docs/` stay exempt.
- **Conformance evidence cannot hardcode the requirement count.** `task conform` rejects `all <digits> requirement` in mapping evidence even when the number matches the mapped total. The completeness line is the count. A matching sentence is what went stale when the spec gained a requirement.

## [0.2.4] - 2026-10-17

### Fixed

- **A normal config file no longer logs at Info.** Mode 0644 matches the permissive-permission check, and that note is now Debug. Group-writable still warns. World-writable is still an error.
- **golangci-lint is pinned to v2.15.0.** v2.12.2 cannot read Go 1.27 export data. A project overrides any tool pin with `CKELETIN_TOOL_<NAME>` in its own Taskfile, or on the task command line. Unset, the framework default is used. An update still replaces `.ckeletin/Taskfile.yml`, so the override has to live outside it.
- **A framework update no longer rewrites the rename tools' fixtures.** A Go file marked `ckeletin:keep-upstream-names` keeps the upstream module path. The ordinary test tasks list `.ckeletin/scripts` explicitly, because `./...` skips a directory whose name starts with `.`.
- **Generated config docs use the project default.** `config.EffectiveRegistry` applies `internal/projectdefaults` to a copy of the registry. `docs config` and the config schema publish that value. The registry itself keeps the framework default. The generated precedence is flag, environment, config file, project default, then framework default.
- **An option can omit its command-line flag.** `ConfigOption.NoFlag` keeps the option in the registry, the config file, the environment, and the generated docs. Flag registration skips it. Generated docs say it is config file or environment only. Flags written out by hand, including the reference root flags, are separate from this loop. An update brings the field. A project that already registers flags has to honor `NoFlag` in its own `cmd/flags.go`, because an update does not replace that file.

## [0.2.3] - 2026-10-17

### Added

- **`task ckeletin:update` stops before it replaces a local framework edit.** Uncommitted changes under `.ckeletin/` always stop the command, including when `discard_local=1` is set. A committed difference from the upstream tree at the project's current `.ckeletin/VERSION` stops the command unless `discard_local=1`. Names the update itself rewrites are not a local difference. The dry run shows the difference and changes nothing. The compatibility check refuses to apply a candidate when a local difference exists, and still restores `.ckeletin/` when the tree is clean. A stop prints `CKELETIN_UPDATE_RESULT` with `status` `stopped`, `reason` (`uncommitted`, `local_difference`, or `unknown_version`), `to` null, and `discarded` false.
- **Project defaults live outside the framework tree.** `config.ApplyProjectDefaultsTOML` replaces the framework default for a registry key. An unknown key fails when configuration is loaded. A config file, environment variable, or flag still wins.

### Changed

- **`CKELETIN_UPDATE_RESULT` includes `discarded`.** It is true only when the command discarded a committed local difference. `up_to_date`, `build_failed`, and `updated` keep their existing fields.

## [0.2.2] - 2026-10-16

### Added

- **An adoption ratchet for the 35-line `run*` limit.** A project that updates from 0.1.0 with long commands already in place runs `task validate:commands:baseline` once. It writes `.ckeletin-command-baseline` in the project root, outside `.ckeletin/`, one `<command> <run func> <lines>` per line. A recorded function at its recorded length is a warning, and the line is shown even on a pass. Growing past the record fails. An entry above the current length fails until it is lowered. An entry for a function back within the limit, or gone, fails until it is removed. So the list only shrinks. Unrecorded long functions fail as before.

## [0.2.1] - 2026-10-16

### Added

- **`task check` notices a newer framework version.** The notice compares `.ckeletin/VERSION` with upstream and prints when upstream is a newer semver. It names `task ckeletin:update`. It does not fail the build, does not run in CI, can be turned off with `CKELETIN_SKIP_UPDATE_CHECK=1`, and stays quiet offline or without the `ckeletin-upstream` remote. A commit that does not change the version is not an update. A local version ahead of upstream is not one either. `task ckeletin:check-update` prints the same comparison on demand. `format=json` prints `current`, `latest`, and `update_available`. `task ckeletin:update` prints `CKELETIN_UPDATE_RESULT` with the version before and after.

### Fixed

- **Layering check installs go-arch-lint v1.18.0** instead of `@latest`. That pin does not fix Windows: through v1.19.0 the linter reports false violations there, so the worktree layering fixture skips on Windows. The unwritable-directory audit-log fixture also skips on Windows, where mode `0500` does not remove the owner's write access. The fail-closed case where a path component is a file still runs there.
- **`task ckeletin:update` re-applies the derived project's names.** After checkout it rewrites the module path and binary name in framework markdown and YAML, and the binary name plus env-var prefix in Go files including tests, the same way `task init` did. A same-version update no longer leaves a `.ckeletin/` diff that fails the changelog gate. Shell scripts are unchanged.

## [0.2.0] - 2026-10-14

This version rolls up every framework change since 0.1.0. `task ckeletin:update` checks out `.ckeletin/` only, so this file is the record a derived CLI receives. The root `CHANGELOG.md` stays in the reference repository.

### Added

- **`task generate:command` writes a working command and lives in this Taskfile.** The generated command maps one string option through a `config.Key*` constant, refuses an empty value, prints it with `ui.RenderSuccess` (so `--output json` carries the message), and registers `internal/<name>` in `.go-arch-lint.yml`. The project Taskfile forwards `ckeletin:generate:command` and passes `name` and `CLI_ARGS`. A project task that still runs the generator itself is warned at update time, with the forwarding to paste in. `name=<name>` is the documented form. `ping` stays the color and UI demo in the reference CLI.
- **Source license check reads `.license-ignore`.** One module path per line, each passed to go-licenses as `--ignore`. A module that is not listed still fails. The reference repository does not ship that file.
- **`task generate:config:schema`** writes a JSON Schema from the config registry.
- **Conformance tooling subject-gates a derived project.** `task conform` in a project whose module is not the reference implementation announces that and exits 0, so an inherited conformance job does not block that project's release. Met claims must resolve to a real check or test. The published report is deterministic.
- **One test-environment file for every `test:*` task.** When `.ckeletin.test-env.sh` exists (or `CKELETIN_TEST_ENV_SETUP` points elsewhere), each test task sources it in the same shell as `go test`.
- **`task check` reports two kinds of drift.** A non-fatal nudge when `.ckeletin/` is behind upstream, and release-infrastructure drift (GoReleaser deprecations, stale pins) for files the update does not replace.
- **Framework changelog gate.** `task check` fails when a change under `.ckeletin/` since the current version is not accompanied by an edit to this file. Edits under `.ckeletin/docs/` are exempt.

### Changed

- **Command `run*` functions over 35 lines fail `task check`.** 30 lines or fewer passes, 31–35 warns. A `ckeletin:allow-custom-command` marker without a justification fails.
- **`.go-version` is the minimum Go toolchain.** A newer local Go passes. An older Go fails. CI installs the pin.
- **govulncheck exit 3 is always a finding.** A network failure is a different exit status whose text names the connectivity problem. The pre-commit scan no longer treats the word `timeout` inside a findings trace as a network skip.
- **The SBOM scan rebuilds a stale CycloneDX file**, and rebuilds the binary first when that is older than `go.mod`, `go.sum`, or `.go-version`.
- **`task setup` installs pinned tools.** `task setup:all` installs the security and audit tools as well.
- **JSON output types live in `.ckeletin/pkg/output`.** The post-update migration removes a stale `internal/ui/json.go` and tells you which imports to change.
- **Tree-walking checks skip nested checkouts** (`.claude/worktrees/` and any nested `go.mod`). The update adds a `.claude` exclude to `.go-arch-lint.yml` when the file has an exclude list and no such entry.

### Fixed

- **JSON mode keeps the audit log.** Only the console writer is silenced. A log file that was requested and cannot be opened fails the command.
- **`config validate` runs per-option validation**, including log level, color, output format, and numeric limits. Log file paths that traverse or resolve through a symlink are rejected.
- **Generators and coverage checks fail closed.** An interrupted constants write cannot leave a truncated `keys_generated.go`, and a coverage or documentation write failure is not reported as success.
- **Import rewriting uses `go/ast`.** Update and init no longer rewrite the upstream module path inside comments and string constants with `sed`.

## [0.1.0] - 2026-04-01

### Added
- Framework versioning via `.ckeletin/VERSION`
- `task ckeletin:version` command to display framework version
- `task ckeletin:update:dry-run` for safe update preview
- Post-update build verification in `task ckeletin:update`
- Framework CHANGELOG (this file)
- AI agent configuration stack (`AGENTS.md`, `CLAUDE.md`, `.claude/rules/`, `.claude/hooks.json`)
- 14 Architecture Decision Records (ADR-000 through ADR-014)
- 37 validation and build scripts
- Comprehensive task system with tiered quality checks

### Infrastructure
- Centralized configuration registry with auto-generated constants
- Structured logging with Zerolog (dual console + file output)
- Bubble Tea UI framework integration
- Test utilities (`testutil` package)
- License compliance checking (dual-tool: go-licenses + lichen)
- Security scanning (semgrep, gitleaks, govulncheck)
