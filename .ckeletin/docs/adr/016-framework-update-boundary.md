# ADR-016 — Framework update boundary

## Status

Accepted

## Context

A generated application needs framework fixes without replacing its own
commands, settings, tests or staged work.

## Decision

Only derived applications use the updater. It replaces `.ckeletin/`. Preparation can also change `go.mod`,
`go.sum` and `.go-arch-lint.yml`. It checks for local differences, resolves
one target revision and prepares a disposable copy before replacing files.
A selected project check can reject the candidate there. The updater
verifies the installation before committing only the update paths.

## Consequences

The application owns changes outside those paths. Updating the framework
does not migrate application code or prove it still behaves as intended.
A failure during installation can leave changes for inspection.

## Enforcement

The tasks compare the second field on the first line of `go.mod` with
the upstream module. A match stops update and dry run with an error.
The compatibility check skips successfully. A leading comment or blank
line can prevent the match.

The update task runs `framework-local-diff.sh` and the compatibility check.
The framework tests in `.ckeletin/test/upgradecheck` exercise the project
veto and preview. Upstream `TestFrameworkLocalDiff` integration cases
check preservation of application files and the scope of the commit.

**Honor-system gaps**:
- Choose a project check that exercises the application's own behavior.
  The framework cannot infer which custom outputs and data must survive.
