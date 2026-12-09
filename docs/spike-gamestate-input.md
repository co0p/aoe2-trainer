# Spike — Read game state without OCR

- Date: 2026-12-09
- Timebox: 1 day
- Status: Option 1 has a first implementation. The game is not available in this environment, so it has not been run against a live match yet.

## Question

Can the trainer replace the `hud.Reader` OCR path with an exact game-state source, and is a mod a better delivery vehicle than the standalone overlay?

The answer must cover wood, food, gold, stone, population, villager split, age, idle villagers, and game time. Resources and population alone are not enough; the hint strip needs the villager split to decide whether the player must act.

## What must be true

- The source returns a `gamestate.State` directly, with no text recognition.
- It updates at least once per second.
- It is usable in the practice modes the trainer targets.
- It does not create a cheating risk in ranked multiplayer.
- It can sit behind the existing `stateReader` seam without changing progression or hint rendering.

The current seam is `func([]byte) (gamestate.State, error)` because the only source is a captured frame. A file or pipe source does not have a frame, so the seam should become `func() (gamestate.State, error)` and the OCR adapter should capture inside it. That is a small change in `cmd/aoe2-trainer`, not a domain change.

## Assumption

The trainer is a macOS application. Age of Empires II: Definitive Edition is a Windows game, so it runs either natively on Windows, through CrossOver/Wine, or in a Windows VM.

That choice changes the bridge, not the game-side API. A native Windows setup can use a named pipe or shared memory directly. A VM needs a relay inside the guest. A CrossOver bottle may expose the game's files directly on the macOS filesystem, which is useful for the file-based option below.

## Option 1 — XS telemetry mod

A custom scenario or random map script includes an `.xs` file. An XS rule runs every second, reads the local player's state, and writes a compact snapshot to the game's `.xsdat` file. The trainer watches that file and parses it.

### What the game already provides

- `xsPlayerAttribute(playerId, resourceId)` returns the amount of a resource for a player.
- `xsGetGameTime()` returns elapsed game time.
- `xsGetPlayerUnitIds(playerId, objectId)` returns unit IDs; the reference example uses `904` for all villagers.
- `xsGetUnitTargetUnitId`, `xsGetUnitTaskCount`, and `xsGetUnitTaskAmount` expose what a villager is doing. Update 153015 renamed `xsGetUnitTargetId` to `xsGetUnitTargetUnitId`.
- `xsCreateFile(append)`, `xsWriteString`, `xsWriteInt`, `xsWriteFloat`, `xsSetFilePosition`, and `xsCloseFile` write a `.xsdat` file.
- XS rules support `minInterval`/`maxInterval`, so a one-second snapshot is a normal rule.

### What the file gives us

Forgotten Empires documents `.xsdat` as a per-player-profile file named after the scenario or random map. It is capped at 1 MB and supports append or overwrite mode. Strings are length-prefixed with an unsigned 32-bit integer; integers are signed 32-bit. That is enough for a framed snapshot such as `sequence, time, wood, food, gold, stone, population, villagers`.

The exact file location is not stable enough to hard-code. A campaign bug report shows the file being created under a mod or campaign folder instead of the player profile. The trainer should discover the file by searching the known game data folders, or the mod should print the path once at start.

### What we would build

- A small training scenario or RMS wrapper that includes the telemetry script.
- An XS rule that computes the snapshot, writes a complete record, and closes or flushes the file.
- A Go reader in `internal/adapters` that finds the `.xsdat`, handles partial writes, and returns a `gamestate.State`.
- A villager classifier that maps each villager's target or task to wood, food, gold, or stone. Trees, farms, gold mines, stone mines, huntables, forage bushes, and fish are the cases to cover.

### What is unknown

- Whether the game flushes the file while the match is running, or only on close.
- Whether `xsSetFilePosition` can overwrite a fixed-size record at offset zero in append mode.
- Whether a macOS process can read the file live when the game runs in CrossOver, and whether a VM needs a shared folder.
- Whether the villager task API is precise enough to reproduce the split the hint strip uses.
- Whether multiplayer custom games stay in sync when one client writes telemetry.

### Verdict

This is the cleanest "mod instead of standalone" option. It needs no DLL injection, no OCR, and no memory offsets, and it keeps the trainer read-only. The cost is that it only works on a scenario or map that ships the script, not in an arbitrary ranked game.

