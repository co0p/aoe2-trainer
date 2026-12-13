# Architecture

The trainer is a coach. It observes the game state and displays the next play (build order step), without controlling the player or the game.

## System Layers

The architecture follows domain-driven design with three layers:

### CLI Layer
- **train, install, dump commands** — Parse arguments and route to use cases

### Application Layer (Use Cases)
- **train use case** (`session.Run`) — Runs a build order training session with real-time overlay
- **install use case** (`install.InstallMod`) — Installs the telemetry mod into the game
- **dump use case** (`dump.DumpSnapshot`) — Prints the latest game state snapshot to stdout

### Domain Layer
- **Build Order** — Immutable playbook defining steps, triggers, and progression
- **Progression** — Scorer that tracks which step is current based on game state
- **Game State** — Read model of the live game (resources, villagers, age, techs, buildings, military units)
- **Signal Catalog** — The technologies, buildings and units the telemetry reports, and the signals a step can wait for

### Adapter Layer
- **Window Geometry** — Detects the game window dimensions using platform-specific APIs (ScreenCaptureKit on macOS, X11 on Linux, Windows API on Windows)
- **XS Telemetry Reader** — Reads and parses XS telemetry snapshots from `.xsdat` files
- **Hint Renderer** — Draws the current step and next moves as a PNG image
- **Install Helper** — Sets up mod structure and embeds the telemetry script
- **Parser** — Loads and validates build order definitions from JSON, and extracts each step's signals from its text
- **Sound Player** — Plays the step and build order completion sounds with `afplay`
- **Overlay API** — macOS overlay window management

### External Systems
- **Age of Empires II** — The running game (read-only)
- **Telemetry File** — Live game state snapshots written by the XS mod (`.xsdat`)
- **Game Install** — Game resources (stock maps, data files)
- **User Profile** — Directory where the mod is installed

### Embedded Resources
- **Build Orders** — 39 JSON definitions from AoEbuddy
- **Step Icons** — 23 PNG images for step visualization (2 missing: Dock, Fortified Church; see `fixme.md`)
- **XS Telemetry Script** — Script executed by the game mod

## Data Flow

### Training Session

```
User runs: aoe2-trainer train <file>
  ↓
CLI routes to train use case
  ↓
Use case:
  1. Loads build orders from embedded JSON
  2. Waits for telemetry file to appear
  3. Detects game window dimensions
  4. Opens overlay window
  ↓
Main loop (runs until cancelled or build order complete):
  1. XS reader reads latest snapshot from telemetry file
  2. Game state is parsed (resources, villagers, age, techs, buildings)
  3. Progression tracks current step based on state
  4. Hint renderer draws current step + next moves
  5. Overlay displays the hint image
  ↓
Exit: build order complete or user cancels (Ctrl+C)
```

### Installation

```
User runs: aoe2-trainer install
  ↓
CLI routes to install use case
  ↓
Use case:
  1. Detects game install and profile paths (auto-detect or -flags)
  2. Reads telemetry XS script from embedded resources
  3. Creates mod structure in profile/mods/local/Trainer Telemetry
  4. Wraps stock Arabia.rms with #includeXS directive
  ↓
Result: Trainer Telemetry mod appears in-game, ready to use
```

### Dumping State

```
User runs: aoe2-trainer dump <file>
  ↓
CLI routes to dump use case
  ↓
Use case:
  1. Reads latest snapshot from telemetry file
  2. Formats and prints: sequence, game time, age, resources, villagers, techs, buildings
  ↓
Output to stdout
```

## Component Diagram

```mermaid
graph TB
    subgraph CLI["CLI Layer"]
        TrainCmd["train command"]
        InstallCmd["install command"]
        DumpCmd["dump command"]
    end

    subgraph UseCase["Application Layer (Use Cases)"]
        TrainUC["train use case<br/>(session.Run)"]
        InstallUC["install use case<br/>(install.InstallMod)"]
        DumpUC["dump use case<br/>(dump.DumpSnapshot)"]
    end

    subgraph Domain["Domain Layer"]
        BO["Build Order<br/>(playbook)"]
        Prog["Progression<br/>(scorer)"]
        GS["Game State<br/>(read model)"]
    end

    subgraph Adapter["Adapter Layer"]
        SC["Screen Capture<br/>(macOS)"]
        XS["XS Reader<br/>(telemetry)"]
        Hint["Hint Renderer<br/>(overlay)"]
        Install["Install Helper<br/>(mod setup)"]
        Parse["Parser<br/>(build orders)"]
        Overlay["Overlay API<br/>(macOS)"]
    end

    subgraph External["External Systems"]
        Game["Age of Empires II<br/>(running game)"]
        Telemetry["Telemetry File<br/>(.xsdat)"]
        GameData["Game Install<br/>(resources)"]
        Profile["User Profile<br/>(mod folder)"]
    end

    subgraph Embedded["Embedded Resources"]
        BO_JSON["Build Orders<br/>(39 JSON files)"]
        Icons["Step Icons<br/>(23 images)"]
        XS_Script["XS Script<br/>(telemetry)"]
    end

    %% CLI to Use Cases
    TrainCmd -->|calls| TrainUC
    InstallCmd -->|calls| InstallUC
    DumpCmd -->|calls| DumpUC

    %% Use Cases to Domain
    TrainUC -->|reads| BO
    TrainUC -->|updates| Prog
    TrainUC -->|reads| GS

    %% Use Cases to Adapters
    TrainUC -->|uses| SC
    TrainUC -->|uses| XS
    TrainUC -->|uses| Hint
    InstallUC -->|uses| Install
    DumpUC -->|uses| XS

    %% Domain relationships
    Prog -->|compares| BO
    Prog -->|matches| GS

    %% Adapters to External
    SC -->|queries| Game
    XS -->|reads| Telemetry
    Install -->|reads| GameData
    Install -->|writes| Profile
    Hint -->|uses| Overlay
    Overlay -->|draws on| Game

    %% Adapters to Embedded
    Hint -->|uses| Icons
    Parse -->|loads| BO_JSON
    Install -->|embeds| XS_Script

    %% Adapters that parse
    Parse -->|produces| BO
    XS -->|produces| GS

    style CLI fill:#f9f,stroke:#333,stroke-width:2px
    style UseCase fill:#bbf,stroke:#333,stroke-width:2px
    style Domain fill:#bfb,stroke:#333,stroke-width:2px
    style Adapter fill:#fbb,stroke:#333,stroke-width:2px
    style External fill:#ddd,stroke:#333,stroke-width:2px
    style Embedded fill:#ffb,stroke:#333,stroke-width:2px
```

## Key Principles

1. **Layered separation** — Domain logic is independent of adapters
2. **Immutable playbook** — Build order doesn't change during the session
3. **Read-only observation** — Trainer observes the game but never controls it
4. **Embedded self-contained** — No external build order files or resources needed after installation
5. **Platform-specific adapters** — Window geometry detection (ScreenCaptureKit on macOS, X11 on Linux, Windows API on Windows) and overlay rendering (macOS only)

## References

- [ADR 0006](adr/0006-package-structure.md) — Package structure (domain, application, adapters)
- [ADR 0007](adr/0007-xs-telemetry.md) — XS telemetry approach
- [ADR 0008](adr/0008-embedded-resources.md) — Embedded resources strategy
- [ADR 0013](adr/0013-build-process-and-distribution.md) — Build and release process
- [ADR 0015](adr/0015-use-cases-and-cli-targets.md) — Use cases in separate packages
- [docs/coding.md](coding.md) — System metaphor: "The coach, the playbook, and the overlay"
