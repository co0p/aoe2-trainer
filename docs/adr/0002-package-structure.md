# 0002 — Go package structure

- Superseded by: 0006
- Date: 2026-12-08

## Context

Multiple apps share this codebase. Without explicit boundaries, HTTP, HTML, file I/O, and domain types leak into each other and become hard to test or replace.

## Decision

- Each distinct functionality lives in its own package folder under `internal/`, with a file named after the folder: `internal/parser/parser.go`, `internal/pagefetch/pagefetch.go`, `internal/jsonfile/jsonfile.go`.
- `internal/buildorder` is the domain. It defines the model and imports no other project package.
- Supporting packages depend on the domain, never the reverse: `parser` produces a `buildorder.BuildOrder`, `jsonfile` writes one.
- `internal/extractor` is the use case. It declares the `Fetcher`, `Parser`, and `Writer` interfaces it needs and knows nothing about HTTP, HTML, or files.
- `cmd/<app>/main.go` is the composition root. It constructs the adapters and injects them into the use case.
- `cmd` is the one exception to the folder/file rule because the Go toolchain fixes the file name as `main.go`.

## Dependency rule

Dependencies point inward:

- `cmd` depends on `extractor` and the adapters.
- `extractor` depends on `buildorder` and its own interfaces.
- `parser` and `jsonfile` depend on `buildorder`.
- `pagefetch` depends only on the standard library.
- `buildorder` depends on nothing.

A package may not import another package that would point back toward an adapter.
