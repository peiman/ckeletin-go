# ADR-015 — Separate JSON rendering from Cobra integration

## Status

Accepted

## Context

The output package combined JSON encoding with flag registration and
command execution. A presentation package that only needed an envelope
therefore imported Cobra. Consumers already depend on the output API and
update the framework independently of their application code.

## Decision

`.ckeletin/pkg/render` owns the envelope, responder interface, JSON writer
and state for one sequential invocation. Its production dependencies are
all in the Go standard library. The presentation packages in `internal/ui`,
`internal/docs` and `internal/check` use it directly.

`.ckeletin/pkg/output` is part of the command layer. It adapts Cobra flags,
command paths, streams, logging and process exits. It exposes the existing
JSON types through aliases and delegates writes to the renderer. The two
import paths share the same sentinel and completed result. Only a complete
write records a result. Each execution clears the preceding result before
running the command.

Business logic continues to report progress through `progress.Reporter`.

## Consequences

Existing consumers can keep their imports. The update adds the renderer
to recognized lint configurations and retains permission for older
presentation code to call the output adapter. Consumers can move those
callers to `render` before removing that permission. The reference
configuration already enforces this separation.

The state models the existing sequential CLI lifecycle. Concurrent
command sessions would need a separate state owner per invocation.

## Enforcement

- `task validate:layering` checks the component boundaries in
  `.go-arch-lint.yml`. `TestViolation_ARCH003_RenderingBoundary` injects
  forbidden imports in the upstream tree.
- `TestRenderingDependencies` checks the renderer's transitive dependencies
  and excludes Cobra and the adapter from the presentation graph.
- `TestExecute_SharedRenderer` exercises both APIs, audit records, exit
  status and repeated execution. `TestRenderMigrationPreservesConsumerRules`
  checks the update path and replay.
