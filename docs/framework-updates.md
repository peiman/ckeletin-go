# Framework Updates

How the ckeletin framework update mechanism works, and how to use it safely.

## Overview

ckeletin-go separates your project code from the framework layer. The `.ckeletin/` directory contains infrastructure — Taskfile, config registry, logger, validation scripts, ADRs — that updates independently without touching your code in `cmd/`, `internal/`, `pkg/`, or `docs/adr/`.

This means you get framework improvements (better validation, new scripts, updated ADRs, improved AI agent configuration) without merge conflicts in your business logic.

## Keeping project tests when the updater changes

Run `task ckeletin:test:upgrade` after installing the framework. This runs
the project veto and configuration generator tests shipped in
`.ckeletin/test/upgradecheck`. The default preview builds the candidate and
runs the framework packages and scripts. It does not recursively start
another update. Put application-specific checks in your own test suite or
in a [preview task](#step-2-check-compatibility).

Existing projects keep their copies of `test/integration/`. Before migrating,
review any custom assertions in the old fixture. In particular, keep checks
for your data and policies in the application. File status alone cannot tell
you if the contents of an untracked file changed.

1. Once the installed framework provides the package, import
   `<your-module>/.ckeletin/test/upgradecheck` in your integration tests.
   Call `upstream, project := upgradecheck.Setup(t, true)` to create local
   repositories with working update tasks. Use `false` for direct checks of
   name rewriting that do not need the task scripts.
2. Replace calls to the old `setupFrameworkFixture` and remove its unused
   setup helpers only after checking for local edits. Older fixtures that copy
   a fixed list of scripts can miss new helpers and fail before exercising
   your policy. Keep your customized cases. Remove a duplicate stock veto
   or configuration test only once you see its replacement run.
3. Check both the rejection and success paths. Confirm your data survives,
   then run `task check`. Go's `./...` pattern alone skips hidden directories.

## Moving audit logs to user state

The framework registry now selects a per-user audit path. Applications that
apply registry defaults to root flags inherit it even if the original flag
registration in `cmd/root.go` still mentions `./logs`. Check the effective
`--log-file-path` in the rebuilt command's help. Existing files are left in
place. To retain an explicit path, set `app.log.file_path` in project defaults.

The updater preserves application tests. If `main_test.go` checks the old path,
adapt the subprocess tests in the application before enabling a preview gate
that runs them. For an application named `demo`:

1. In `isolateSubprocessEnv`, append `"XDG_STATE_HOME="+filepath.Join(dir, "state")`
   and `"LOCALAPPDATA="+filepath.Join(dir, "state")`.
2. Expect `filepath.Join("state", "demo", "logs", "app.log")` under the temporary
   home. In the unwritable case, block `state` with a file instead of `logs`.
3. Pass `"--output", mode` in both audit failure tests so a JSON project default
   cannot change the text case. Run `go test -count=1 -run '^TestRun_.*Audit' .`
   and then `task check`.

If the updater reports a local difference at the same framework version,
inspect the diff and use a versioned release. Do not discard local changes
to force this migration.

## Quick Reference

| Command | Purpose | Modifies files? |
|---------|---------|-----------------|
| `task check` | Ordinary gate. Also prints a notice when upstream `.ckeletin/VERSION` is a newer semver | No |
| `task ckeletin:check-update` | The same comparison, on demand | No |
| `task ckeletin:check-update format=json` | `current`, `latest`, `update_available` | No |
| `task ckeletin:update:dry-run` | Compare upstream framework revisions | No |
| `task ckeletin:update:check-compatibility` | Prepare, build and test an isolated copy | No |
| `task ckeletin:update` | Apply the update (upstream default branch) | Yes (creates a commit) |
| `task ckeletin:update version=v0.12.0` | Apply the framework pinned by that git tag | Yes (creates a commit) |
| `task ckeletin:version` | Show current framework version (`.ckeletin/VERSION`) | No |

`task check` compares framework versions, not how many commits touch `.ckeletin/`. The notice does not fail the build, does not run in CI, and stays quiet when you set `CKELETIN_SKIP_UPDATE_CHECK=1`, when you are offline, or when no `ckeletin-upstream` remote exists. A local version ahead of upstream is not an update. The version you see is `.ckeletin/VERSION`. `version=` is a git tag that pins a commit; it is not a second version number. `task ckeletin:update` prints `CKELETIN_UPDATE_RESULT` with `from`, `to`, `kept`, `committed` and `discarded`. A kept replacement can still be uncommitted. A stop leaves `from` installed, `to` null and `kept` false.

In `task --silent ckeletin:check-update format=json`, `update_available` compares versions.
`upstream_revision` identifies the Git commit used to read the upstream
version. Two commits can carry the same version. The update command resolves
its target separately. Check `target_revision` for the selected commit
and `kept` to see whether the replacement stayed in the project.
A stop before target selection has no target revision. Keep the local
difference check even when versions match.

## Local changes to `.ckeletin/`

Before it replaces anything, the update compares your `.ckeletin/` with upstream at the framework version you have now. Names the update rewrites (module path and binary name) are not a local change. Anything else is.

Starting with framework 0.2.24, when upstream has advanced to a new version, the updater uses the first commit on the main branch that introduced your installed version. Later work on the next release can still carry your version number. While upstream reports the same version as your project, a different framework tree still stops the update.

The updater runs from the installed framework. Projects on 0.2.20 through 0.2.22 can still report `local_difference` for an untouched installation. Follow the [migration notes for v0.14.0](https://github.com/peiman/ckeletin-go/releases/tag/v0.14.0) and review any real edits before replacing files. An untouched 0.2.23 installation can upgrade to 0.2.24 without discarding changes.

When upgrading to the [separate JSON renderer](../.ckeletin/docs/adr/015-rendering-boundary.md), keep existing `output` calls or move presentation imports to `.ckeletin/pkg/render`. The migration registers the new component and adds it to the allowed dependencies of `output` and `presentation` in the standard layout. For a custom layout, check those mappings manually. Keep flag handling and `Execute` in the command layer. After moving the last presentation caller, remove its permission to import `output` and run `task validate:layering`.

The migration preserves the current permissions of `.go-arch-lint.yml`. If an earlier migration changed them, restore the intended permissions from your own records.

Uncommitted changes always stop the update. A committed local difference stops the update and the compatibility check. The command prints the difference and does not replace `.ckeletin/`. The dry run prints the difference, says the update would stop, and still changes nothing. It shows incoming changes when the installed baseline is known.

```bash
task ckeletin:update discard_local=1
```

`discard_local=1` continues, discards that committed difference, and says so. It does not discard uncommitted changes.

A stop looks like:

```text
CKELETIN_UPDATE_RESULT={"status":"stopped","reason":"local_difference","from":"0.2.3","to":null,"kept":false,"committed":false,"discarded":false}
```

`reason` identifies `uncommitted`, `local_difference`, `unknown_version`, `local_project_changes`, `upstream_unavailable` or `unknown_ref`. `discarded` is true only when a committed difference was discarded.

## Project defaults

Register new application keys in `internal/config/commands/`. Follow the
[ping example](../AGENTS.md#add-an-application-setting). Commit the provider
and regenerated constants together. When the constants differ from upstream,
the guard runs the installed generator in a temporary copy of the committed
project. Only matching output is accepted. Uncommitted framework edits and
other local differences still stop the update.

Older installed updaters can report `local_difference` for generated keys.
Run `task validate:constants` and inspect the local difference in
`task ckeletin:update:dry-run`. If validation fails or any other framework
file differs, preserve and review those edits first. Only after confirming
the sole difference is reproducible generated output, try the reviewed
`discard_local=1` option in a disposable copy. Verify the
application's default and override before applying the same update.

A default you choose for a framework option belongs in `internal/projectdefaults/ckeletin-project.toml`, not in `.ckeletin/`. The key is a registry key such as `"app.log_level"`. An unknown key fails at startup. The update does not replace that file. A config file, environment variable, or flag still wins over the project default, and the project default wins over the framework default.

## The Safe Update Workflow

Always follow this sequence:

### Step 1: Preview

```bash
task ckeletin:update:dry-run
```

Compare the upstream baseline for the installed version with the target.
This excludes routine project renames and runs no code from the candidate.
If the baseline is unknown, the task reports that it cannot compare them.
Both previews fetch Git objects and leave the project files and index alone.

### Step 2: Check Compatibility

```bash
task ckeletin:update:check-compatibility
```

The task combines the current working files and the selected framework in a temporary directory. It rewrites imports and names, tidies modules, regenerates configuration constants when present, runs migrations, builds the application and tests the framework packages and scripts. These explicit tests matter because `go build ./...` skips hidden directories and an application may import only part of the framework.

After the checks pass, the task shows the prepared changes to `.ckeletin/`,
`go.mod`, `go.sum` and `.go-arch-lint.yml`, including migration effects.
Files written by tests or your preview task are excluded. The checks still
run when preparation leaves nothing to install. Commit or set aside local
changes to these paths before running the compatibility check.

A direct update runs these checks too, before replacing any file. Both commands use the updater already installed in your project. Older installations gain this protection only after upgrading.

To require an application test too, set `PREVIEW_TASK` under the existing `includes.ckeletin.vars` in your root `Taskfile.yml`. Keep your other variables. For example, to run your own contract tests:

```yaml
includes:
  ckeletin:
    taskfile: .ckeletin/Taskfile.yml
    vars:
      PREVIEW_TASK: check:contract

tasks:
  check:contract:
    cmds:
      - go test -count=1 ./internal/contract/...
```

Choose one project task that runs without Git metadata. It can group several checks. Both a compatibility preview of an incoming change and a real update run that task against the resolved candidate after the framework tests pass. A missing or failing task stops replacement. A dry run only shows differences. Use trusted tasks and candidates. The temporary directory does not isolate a command from external services or absolute paths.

### Step 3: Apply the Update

```bash
task ckeletin:update
```

Applies the framework update and creates a single, revertable commit. See the next section for exactly what this does.

## What `task ckeletin:update` Does

1. Check the installed framework against its upstream baseline. Stop on local edits to protected files.
2. Resolve the requested ref or the upstream default branch to one commit. Use that same commit throughout.
3. Run the compatibility checks in a disposable copy, including the project task if selected. A failed check stops here and preserves the installed framework and staged work.
4. Replace the framework tree and repeat the preparation steps in the checkout. The installed updater keeps a private copy of its preparation script during replacement so even a candidate with a different script uses the same steps.
5. Stage the framework, module files and architecture configuration. Build and verify the actual installation before committing those paths. Use `commit=false` to leave the update staged.

### Projects without command options

A project that uses only framework settings can omit `internal/config/commands`.
The constants and schema generators still load the framework registry.
If the path exists, Go must be able to import the package. Fix a broken
registration before retrying. An empty directory with no buildable Go files
also fails the import.

The application must still build and the framework tests must pass with the
project's dependencies. A missing dependency is a separate failure. Review
the diagnostic before changing your module files.

## Which files can change

| May change | Preserved |
|----------------------------|-----------------------------|
| `.ckeletin/Taskfile.yml` | `Taskfile.yml` (your aliases + custom tasks) |
| `.ckeletin/pkg/config/` | `cmd/*.go` (your commands) |
| `.ckeletin/pkg/logger/` | `internal/` (your business logic) |
| `.ckeletin/pkg/testutil/` | `pkg/` (your public packages) |
| `.ckeletin/scripts/` | `docs/adr/` (your ADRs, 100+) |
| `.ckeletin/docs/adr/` (framework ADRs, 000-099) | `.golangci.yml`, `.goreleaser.yml` |
| `.ckeletin/VERSION`, `go.mod`, `go.sum` | `internal/ui/json.go` |
| `.ckeletin/CHANGELOG.md`, `.go-arch-lint.yml` | `AGENTS.md`, `CLAUDE.md` |

The checkout replaces `.ckeletin/`. Module resolution and migrations can also update `go.mod`, `go.sum` and `.go-arch-lint.yml`. Local changes to those files stop the update. Unrelated staged files stay staged and outside the update commit.

`.ckeletin/CHANGELOG.md` is what the update prints when `.ckeletin/VERSION` changes. The root `CHANGELOG.md` is not checked out. `task check` fails when framework files change without an edit to the framework changelog. Docs under `.ckeletin/docs/` are exempt.

`task generate:command` is a framework task. Keep the project entry as a forwarding that passes `name` and `CLI_ARGS`. A bare `task:` call drops both, so `name=<name>` never reaches the generator. The post-update migration prints the forwarding when your Taskfile still runs the generator itself.

## How Import Rewriting Works

When you fork ckeletin-go and run `task init`, your module path changes (e.g., from `github.com/peiman/ckeletin-go` to `github.com/you/myapp`). Framework code in `.ckeletin/pkg/` imports need to reflect your module path, not the upstream one.

The update uses an AST-based rewriter (`.ckeletin/scripts/rewrite-imports/main.go`) that:

- Parses each `.go` file using Go's `go/ast` package
- Finds import statements matching the upstream module path
- Replaces them with your project's module path
- Only modifies actual import paths — never comments, strings, or partial matches
- Sorts imports after rewriting

This is fundamentally safer than `sed`-based string replacement because it understands Go syntax. A string like `"github.com/peiman/ckeletin-go"` in a comment or test fixture won't be incorrectly rewritten.

## Handling Breaking Changes

### Detection

A failure in the temporary copy stops the update with `kept=false`. Look for `reason=preflight_failed` or `reason=consumer_gate` and the target revision in the result. Inspect the first failing step before retrying.

A later failure while verifying the actual installation can leave changes staged for inspection. Check `.ckeletin/CHANGELOG.md` and the staged paths. No commit was created. Revert an update commit only if the task actually committed and you have identified that commit.

### Prevention

Always run compatibility checking first:

```bash
task ckeletin:update:check-compatibility
```

This tests preparation, the build and framework packages in a copy. If it reports incompatibility, review the build errors and `.ckeletin/CHANGELOG.md` before proceeding.

## Framework Versioning

| Item | Location | Purpose |
|------|----------|---------|
| Version file | `.ckeletin/VERSION` | Current framework version (semver) |
| Changelog | `.ckeletin/CHANGELOG.md` | What changed, in Keep a Changelog format |
| Version command | `task ckeletin:version` | Display the current framework version |

The framework version is independent of your project version. It tracks changes to the infrastructure layer only.

## AI Agents and Framework Updates

The update workflow is designed to be AI-agent-friendly:

- **`task ckeletin:update:dry-run`** is safe to run at any time (read-only)
- **`task ckeletin:update:check-compatibility`** prepares and verifies the candidate in a temporary project
- **`task ckeletin:update`** creates a single revertable commit
- The entire workflow is deterministic and non-interactive — no prompts, no user input required

An AI agent following the safe update workflow (dry-run → check-compatibility → update) can keep the framework current without human intervention. The result covers preparation, the build, framework tests and any selected project task.

When the framework updates, the AI agent configuration stack (`AGENTS.md` patterns, validation scripts, enforcement rules) improves with it — making the agent more effective over time.

## FAQ

### "Cannot update: this appears to be the upstream repo itself"

You're running `task ckeletin:update` in the original ckeletin-go repository, not a fork. Run `task init name=myapp module=github.com/you/myapp` first to initialize your project.

### "Framework is already up-to-date"

No changes between your `.ckeletin/` and upstream. Nothing to do.

### Preparation fails during an update

A failure while replacing or preparing the framework prints `CKELETIN_UPDATE_RESULT` with `status` set to `prepare_failed` and `committed` set to `false`. A partial update may include staged and unstaged changes. Inspect both in `.ckeletin/`, `go.mod`, `go.sum` and `.go-arch-lint.yml` before retrying. Preserve any unrelated work in the index.

### Build fails after update

1. Read the build error output carefully
2. Check `.ckeletin/CHANGELOG.md` for breaking changes in the latest version
3. Fix compilation errors in your code to match the new framework API
4. If the result says `kept=true`, the failed update remains in the checkout. Inspect the staged changes before undoing any of them. The latest commit may belong to your application.

### Import rewriting missed something

The AST rewriter only processes `.go` files under `.ckeletin/`. If you have Go files elsewhere that import `.ckeletin/` packages directly (unusual but possible), they won't be automatically rewritten. Fix manually:

```go
// Before (upstream path):
import "github.com/peiman/ckeletin-go/.ckeletin/pkg/config"

// After (your project path):
import "github.com/you/myapp/.ckeletin/pkg/config"
```

### Will I get merge conflicts?

No. The update uses `git checkout` (not `git merge`), so it overwrites `.ckeletin/` entirely with the upstream version. There are no merge conflicts in the traditional sense.

If you had local modifications to files inside `.ckeletin/`, they will be overwritten. This is by design — `.ckeletin/` is upstream-owned. Put your customizations in project-owned files (`Taskfile.yml`, `.golangci.yml`, `cmd/`, `internal/`, etc.).

### Can I pin to a specific framework version?

Yes. Pass a version tag to target a specific release instead of the latest:

```bash
# Preview a specific version
task ckeletin:update:dry-run version=v0.2.0

# Check compatibility with a specific version
task ckeletin:update:check-compatibility version=v0.2.0

# Update to a specific version
task ckeletin:update version=v0.2.0
```

Without the `version` parameter, all commands follow the upstream default branch.

### How is the framework version released?

Feature commits record framework notes under `## [Unreleased]` in `.ckeletin/CHANGELOG.md`. They do not edit `.ckeletin/VERSION`.

`task release:framework` reads that section, bumps the version (`bump=patch` by default, or `minor` or `major`), writes `.ckeletin/VERSION`, moves the notes under the new heading, commits, and tags `framework-vX.Y.Z`. `push=1` publishes the commit and the tag. That tag is the framework release. A derived app fetches it with `task ckeletin:update version=framework-vX.Y.Z`.

`framework-v*` does not publish the reference CLI. App tags stay `v0.13.5` and the like.

### Does the update commit bypass hooks?

No. `task ckeletin:update` runs the application's hooks. `commit=false` leaves the files staged and does not commit. The old `--no-verify` bypass is gone.

## CI Integration

You can automate framework update checking in CI. Here's a GitHub Actions example that runs weekly and creates an issue when updates are available:

```yaml
# .github/workflows/framework-update-check.yml
name: Check Framework Updates

on:
  schedule:
    - cron: '0 9 * * 1'  # Every Monday at 9am UTC
  workflow_dispatch:       # Allow manual trigger

jobs:
  check-update:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod

      - name: Install Task
        uses: arduino/setup-task@v2
        with:
          version: 3.x

      - name: Check for framework updates
        id: check
        run: |
          OUTPUT=$(task ckeletin:update:dry-run 2>&1)
          echo "$OUTPUT"
          if echo "$OUTPUT" | grep -q "would stop ("; then
            exit 1
          elif echo "$OUTPUT" | grep -q "^No changes in the upstream framework"; then
            echo "has_update=false" >> "$GITHUB_OUTPUT"
          else
            echo "has_update=true" >> "$GITHUB_OUTPUT"
            echo "diff<<EOF" >> "$GITHUB_OUTPUT"
            echo "$OUTPUT" >> "$GITHUB_OUTPUT"
            echo "EOF" >> "$GITHUB_OUTPUT"
          fi

      - name: Check compatibility
        if: steps.check.outputs.has_update == 'true'
        id: compat
        run: |
          if OUTPUT=$(task ckeletin:update:check-compatibility 2>&1); then
            echo "$OUTPUT"
            if echo "$OUTPUT" | grep -q "^No changes after preparing"; then
              echo "unchanged=true" >> "$GITHUB_OUTPUT"
            fi
            echo "compatible=true" >> "$GITHUB_OUTPUT"
          else
            echo "$OUTPUT"
            echo "compatible=false" >> "$GITHUB_OUTPUT"
          fi

      - name: Create issue for available update
        if: steps.check.outputs.has_update == 'true' && steps.compat.outputs.unchanged != 'true'
        uses: actions/github-script@v7
        with:
          script: |
            const compatible = '${{ steps.compat.outputs.compatible }}' === 'true';
            const label = compatible ? '🟢 compatible' : '🔴 incompatible';
            const body = compatible
              ? `A compatible framework update is available.\n\n\`\`\`\n${{ steps.check.outputs.diff }}\n\`\`\`\n\nRun \`task ckeletin:update\` to apply.`
              : `A framework update is available but has compatibility issues. Review the build errors before updating.\n\n\`\`\`\n${{ steps.check.outputs.diff }}\n\`\`\``;
            await github.rest.issues.create({
              owner: context.repo.owner,
              repo: context.repo.repo,
              title: `Framework update available (${label})`,
              body: body,
              labels: ['framework-update']
            });
```

This workflow:
1. Runs `task ckeletin:update:dry-run` to detect available updates
2. If updates exist, runs `task ckeletin:update:check-compatibility` to test build
3. Creates a GitHub issue with the diff and compatibility status

## Recovering an interrupted update

Start with a clean framework and clean update-owned support files. Record the
current commit before applying an update. If the updater stops, confirm it
has exited. Save the worktree and index before repairing anything. Inspect
both staged and unstaged changes against that commit. If HEAD advanced,
review the commit before deciding what to keep.

If HEAD is unchanged, restore **only paths the updater changed** from the
recorded commit in both the index and worktree. At framework checkout this
is `.ckeletin/`. Later steps can also affect `go.mod`, `go.sum` and
`.go-arch-lint.yml`. Inspect any untracked files separately. Preserve prior
edits, unrelated staged work and drafts. Rerun `task check` and a familiar
application command before trying another update. The discard option does
not repair a partial checkout.
