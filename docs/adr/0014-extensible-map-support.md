# 0014 — Extensible map support

- Date: 2026-12-11

## Context

Currently, the installer creates a `Trainer Telemetry` mod with a custom Arabia map. Users who want to practice on different maps (Black Forest, Islands, etc.) cannot do so with the trainer without manually editing the mod.

The trainer architecture should support applying the telemetry mod to any map without modifying the installer or requiring manual work. This enables users to practice build orders on the maps they prefer.

## Decision

Introduce a new CLI target `aoe2-trainer prepare-map <map-name>` that:

1. Accepts a map name as input (e.g., `arabia`, `black-forest`, `nomad`)
2. Reads the stock map from the game install
3. Wraps it with the XS telemetry script via `#includeXS`
4. Writes the result to the `Trainer Telemetry` mod under a custom folder

The mod structure becomes:
```
Trainer Telemetry/
├── info.json
└── resources/
    └── _common/
        └── random-map-scripts/
            ├── Arabia (Trainer).rms           # Original custom map
            ├── Black Forest (Trainer).rms     # New custom map
            └── Nomad (Trainer).rms            # New custom map
```

The `install` command creates the initial Arabia map. Users can then run:

```sh
aoe2-trainer prepare-map black-forest
aoe2-trainer prepare-map nomad
```

The mod automatically shows all custom maps in the game's map selection.

## Rationale

- **User-driven**: Users install the mod once and can prepare maps on demand
- **Non-destructive**: Each `prepare-map` call adds a new map without affecting existing ones
- **Discoverable**: Maps appear in the game's UI, so users don't need to remember names
- **Minimal code**: Reuses the same telemetry wrapping logic as `install`
- **Extensible**: New maps can be added without rebuilding the application

## Alternatives considered

- **Extended installer**: Ask users which maps during install. Rejected: too many choices upfront.
- **Config file**: Store map preferences in a config. Rejected: added complexity; CLI is simpler.
- **Batch command**: `aoe2-trainer prepare-maps arabia black-forest nomad`. Rejected: easier to do one at a time.

## Consequences

- The CLI gains a new subcommand with its own flag handling
- Map names must match the game's internal names (Arabia, Black Forest, etc.)
- The installer's responsibilities remain focused: just set up the mod initially
- Users must know map names; a `list-maps` command could help in the future

## Implementation Status

- [ ] Design the `prepare-map` CLI interface
- [ ] Extract map wrapping logic into a reusable function
- [ ] Implement `aoe2-trainer prepare-map <map-name>`
- [ ] Test on each platform (macOS, Linux, Windows)
- [ ] Document map names and how to discover them