## Option 2 — In-process Lua engine plus IPC

AoE2Control (CONTROL) injects a Lua runtime into the game and exposes the internal state as a documented API. A module reads the state and sends JSON over a Windows named pipe; the trainer connects as a client.

### What the game already provides

- `GetAttribute(PlayerAttribute.WOOD)` and the equivalent food, gold, and stone attributes.
- `GetFact(Fact.POPULATION)`.
- `GetObjectsByClass(UnitClass.VILLAGER)` and `GetObjectStates`, including each villager's `targetId`.
- `IPC.StartServer`, `IPC.Send`, and `IPC.GetMessages`, with JSON helpers.
- A `VillagerOccupation` component listed in the CONTROL limits documentation.
- `GetGameTime`, `GetMapTilesPtr`, and `GetObjectsPtr` for bulk snapshots.

### What we would build

- A Lua module that writes a snapshot every update: resources, population, game time, and villager occupation.
- A Go adapter that connects to `\\.\pipe\...`, reads the envelope, and decodes the payload into `gamestate.State`.
- A Windows-side relay if the trainer stays on macOS: a tiny program inside the game environment forwards the pipe to TCP or to a shared file.

### What is unknown

- The exact shape of `VillagerOccupation` output and whether it matches the trainer's four-resource split.
- Whether a named pipe is reachable from a macOS process when the game runs under CrossOver.
- How stable the CONTROL offsets are across game patches; the launcher already reports `Offset Error` and `Ready - Partially outdated`.
- Whether shipping or recommending a DLL injector is acceptable for this project.

### Verdict

This is the fastest route to exact state in ordinary single-player games. CONTROL's README says multiplayer is disabled; its limits page describes modules running in multiplayer only when cheats are enabled. Either way, it is not usable in ranked multiplayer. It is a closed-source third-party injector, so it is a dependency and a trust decision, not just a library.

## Option 3 — Standalone process-memory reader

A native helper reads the game process with `ReadProcessMemory`, locates the local player's struct, and extracts resources, population, and the villager array. A validator rejects snapshots that contradict known constraints.

### What exists

- Community Cheat Engine tables and offset threads for Age of Empires II: Definitive Edition.
- Tables that expose resources, population, and unit data.
- Reports that recent DE builds mask or encrypt displayed resource values, which would defeat naive value scanning.

### What we would build

- A Windows-side helper that finds the player struct through signature scans or pointer paths.
- A temporal validator: resource changes must be explainable by spending and gathering, population must agree with the unit list, and the villager split must sum to the villager count.
- A transport to the macOS trainer: shared file, TCP, or a named pipe relay.
- A patch-detection path that fails loudly when offsets no longer match.

### What is unknown

- The current struct layout and whether resources are readable at all without decryption.
- Whether the villager list exposes enough information to classify gatherers by resource.
- Whether a macOS host can read a CrossOver/Wine process meaningfully, or whether the helper must run inside the Windows environment.
- How the game's anti-cheat and fair-play enforcement treat a read-only memory reader. The safe assumption is that it is indistinguishable from cheating.

### Verdict

This is the literal "read from memory" option and the highest-risk one. It is patch-fragile, platform-hostile, and has no safe multiplayer story. It should be the last option tried, and only for offline single-player.

## Recommendation

Start with Option 1. It is the only option that is both exact and injection-free, and the `.xsdat` file may be directly readable from a CrossOver bottle. The first experiment is small enough to finish in a day and answers the two questions that decide the rest: does the file update live, and can XS produce a reliable villager split?

If Option 1 cannot flush live or cannot run outside a custom map, move to Option 2 for ordinary single-player practice. Treat Option 3 as a fallback only after both fail.

None of the three is a safe replacement for OCR in ranked multiplayer. The current OCR path should stay as the multiplayer-compatible source.

## Option 1 implementation

The XS side is `mods/xsdata/xsdata.xs`. Copy it to the game's `resources\_common\xs` folder, then load it from a custom scenario's Script Call or add `#includeXS xsdata.xs` to a random map. A random map must live in an enabled local mod. The script overwrites `<scenario or map name>.xsdat` once per second in the player's profile folder, which is the location the Forgotten Empires reference describes. The exact folder is still worth confirming on the first run.

