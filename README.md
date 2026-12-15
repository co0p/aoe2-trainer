# AoE2 Trainer

A build order practice tool for **Age of Empires II: Definitive Edition**. The trainer displays the next step of a build order in an overlay while you play. It reads your villagers and resources from an in-game telemetry script to know where you are in the build.

**Single-player skirmish only.**

## How It Works

The trainer uses three components:

1. **In-game telemetry script (XS)** — A small script that runs inside the game and writes your villager count, resources, and research progress to a file once per second.

2. **Overlay** — The trainer reads that file and displays a visual guide on top of your game window. The overlay shows:
   - The current build order step
   - Villager distribution (how many on each resource)
   - A green +x beside a resource that needs more villagers
   - The icons of the technologies, buildings and units the step needs
   - Your resources and game time
   - What to do next

3. **Custom map** — The trainer creates a local mod with a copy of the Arabia map that automatically loads the telemetry script. When you start a game on "Arabia (Trainer)", the script starts writing data.

The trainer never modifies the game — it only reads the telemetry file and displays information on your screen.

## Quick Start

### What you need

- Age of Empires II: Definitive Edition
- macOS, Linux, or Windows

### Installation (2 steps)

1. **Download the binary** from [Releases](https://github.com/co0p/aoe2-trainer/releases)
   - Choose the `.tar.gz` (macOS/Linux) or `.zip` (Windows) for your system
   - Extract the archive and move `aoe2-trainer` to a convenient location (e.g., `/usr/local/bin/` or `~/bin/`)
   - Make it executable: `chmod +x ./aoe2-trainer`

2. **Install the mod**

   ```sh
   aoe2-trainer install
   ```

   The trainer finds your game and profile automatically. If it fails, see [platforms.md](https://github.com/co0p/aoe2-trainer/blob/main/docs/platforms.md) for manual paths:

   ```sh
   aoe2-trainer install -game /path/to/game -user /path/to/profile
   ```

3. **Enable the mod in the game**
   - Launch Age of Empires II
   - Go to **Mods → My Mods**
   - Enable **Trainer Telemetry**
   - Restart the game

### How to use

1. **Start a practice game**
   - Single Player → Skirmish
   - Game: Random Map
   - Map Style: Custom
   - Location: Arabia (Trainer)

2. **Wait for the telemetry to start**
   - Look at the in-game chat for two messages:
     - `xsdata: script loaded`
     - `xsdata: writing snapshots`

3. **Start the trainer in a terminal**

   The easiest way is to copy the path from the game folder:

   ```sh
   ./aoe2-trainer train "/path/to/Arabia (Trainer).xsdat"
   ```

   Or simply pass the path (backward compatible):

   ```sh
   ./aoe2-trainer "/path/to/Arabia (Trainer).xsdat"
   ```

   On macOS, the path is typically:
   ```
   ~/Library/Application Support/Feral Interactive/Age Of Empires II/VFS/User/Games/Age of Empires 2 DE/<steam-id>/profile/Arabia (Trainer).xsdat
   ```

4. **Pick a build order**

   The trainer shows a numbered list. Enter the number to select one.

   ![Build order selection menu](docs/readme-selection.png)

5. **Watch the overlay**

   Once you start building, the overlay displays each step:

   ![Example build step showing distribution and resources](docs/readme-resources.png)

   It shows:
   - **Distribution panel** (left): villager allocation across resources, with a green +x for each resource that needs more villagers
   - **Step icon**: visual cue for the current action
   - **Signal icons**: the technologies, buildings and units the step needs, such as a Knight or a Town Center
   - **Step text**: what to do next
   - **Resources and time**: current game state

   A sound plays when a step is done. A different sound plays when the build order is complete.

6. **Stop the trainer**
   - Press **Ctrl+C** in the terminal

   The overlay disappears and the game continues normally. When the build order is complete, the trainer closes by itself 30 seconds later. The game keeps running.

## Features

- **39 embedded build orders** from professional players and community strategies
- **Live villager tracking** via XS telemetry script
- **Step signals**: steps advance when the game reports the buildings, technologies and units they name
- **Sound cues** for each finished step and for the completed build order
- **Multi-platform builds**: macOS, Linux, and Windows; the overlay runs on macOS
- **No game modifications**: the trainer reads game state without changing it
- **Single binary**: no dependencies or external files after installation

## Troubleshooting

### Overlay not showing?

1. Verify the telemetry script is running:
   ```sh
   ./aoe2-trainer dump "/path/to/Arabia (Trainer).xsdat"
   ```
   This should print the current game state. If it fails, the mod isn't installed correctly.

2. Check that the mod is enabled in **Mods → My Mods** and the game was restarted.

### Auto-install failed?

Provide paths manually:

```sh
aoe2-trainer install -game /path/to/game -user /path/to/profile
```

See [platforms.md](https://github.com/co0p/aoe2-trainer/blob/main/docs/platforms.md) for platform-specific paths (macOS, Windows, Linux).

### Stuck on a step?

- A step that names a building, technology or unit (such as "Build a Stable" or "make the first Knights") advances once the game reports it.
- A step with only a villager target advances when you reach that number of villagers.
- A step with neither advances after 30 seconds.

## Status

**Tested and actively used on macOS.**

Linux and Windows builds are available but have not been tested in live gameplay.

## Limits

- **Single-player skirmish only** — multiplayer and campaign are not supported
- **Villagers in transit** — villagers walking, building, or carrying resources may not count toward resource assignments
- **Villager cap** — the trainer tracks up to 100 villagers per resource

## Learn More

- **Platform paths**: See [platforms.md](https://github.com/co0p/aoe2-trainer/blob/main/docs/platforms.md) for macOS, Linux, and Windows folder locations
- **How the telemetry works**: See [0007-xs-telemetry.md](https://github.com/co0p/aoe2-trainer/blob/main/docs/adr/0007-xs-telemetry.md)
- **Architecture and design**: See [architecture.md](https://github.com/co0p/aoe2-trainer/blob/main/docs/architecture.md)
- **All documentation**: Visit the [docs](https://github.com/co0p/aoe2-trainer/tree/main/docs) folder on GitHub

---

## Development

This section is for contributors who want to understand the code or add features.

### Setup

Install Go 1.26 or later, then:

```sh
git clone https://github.com/co0p/aoe2-trainer.git
cd aoe2-trainer
make build
```

### Commands

```sh
make build              # Compile every app to bin/
make build-cross        # Build the release apps for darwin and windows into dist/
make extract-build-orders  # Re-extract all build orders from their source pages
make test               # Run unit tests on this platform
make test-cross         # Check the build for the other platforms
go vet ./...            # Check for suspicious constructs
make lint-xs            # Validate XS telemetry scripts
make release VERSION=<version>  # Create a release tag and push (CI builds binaries)
```

### Project Structure

- **cmd/** — Command-line apps
  - `aoe2-trainer/` — Main app with subcommands: train, install, dump
  - `build-order-extract/` — Fetches build orders from AoEbuddy pages
  - `xs-lint/` — Validates XS scripts

- **internal/** — Packages that implement the trainer
  - `adapters/` — Platform-specific code (game paths, overlay, telemetry)
  - `application/` — Use cases (installation, game session, build order selection)
  - `domain/` — Core business logic (build orders, game state, step tracking)

- **resources/** — Embedded data
  - `*.json` — 39 build order files from professional players
  - `icons/` — Step icons (PNG)
  - `xs/` — XS telemetry script

- **docs/** — Architecture and decision records

### Key Decisions

- **Embedded assets**: Build orders and icons are compiled into the binary (no external files)
- **XS telemetry**: Game state is read via an in-game XS script, not OCR or memory reading
- **Single-player only**: The XS script uses local player APIs that don't work in multiplayer
- **Go**: Cross-platform compilation with minimal dependencies

See [docs/adr/](docs/adr/) for detailed design decisions.

### Testing

The project is test-first. Before implementing a feature, write a test that describes the expected behavior:

**Unit tests** (run on every commit):

```sh
go test ./... -v     # Run tests with verbose output
go test ./... -count=1  # Run tests without caching (useful during development)
```

Tests are in `*_test.go` files next to the packages they test.

**Integration tests** (require the game to be installed):

```sh
# Compile without running (useful for CI/CD syntax checking)
go test -tags integration -run '^$' ./...

# Compile and run (requires Age of Empires II installed)
go test -tags integration ./...
```

See [docs/testing.md](docs/testing.md) for details on running and writing integration tests.

### Adding Build Orders

To add a build order from [AoEbuddy](https://aoebuddy.com):

```sh
go run ./cmd/build-order-extract <aoebuddy-url>
```

This downloads the build order and writes it to `resources/`. Rebuild to include it in the next release.

### Release Process

Releases are automated via GitHub Actions:

1. Update any dependencies: `go get -u ./...`
2. Run all tests: `go test ./...`
3. Create a release tag and push: `make release VERSION=<version>`
4. GitHub Actions builds for all platforms and publishes artifacts

See [docs/adr/0013-build-process-and-distribution.md](docs/adr/0013-build-process-and-distribution.md) for details.

### Troubleshooting the Build

- **XS script validation fails**: Run `./bin/xs-lint resources/xs/xsdata.xs` to see the error
- **Tests fail**: Try `go test ./... -count=1` to disable caching
- **Go version mismatch**: Check `go.mod`; install the matching version from golang.org

### Questions or Issues?

- Check [docs/](docs/) for architecture and design decisions
- Look at [docs/adr/](docs/adr/) for specific features (ADRs explain the why, not just the how)
- Open an issue on GitHub to report bugs or propose features
