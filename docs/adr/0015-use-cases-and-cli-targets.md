# 0015 — Use cases and CLI targets

- Date: 2026-12-11

## Context

The CLI has grown to support multiple commands: `train`, `install`, `dump`, and the upcoming `prepare-map`. Each command uses different domain and adapter packages, making the main function large and difficult to follow. As new features are added, keeping the CLI and use cases in sync becomes harder.

The codebase needs clear boundaries between CLI targeting (parsing flags, routing commands) and use-case implementation (business logic for each command). This improves testability, readability, and makes adding new commands straightforward.

## Decision

Create a new `internal/application/usecases/` package that bundles the main functionality for each CLI target. Each use case is an independent function that:

1. Takes all required inputs (file paths, options) as parameters
2. Returns error or success
3. Has no dependency on CLI parsing or OS-specific details
4. Is fully testable with unit tests

### Use cases

- **TrainSession** — Run a build order training session
  - Takes: telemetry file path, build orders, I/O writers
  - Returns: error or success
  - Called by: `aoe2-trainer train <file>`

- **InstallMod** — Install the telemetry mod into the game
  - Takes: game install path, user profile path, optional map name
  - Returns: error or success
  - Called by: `aoe2-trainer install` or `aoe2-trainer prepare-map`

- **DumpSnapshot** — Print the latest game state from a telemetry file
  - Takes: telemetry file path, output writer
  - Returns: error or success
  - Called by: `aoe2-trainer dump <file>`

### Package structure

```
internal/application/usecases/
├── usecases.go           # Package documentation
├── train.go              # TrainSession use case
├── install.go            # InstallMod use case
└── dump.go               # DumpSnapshot use case
```

The main CLI (`cmd/aoe2-trainer/main.go`) becomes:

1. Parse flags and arguments
2. Call the appropriate use case with parsed values
3. Report errors to stderr
4. Exit with appropriate status codes

## Rationale

- **Separation of concerns**: CLI handles flags; use cases handle logic
- **Testability**: Use cases are plain functions, easy to test without mocking the CLI
- **Reusability**: Other CLI tools (future REST API, different interface) can use the same use cases
- **Clarity**: Each use case is self-contained and self-documenting
- **Growth**: Adding new commands is as simple as adding a new use case function

## Alternatives considered

- **Command structs** (like `cobra` or `urfave/cli`): Too heavy for a simple CLI; overkill for three commands.
- **Keep everything in main.go**: Current approach; becomes unmaintainable as more commands are added.
- **Shared `Config` struct**: Rejected; each use case has different needs; parameters are clearer.

## Consequences

- New package added: `internal/application/usecases/`
- Main function becomes smaller and focuses on routing
- Each use case is a single responsibility function
- Testing use cases is simpler; no need to test CLI parsing
- Adding a new command requires:
  1. Write the use case function in `usecases/`
  2. Add a case in main's command switch
  3. Write tests for the use case

## Implementation Status

- [ ] Create `internal/application/usecases/` package
- [ ] Extract `TrainSession` from current main
- [ ] Extract `InstallMod` from current main
- [ ] Extract `DumpSnapshot` from current main
- [ ] Update `cmd/aoe2-trainer/main.go` to call use cases
- [ ] Add unit tests for each use case
- [ ] Implement `aoe2-trainer prepare-map` using `InstallMod` with map name
