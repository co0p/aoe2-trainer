# Use Cases

The trainer's business logic is organized into use cases that are independent of CLI parsing and OS details. This makes the code testable, reusable, and easy to extend.

## Package structure

```
internal/application/usecases/
├── usecases.go           # Use case definitions
└── usecases_test.go      # Tests (skipped, pending implementation)
```

## Use cases

### Run

Executes a build order training session from XS telemetry.

**Inputs:**
- `ctx` — context for cancellation (Ctrl+C)
- `telemetryPath` — path to the `.xsdat` file
- `orders` — list of available build orders
- `in` — input reader for build order selection
- `out` — output writer for messages
- `errOut` — error output writer

**Behavior:**
1. Wait for telemetry to appear in the file
2. Display build orders and let user select one
3. Clear any stale telemetry
4. Execute the training session with the overlay
5. Report step changes and completion

**Called by:** `aoe2-trainer train <file>` or `aoe2-trainer <file>` (backward compatible)

### InstallMod

Installs the telemetry script and optionally prepares a custom map.

**Inputs:**
- `gameDataPath` — path to `AgeOfEmpires2Data` folder
- `userDataPath` — path to the user profile folder
- `mapName` — map to prepare (empty string to skip)

**Behavior:**
1. Find or auto-detect game and profile paths
2. Copy the XS telemetry script to the profile's XS folder
3. Create the `Trainer Telemetry` mod structure
4. Add a custom map (Arabia by default, or the specified map)
5. Report success and next steps

**Called by:**
- `aoe2-trainer install` (Arabia only)
- `aoe2-trainer prepare-map <name>` (custom map)

### DumpSnapshot

Prints the latest game state from a telemetry file.

**Inputs:**
- `telemetryPath` — path to the `.xsdat` file
- `out` — output writer

**Behavior:**
1. Read the latest snapshot from the file
2. Format and print: sequence, game time, age, resources, villagers, techs, buildings
3. Return error if file is invalid or missing

**Called by:** `aoe2-trainer dump <file>`

## Testing

Each use case is a plain function, making tests simple:

```go
func TestRun(t *testing.T) {
    // Create temporary files and writers
    // Call Run with test inputs
    // Verify output and state changes
}
```

Tests do not:
- Mock the CLI or OS
- Test flag parsing
- Depend on the global state

## Adding a new use case

1. Add a new function to `internal/application/usecases/usecases.go`
2. Write tests in `internal/application/usecases/usecases_test.go`
3. Add a new case in `cmd/aoe2-trainer/main.go` to call it
4. Update the CLI help text

Example:

```go
// In usecases.go
func ListMaps(gameDataPath string, out io.Writer) error {
    // List available maps
}

// In main.go
case "list-maps":
    if len(os.Args) != 2 {
        fmt.Fprintln(os.Stderr, "usage: aoe2-trainer list-maps")
        os.Exit(2)
    }
    if err := usecases.ListMaps(gamePath, os.Stdout); err != nil {
        fmt.Fprintln(os.Stderr, "aoe2-trainer:", err)
        os.Exit(1)
    }
```

## Related ADRs

- [ADR 0015](adr/0015-use-cases-and-cli-targets.md) — Design decision for use cases
- [ADR 0014](adr/0014-extensible-map-support.md) — Plan for multi-map support via `prepare-map`
