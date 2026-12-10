# AoE2 Trainer

Build order practice for **Age of Empires II: Definitive Edition**. The trainer reads your villagers and resources from an in-game XS telemetry script and shows the next step of a build order in an overlay on top of the game.

Single-player skirmish only.

## Requirements

- macOS
- Go 1.26 or later
- Age of Empires II: Definitive Edition
- Screen Recording permission for your terminal (the overlay places itself on the game window)

## Setup

1. Build the apps:

   ```sh
   make build
   ```

2. Install the telemetry script and the practice map:

   ```sh
   ./bin/install
   ```

   The installer finds the game and your Steam profile, copies the script into your profile's XS folder, and creates the `Trainer Telemetry` local mod from your installed Arabia map.

3. In the game, open **Mods → My Mods**, enable **Trainer Telemetry**, and restart the game.

## Run

1. Start a **Single Player → Skirmish** game with **Game: Random Map**, **Map Style: Custom**, and **Location: Arabia (Trainer)**.
2. Check the in-game chat. You should see `xsdata: script loaded`, then `xsdata: writing snapshots`.
3. In a terminal, start the trainer with the snapshot file:

   ```sh
   ./bin/aoe2-trainer "$HOME/Library/Application Support/Feral Interactive/Age Of Empires II/VFS/User/Games/Age of Empires 2 DE/<steam id>/profile/Arabia (Trainer).xsdat"
   ```

4. Pick a build order. The overlay appears once the game has written data.
5. Press **Ctrl+C** in the terminal to stop.

The build orders are embedded in the binary. Each entry shows its author, and a ★ marks a signature strategy. To add a build order from aoebuddy, run `./bin/build-order-extract <url>` and rebuild.

## Limits

- Single-player skirmish only. The telemetry script does not run in multiplayer.
- A villager that is walking, building, or carrying resources may not count toward its resource's split.

## Telemetry Verification

The XS telemetry system is verified to work in live game matches. The script writes version 2 snapshots containing:
- Villager counts by resource
- Tech research state (11 tracked technologies)
- Building counts (17 tracked building types)
- Resources and game time

Example output at 99 seconds into a skirmish:
```
$ ./bin/xsdata-dump "/path/to/Arabia (Trainer).xsdat"
sequence: 98
game time: 99s
age: Dark Age
villagers: total=5 (food=5)
researched: [22]  # Loom
building 70: 2    # Houses
```

## Development

```sh
go test ./...
go vet ./...
make lint-xs       # Validate XS scripts
```

Architecture, coding rules, and decision records are in `docs/`.
