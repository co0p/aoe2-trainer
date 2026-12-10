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

- `build-order-extract` — fetches a build order page and writes the JSON to `resources/`.
- `aoe2-trainer` — asks for a build order, waits for the `.xsdat` telemetry file, and runs the overlay. Run it as `./bin/aoe2-trainer <snapshot.xsdat>`. Stop it with Ctrl+C.
- `install` — finds the Age of Empires II install and profile, copies the telemetry script, and creates the Trainer Telemetry local mod. Run it as `./bin/install`.
- `xsdata-dump` — prints the latest snapshot from an `.xsdat` file.
