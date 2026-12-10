# 0009 — Embedded build orders

- Amends: 0008
- Date: 2026-12-10

## Context

ADR 0008 embedded the icons and the telemetry script, and kept build orders on disk so users could add their own. The trainer's selection list shows only a name, so a user cannot tell a standard build order from a signature strategy, who wrote it, or where it came from.

The downloaded build orders are the set the trainer is meant to offer. Users do not add build orders of their own.

## Decision

Embed the build order JSON files in the binary.

- `resources/resources.go` embeds `*.json` alongside `icons` and `xs`, so `resources.Files` holds the build orders.
- `jsonfile.LoadFS` reads build orders from any `fs.FS`. The trainer loads them from `resources.Files`, not from the working directory.
- `build-order-extract` still writes JSON into `resources/`. Adding a build order means running it and rebuilding.
- The build order model has a `signature` flag. The parser sets it from the page's strategy label, `data-kind="specialized"` for a signature strategy.
- The selection list shows a ★ before a signature strategy and the author after each name. The chosen build order's `sourceUrl` is printed.

## Rationale

- The binary has every build order it offers, so it runs from any folder.
- The selection list carries the information needed to choose: strategy kind, author, and where to read more.
- The loader reads from `fs.FS`, so the same code reads the embedded files in production and fixtures in tests.

## Alternatives considered

- Keep build orders on disk, as ADR 0008 did. Rejected: the binary would still depend on the working directory, and users cannot add build orders anyway.
- Store the strategy kind as text, such as `"standard"` or `"signature"`. Rejected: a flag is enough for the list, and the page's wording may change.

## Consequences

- Build orders change only when the binary is rebuilt.
- The JSON files count toward the binary size. They are small compared with the icons.
- ADR 0008's decision that build orders stay on disk no longer holds. The rest of ADR 0008 still applies.
- The selection list shows no play duration. The aoebuddy pages do not give a game length, so the list relies on the strategy kind, author, and source.
