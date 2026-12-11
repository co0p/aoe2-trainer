# 0016 — String constants for long text

- Date: 2026-12-11

## Context

Help text, error messages, and other longer text strings are currently embedded inline throughout the CLI code. This makes the code harder to read, harder to maintain, and harder to test. When text is long or repeated, inline strings make functions harder to scan and obscure the logic.

For example, `cmd/aoe2-trainer/main.go` contains a 20-line help string inline in `printUsage()`. Similar multi-line strings appear in error messages and status messages.

## Decision

Define all long text strings (longer than one line or repeated more than once) as constants at the top of their package or file. 

**Rules:**
1. Single-line strings can stay inline if they're not repeated
2. Any string longer than one line must be a constant
3. Any string repeated more than once must be a constant
4. Constant names describe what the text is for, not what it says
5. Group related constants together
6. Use backticks for multi-line strings to preserve formatting

**Example:**

```go
const (
    // CLI help text
    usageText = `usage: aoe2-trainer <command> [options]

commands:
  train <file.xsdat>    Run a build order training session
  install [options]     Install the telemetry script
  ...
`
    
    // Error messages
    errGameInstallNotFound = "could not find the Age of Empires II install"
    errTelemetryNotFound   = "telemetry file not found"
)

func printUsage() {
    fmt.Fprint(os.Stderr, usageText)
}

func main() {
    if err != nil {
        fmt.Fprintln(os.Stderr, errGameInstallNotFound)
    }
}
```

## Rationale

- **Readability**: Code logic stands out when strings are defined separately
- **Maintainability**: Change a message once, and it's consistent everywhere
- **Reusability**: The same message can be used in multiple places without duplication
- **Testing**: Constants can be tested independently of logic
- **Localization**: If the trainer is translated, all strings are in one place
- **Git diffs**: Changes to text don't clutter diffs of logic changes

## Alternatives considered

- **Resource files** (YAML, JSON): Too heavy for a CLI tool; constants are simpler.
- **Keep inline**: Current approach; hurts readability and maintainability.
- **Comments instead of constants**: Comments don't prevent duplication or improve testability.
- **Global var**: Rejected; constants are immutable and clearer in intent.

## Consequences

- CLI packages will have a `const` block at the top defining all help text, error messages, and status text
- Functions become shorter and more focused on logic
- Text strings are centralized and easy to find for changes or localization
- Package size increases slightly (duplicated by constants, not inline)
- Code review becomes easier: separate concerns for text vs. logic

## Implementation Status

- [ ] Extract help text from `cmd/aoe2-trainer/main.go` to constants
- [ ] Extract error messages from all adapters and applications
- [ ] Extract status messages (e.g., "installed Trainer Telemetry")
- [ ] Update existing code to use constants
- [ ] Document constant naming convention in `docs/coding.md`
