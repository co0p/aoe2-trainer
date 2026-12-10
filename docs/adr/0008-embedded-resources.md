# 0008 — Embedded resources

- Amended by: 0009
- Date: 2026-12-09

## Context

The binaries need image and script assets at run time: the hint icons, the king portrait, and the telemetry script that the installer copies into the game. These were spread across three places: `resources/icons`, `internal/adapters/hint`, and `mods/xsdata`. Each asset was embedded by the package next to it, so a file moved in one place broke a `go:embed` in another, and nothing showed which assets a binary depends on.

Loading assets from paths relative to the working directory is worse. The binary fails when it runs from another folder.

## Decision

Keep every embedded asset under `resources/`:

- `resources/icons/` holds the step icons and the king portrait.
- `resources/xs/` holds the telemetry script, `xsdata.xs`.

The `resources` package (`resources/resources.go`) embeds both folders with `//go:embed` and exports one read-only `embed.FS` named `Files`. It also owns the names of the assets: `StepIcons` maps each icon name used in build orders to its file, and the constants `KingPortrait` and `TelemetryScript` name the other two. Adapters and commands read assets from `resources.Files` through these names. They do not hold asset paths of their own, and they do not open asset files from the working directory.

Build orders stay as JSON files in `resources/`, read from disk with `jsonfile.LoadDir`. Users add their own build orders at run time, so they are not embedded. ADR 0009 amends this: build orders are now embedded.

Every asset path used by code has a test: `resources` checks that the script and portrait are embedded, and the hint package checks that every icon a build order names is embedded.

## Rationale

- One folder shows every asset a binary carries.
- `embed.FS` makes the binary independent of the working directory, so it runs from any folder.
- A missing asset fails a test, not a user's first run.
- The `resources` package has no imports, so every package can depend on it without a cycle.

## Alternatives considered

- Embed each asset next to the package that uses it. Rejected: assets end up scattered, and no single place shows what the binary needs.
- Read assets from the working directory. Rejected: the binary breaks when run from another folder.
- Embed the build orders too. Rejected: users add build orders at run time, so they must stay on disk.

## Consequences

- The binaries are larger by the size of the embedded assets, about 8 MB of icons.
- Changing an asset needs a rebuild.
- The `mods/` folder is gone. The telemetry script lives in `resources/xs/`.
- `resources/resources.go` replaces the `Icons` variable with `Files`.
