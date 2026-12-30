# ADR-014: ADR Enforcement Policy

## Status
Accepted

## Context

Framework ADRs cover architecture, code quality, and workflow decisions. Enforcement varies widely: some ADRs have multiple automated validators (`task validate:*` scripts, semgrep rules, linter checks), while others rely purely on developer discipline (honor system).

Inconsistent enforcement means architectural decisions silently erode over time. Developers may not even know a rule exists if nothing prevents them from breaking it.

## Decision

### 1. Every ADR MUST have automated enforcement where technically feasible

If a decision can be checked by a tool, it must be. The enforcement ladder below lists mechanisms in order of preference (strongest first):

| Level | Mechanism | Example |
|-------|-----------|---------|
| 1 | **Compile-time** | Build tags, type system constraints |
| 2 | **Linter** | golangci-lint rules, go-arch-lint |
| 3 | **Semgrep** | Pattern-based SAST rules |
| 4 | **Validator script** | `task validate:*` scripts |
| 5 | **CI-only** | Checks that run only in CI pipeline |
| 6 | **Honor system** | Documented but not automated (last resort) |

Prefer higher levels — they catch violations earlier and require less effort to maintain.

### 2. ADRs where automation isn't possible MUST document the gap

If an ADR cannot be fully automated, it must explicitly state:
- What IS automated (and by which tool)
- What remains honor system
- Why automation isn't feasible

### 3. Every ADR MUST include a standardized `## Enforcement` section

This section documents how the ADR is enforced, which tools run, and what gaps remain.

### 4. A living enforcement audit table tracks status

The table covers this framework and the upstream Go reference project.
Rows 100 and above belong only to that reference project. A generated
application owns its own decisions in `docs/adr/` and keeps its records
outside the replaceable framework. Generated projects omit the upstream
`test/conformance` suite, including the audit and mock import checks.

In the upstream Go reference repository, run
`go test -count=1 -run '^TestEnforcementAudit' ./test/conformance` to
compare the rows with numbered files in both ADR directories. The test
also checks the number in a first-line `# ADR-NNN` heading when present.
A Full rating requires a blank gap cell or an em dash. The test also rejects Full when a decision lists gaps
using the `**Honor-system gaps**:` label and dash bullets, as in
[ADR-001](001-ultra-thin-command-pattern.md#enforcement).
Review each mechanism and gap when changing a decision.
A matching row cannot establish that the tool enforces the rule.

## Enforcement Audit

| ADR | Title | Enforcement | Status | Gap |
|-----|-------|------------|--------|-----|
| 000 | Task usage and naming | `validate:task-naming` and `ckeletin:validate:hook-forwardings` | Partial | Compare CI, hooks and documented commands with the local tasks and flags. |
| 001 | Ultra-thin commands | `validate:commands` and Semgrep `no-os-exit` in internal packages | Partial | Business logic detection is heuristic. Review each exemption reason and the file’s size and structure. |
| 002 | Config registry | `validate:defaults` and `validate:config-consumption` | Partial | Both look for the spelling `viper`. Review aliased imports, exempt files and provider registration. |
| 003 | Dependency injection | Go interfaces, `validate:layering`, Semgrep `no-mock-frameworks` and upstream `TestMockImports` | Partial | Review new constructors and test doubles. Import checks recognize specific mocking packages. |
| 004 | Config validation | Runtime checks, `validate:security`, gosec, Semgrep and config tests | Partial | The script checks names. Verify each new loading path applies the file and value limits. |
| 005 | Generated config keys | `validate:constants` compares regenerated keys | Partial | Review call sites for literal keys. The comparison only checks the generated file. |
| 006 | Structured logging | zerologlint, Semgrep `no-fmt-print-in-cmd` and `log-error-and-return`, logger tests | Partial | Review level, context and destination. The rules match particular calls and paths. |
| 007 | Optional Bubble Tea UI | *None* | Honor system | Choose a UI appropriate for the command. Other implementations can satisfy the interface. |
| 008 | GoReleaser releases | `test:release` builds a snapshot. Tag CI gates publication on tests, build and conformance. | Partial | A snapshot skips publication. Verify the assets actually published for each target. |
| 009 | Layered architecture | `validate:layering` checks configured imports with go-arch-lint | Partial | Review responsibilities and exclusions, including the entry point, scripts and tests. |
| 010 | Package organization | `validate:package-organization` checks placement and public imports | Partial | Review exceptions, external usefulness and API compatibility. Transitive checks cover active normal and dev builds. |
| 011 | License compliance | `check:license` runs go-licenses on source and lichen on the built binary | Partial | Review policy exceptions and dependencies unique to other target binaries. |
| 012 | Dev build tags | `ckeletin:validate:dev-build-tags` and CI dev and production builds | Partial | The script matches text in `cmd/dev*.go`. Check filenames and whether the expression actually excludes production. |
| 013 | Structured output and shadow logging | `validate:output`, JSON audit log tests and renderer tests | Partial | Review aliases, allowlisted writes and the data each command copies to the audit log. |
| 014 | Enforcement policy | Upstream `TestEnforcementAudit` | Partial | Review decisions absent from both records, enforcement sections, tool scope and remaining gaps. |
| 015 | JSON rendering boundary | `validate:layering`, upstream dependency tests, shared renderer and migration tests | Partial | The dependency test uses a dev build. Review other build variants and older consumers that retain permission to import the adapter. |
| 016 | Framework update boundary | Upstream module and local change guards, compatibility check, upgrade and integration tests | Partial | Module detection assumes a first-line declaration. Each application owns its veto and tests for custom behavior. |
| 100 | Upstream only, defer plugin architecture | Maintainer review | Honor system | Revisit the deferral when any adoption criterion in the upstream ADR is met. |

## Consequences

### Positive
- Architectural decisions are enforced consistently, not just documented
- New contributors discover constraints through tooling, not by reading every ADR
- The audit table makes enforcement gaps visible and trackable
- Enforcement ladder provides clear guidance on where to invest automation effort

### Negative
- More validator scripts and semgrep rules to maintain
- Review is still needed for context-dependent decisions
- Overhead of keeping the audit table current

### Mitigations
- Validators are simple shell scripts, easy to maintain
- Semgrep rules are declarative YAML
- The audit table is updated when ADRs change — it's part of the ADR review process

## References
- All ADR files in `.ckeletin/docs/adr/`
- `.semgrep.yml` for semgrep rules
- `.ckeletin/Taskfile.yml` for validator tasks
- `.ckeletin/scripts/validate-*.sh` for validator implementations
