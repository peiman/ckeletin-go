# ADR-005: Auto-Generated Configuration Constants

## Status
Accepted

## Context

Using string literals for config keys leads to:
- Typos causing runtime errors
- No compile-time validation
- Difficult refactoring
- Hard to discover available keys

Example problem:
```go
// Typo won't be caught until runtime
value := viper.Get("app.ping.output_messge") // Wrong!
```

## Decision

Auto-generate compile-time constants from the configuration registry:

```bash
task generate:config:key-constants
```

Generates `.ckeletin/pkg/config/keys_generated.go`:
```go
const (
    KeyAppLogLevel            = "app.log_level"
    KeyAppPingOutputMessage   = "app.ping.output_message"
    KeyAppPingOutputColor     = "app.ping.output_color"
)
```

Usage:
```go
// Compile-time safe
message := getConfigValueWithFlags[string](cmd, "message", config.KeyAppPingOutputMessage)

// Typo caught at compile time
message := getConfigValueWithFlags[string](cmd, "message", config.KeyAppPingOutputMessge) // Error!
```

## Consequences

### Positive
- Compile-time type safety
- IDE autocomplete for config keys
- Refactoring-friendly
- Self-documenting
- Catches typos early

### Negative
- Code generation step required
- Must re-run after config changes

### Mitigations
- Pre-commit hook validates constants are up-to-date
- Simple generation script
- Documented in contributing guide

## Workflow

1. Add the option to its provider in `internal/config/commands/`
2. Run `task generate:config:key-constants`
3. Use generated constant in code
4. Pre-commit hook validates consistency automatically

## Enforcement

`task check` runs `task validate:constants`. It compares the generated file
with the registry and [parses direct calls](../../scripts/config-keys/main.go)
to `getConfigValueWithFlags[T]` in non-test `cmd/*.go` files. A literal
third argument fails. The flag name can still be a string.

**Honor-system gaps**:
- Review aliases, computed keys and other lookup paths. The parser sees
  direct syntax and does not trace values through the program.
- Verify that each command reads the intended setting. A valid generated
  constant can still name the wrong option.

## References
- `.ckeletin/scripts/generate-config-constants.go` - Generator
- `.ckeletin/scripts/check-constants.sh` - Pre-commit validation script
- `.ckeletin/pkg/config/keys_generated.go` - Generated constants
- `.lefthook.yml` - Pre-commit validation
- `Taskfile.yml` - `task validate:constants` command
