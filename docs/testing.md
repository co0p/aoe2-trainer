# Testing

Tests are the safety net for agentic changes. A change without a test is unverified, and a test that has never failed proves nothing.

## Workflow

1. Write the test first, describing the behaviour that should exist.
2. Run it and confirm it fails for the expected reason.
3. Write the smallest implementation that makes it pass.
4. Rerun the full suite and `go vet`.

## Commands

Run from the repository root:

```sh
go test ./...
go vet ./...
```

## Integration tests

Tests that need the running game are guarded by the `integration` build tag,
so `go test ./...` never runs them. No such tests exist yet. Compile integration
tests without running them with:

```sh
go test -tags integration -run '^$' ./...
```

## Placement

- Tests live next to the package they test, in `_test.go` files.
- Test the public behaviour of a package, not its internals, unless the test is in the same package and needs unexported helpers.
- Parser and extractor tests use local fixtures. Unit tests must not call the network.
- End-to-end tests that need the game live in the command package and use the `integration` build tag.

## What to test

- Extraction: page markup becomes the expected build order model.
- Serialisation: the JSON output round-trips and keeps its fields.
- Telemetry reading: a partial or corrupt `.xsdat` record is skipped, and the last complete snapshot is used.
- Future timeline and progression logic: step selection, timing, and drift.

Prefer table-driven tests for input/output cases. A bug fix gets a regression test that fails before the fix.
