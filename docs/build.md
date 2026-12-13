# Build

Apps are built from `cmd/` and written to `bin/` at the repository root.

## Prerequisites

Go 1.26 or later, matching `go.mod`.

## Build an app

```sh
go build -o bin/build-order-extract ./cmd/build-order-extract
```

Run it with:

```sh
./bin/build-order-extract <url>
```

## Build all apps

```sh
make build
```

This creates `bin/` and builds every app under `cmd/` into it. Remove the
binaries with:

```sh
make clean
```

`go build ./...` only checks that packages compile; it does not write binaries to `bin/`.

## Apps

The build produces two main binaries:

### aoe2-trainer

The main application with built-in commands:

- `aoe2-trainer train <file.xsdat>` — asks for a build order, waits for telemetry, and runs the overlay. Stop with Ctrl+C.
- `aoe2-trainer train <file.xsdat>` — also works without the `train` keyword for backward compatibility.
- `aoe2-trainer install` — finds the Age of Empires II install and profile, copies the telemetry script, and creates the Trainer Telemetry local mod.
- `aoe2-trainer dump <file.xsdat>` — prints the latest snapshot from an `.xsdat` file (useful for debugging telemetry).

### xs-lint

Validates XS scripts for syntax errors. Used by `make lint-xs` to check `resources/xs/xsdata.xs`.

### build-order-extract

Fetches a build order page and writes its JSON to `resources/`. Run one page with `./bin/build-order-extract <url>`, or re-extract every saved build order from its source URL with `make extract-build-orders`.