The Go side is `internal/adapters/xsdata`. `Parse` returns the last complete snapshot in the file. It validates a magic value, a version, and a trailing checksum, so a partial write is skipped rather than misread. `cmd/xsdata-dump` prints a file for manual checks:

```sh
go run ./cmd/xsdata-dump path/to/scenario.xsdat
```

The same file drives the overlay trainer:

```sh
go run ./cmd/aoe2-trainer-mod path/to/scenario.xsdat
```

The record is 16 little-endian signed 32-bit integers. Its magic value is
`481851953`, kept below XS's nine-digit integer-literal limit:

```text
magic, version, sequence, gameTime,
wood, food, gold, stone,
woodVillagers, foodVillagers, goldVillagers, stoneVillagers,
totalVillagers, idleVillagers, age, check
```

`gameTime` is in seconds and `age` is `0` Dark, `1` Feudal, `2` Castle, `3` Imperial. `check` is the sum of fields 2 through 14 and is written last. `totalVillagers` is the count the progression tracker uses; the game's full population, including military, is not part of `gamestate.State`.

The script classifies a villager by the class of its target: tree or stump to wood; gold mine to gold; stone mine to stone; farm, forage bush, prey animal, domestic animal, livestock, shore fish, or sea fish to food. A villager with no target is counted as idle. This is the part most likely to need adjustment after the first live run, because a villager walking to a resource, building, or returning a carry may not report the gathering target.

The reader is wired into `cmd/aoe2-trainer-mod`, a second binary that takes the `.xsdat` path and runs the same overlay session with `internal/application/session`. `cmd/aoe2-trainer` keeps the OCR path. The script also chats `xsdata: script loaded` when `main()` runs, `xsdata: writing snapshots` on the first successful write, and an error when `xsCreateFile` fails, so a silent load failure is visible in game.

## Remaining experiment

1. Install `mods/xsdata/xsdata.xs` and load it from a custom scenario or a random map.
2. Run a two-minute single-player match. Locate the `.xsdat` and confirm it changes while the match is running with `go run ./cmd/xsdata-dump path/to/file.xsdat`.
3. Read the file from macOS. If it is inside a CrossOver bottle, confirm the path is visible without a relay. If it is in a VM, copy it through a shared folder and measure the delay.
4. Compare the decoded resources, age, total villagers, idle villagers, and four-way split with the HUD at several moments.
5. If the split is wrong, dump one villager's target and task fields to the file and adjust the class mapping in the XS script.
6. Measure update latency and failure modes over a full Dark Age. Decide whether Option 1 is good enough to replace OCR for practice sessions.

## Decision criteria

- Exactness: does the source produce the same split the hint strip needs, or only resources?
- Latency: can a step change be detected within one second?
- Coverage: does it work in a normal skirmish, or only a custom map?
- Install friction: what does the player have to launch or install?
- Patch stability: what breaks after a game update?
- Multiplayer safety: can it be used without a cheating risk?
- Platform fit: does it bridge cleanly to the macOS trainer?

## Sources

- AoE2Control documentation: https://aoe2control.github.io/
- AoE2Control game facts: https://aoe2control.github.io/facts/
- AoE2Control IPC: https://aoe2control.github.io/ipc-api/
- AoE2Control limits, including single-player restriction: https://aoe2control.github.io/limits/
- AoE2Control repository and injection notice: https://github.com/aoe2control/AoE2Control
- XS function reference, including player attributes and file I/O: https://ugc.aoe2.rocks/general/xs/functions/functions/
- Forgotten Empires XS reference, including `.xsdat` limits: https://www.forgottenempires.net/age-of-empires-ii-definitive-edition/xs-scripting-in-age-of-empires-ii-definitive-edition
- `.xsdat` path bug report: https://forums.ageofempires.com/t/xsdat-file-cannot-be-stored-in-correct-file-as-expected-for-campaigns/204962
- Recorded-game and live-replay background: https://github.com/ustacode/aoe2-apis/blob/main/docs/03-replays-and-ingame-data.md
- Community offsets and memory tables: https://guidedhacking.com/threads/age-of-empires-ii-offsets-and-structs.20807/
