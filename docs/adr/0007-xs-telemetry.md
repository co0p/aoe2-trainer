# 0007 — XS telemetry for the game state

- Supersedes: 0003
- Amended by: 0011
- Date: 2026-12-09

## Context

The trainer needs the resource stockpiles, villager split, total and idle villagers, age, and game time. ADR 0003 reads these from screen captures with OCR. That needs a calibrated HUD layout, several OCR calls per frame, and still misses small counters without prefix tricks.

The spike in `docs/spike-gamestate-input.md` compared three sources. The in-game XS scripting language can read player and unit state directly and write files. Age of Empires II: Definitive Edition loads XS from local mods, so a practice map can carry the script without patching the game.

## Decision

Read the game state from a telemetry file that an XS rule writes once per second.

- `resources/xs/xsdata.xs` is an XS rule. It runs every second for the local player in single-player and writes one snapshot to `<map>.xsdat` in the player's profile folder.
- A snapshot is 16 little-endian signed 32-bit integers: magic, version, sequence, game time, four resources, four villager counts by target class, total villagers, idle villagers, age, and a checksum written last.
- The file is overwritten each tick with `xsCreateFile(false)`, so it stays small and never holds a partial record in the middle.
- `internal/adapters/xsdata` returns the last complete, valid snapshot. A partial or corrupt record is skipped.
- `cmd/aoe2-trainer` takes the `.xsdat` path, selects a build order, waits until the file holds a readable snapshot, and runs the overlay. Ctrl+C stops it. The OCR code and the `-mod` binary are removed.
- The practice map is `Arabia (Trainer)`, a random map script shipped in a local mod, `Trainer Telemetry`. It includes `xsdata.xs`.

The XS script has these constraints, found while building it:

- Integer literals take at most nine digits. The magic value is therefore `481851953`.
- A function that returns a value must put the value in parentheses: `return (player);`.
- Built-in names must match the game's current function list. `xsGetUnitTargetUnitId` replaced `xsGetUnitTargetId` in update 153015.
- The script chats `xsdata: script loaded`, `xsdata: writing snapshots`, and an error when the file cannot be created. These messages are the only in-game feedback.

## Rationale

- The values come from the game, so the trainer does not need to read pixels.
- One file write per second matches the one-second update the trainer needs.
- The checksum and "last complete record" rule let the reader sample a file that the game is writing.
- The XS side and the Go side share one fixed record layout, so a fixture file tests the reader without the game.
- The trainer and the game communicate through a file in the profile folder, so no injection, memory access, or network is involved.

## Alternatives considered

- Keep OCR (ADR 0003). Rejected: it needs per-field calibration, several OCR calls per frame, and prefix tricks for small counters.
- Read game memory or inject code (community offsets, AoE2Control). Rejected: it risks cheating flags and breaks on each patch. The spike also treats it as out of scope for multiplayer.
- Parse recorded games. Rejected: the file is written after a match, so it does not support live practice.
- Use a standalone overlay that reads the game window only. Rejected for the state source: it still needs OCR.

## Consequences

- Telemetry works only in single-player. The script calls `xsUnsyncGetLocalPlayerId` and writes one local player's state. Multiplayer is not supported, since OCR has been removed.
- The player must enable the `Trainer Telemetry` local mod in the in-game Mod Center, restart the game, and choose **Map Style: Custom** → `Arabia (Trainer)`. The map does not appear under Standard.
- Villager classes come from the target of each villager. Villagers that are walking, building, or returning a load may not count toward any class, so the split needs checking in live play.
- `Total` is the total villager count, not full population.
- The `.xsdat` file lives in the profile folder. Its path depends on the Feral install and the Steam profile ID, so the trainer takes the path as an argument.
- Game patches can rename XS functions or change the rules for scripts. The script's chat messages are the first check after a patch.
