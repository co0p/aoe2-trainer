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

## Cross-platform builds

```sh
make build-cross
```

Builds the release apps, `aoe2-trainer` and `xs-lint`, into `dist/` for Windows
and, when run on macOS, for both darwin architectures. Linux is built in CI.

`make clean` removes both `bin/` and `dist/`.

## Apps

The build produces three binaries:

- `aoe2-trainer` — the trainer. See `README.md` for usage.
- `xs-lint` — validates XS scripts; used by `make lint-xs`.
- `build-order-extract` — fetches build orders; used by `make extract-build-orders` or run directly with a URL.
