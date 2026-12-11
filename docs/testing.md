# Testing

Tests are the safety net for agentic changes. A change without a test is unverified, and a test that has never failed proves nothing.

## Workflow

1. Write the test first, describing the behaviour that should exist.
2. Run it and confirm it fails for the expected reason.
3. Write the smallest implementation that makes it pass.
4. Rerun the full suite and `go vet`.

## Unit Tests vs Integration Tests

**Unit tests** (`go test ./...`):
- Fast, run on every commit in CI/CD
- Test logic in isolation with mocked dependencies
- No external requirements (game, files, network)
- Catch regressions early and quickly
- Example: parsing JSON, domain logic, overlay rendering

**Integration tests** (`go test -tags integration ./...`):
- Slower, require external dependencies (game running, files, etc.)
- Test real components working together
- Catch issues that unit tests miss (file format, timing, corruption)
- Run locally or on systems with the game available
- Example: screen capture finding the game window, telemetry file reading and parsing

**Rationale**: Unit tests are the fast feedback loop. Integration tests verify the actual system works with real dependencies.

## Commands

Run from the repository root:

```sh
# Unit tests only (runs in CI/CD)
go test ./...
go vet ./...

# Integration tests: compile only (no game required)
go test -tags integration -run '^$' ./...

# Integration tests: full run (requires game and telemetry)
go test -tags integration ./...

# Specific test
go test -tags integration -run TestReadTelemetryFileFromRunningGame ./internal/adapters/xsdata
```

## Integration Tests

Tests that need the running game are guarded by the `integration` build tag,
so `go test ./...` never runs them. Integration tests:

- Skip gracefully when requirements aren't met (game not running, telemetry file missing)
- Can be compiled without running: `go test -tags integration -run '^$' ./...` (useful for CI/CD syntax checking)
- Run fully on local machines with the game: `go test -tags integration ./...`
- Include tests for screen capture (macOS) and telemetry reading (snapshot file parsing)

See individual test files for details: `*_integration_test.go` in adapter packages.

## Placement

- Tests live next to the package they test, in `_test.go` files.
- Unit tests in `*_test.go`; integration tests in `*_integration_test.go` (guarded by `// +build integration`).
- Test the public behaviour of a package, not its internals, unless the test is in the same package and needs unexported helpers.
- Parser and extractor tests use local fixtures. Unit tests must not call the network.
- Integration tests that need the game live in adapter packages and use the `integration` build tag.

## What to test

**Unit tests:**
- Extraction: page markup becomes the expected build order model.
- Serialisation: the JSON output round-trips and keeps its fields.
- Domain logic: progression, game state handling, step advancement.
- Display: overlay rendering, text wrapping, coordinates.

**Integration tests:**
- Telemetry reading: a partial or corrupt `.xsdat` record is skipped, and the last complete snapshot is used.
- Screen capture: finding the game window, error handling, thread safety (macOS).
- Real game state: data accuracy over time, format validation, corruption recovery.

Prefer table-driven tests for input/output cases. A bug fix gets a regression test that fails before the fix.

See [docs/TESTING_QUICK_START.md](TESTING_QUICK_START.md) for a quick reference of commands.
