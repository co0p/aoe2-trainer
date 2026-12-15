# Architecture

The trainer is a coach. It observes the game state and displays the next play (build order step), without controlling the player or the game.

## System Layers

The architecture follows domain-driven design with three layers:

### CLI Layer
- **train, install, dump commands** — Parse arguments and route to use cases

### Application Layer (Use Cases)
- **train use case** — Runs a build order training session with the live overlay
- **install use case** — Installs the telemetry mod into the game
- **dump use case** — Prints the latest game state snapshot

### Domain Layer
- **Build Order** — Immutable playbook defining steps, triggers, and progression
- **Progression** — Scorer that tracks which step is current based on game state
- **Game State** — Read model of the live game (resources, villagers, age, techs, buildings, military units)
- **Signal Catalog** — The technologies, buildings and units the telemetry reports, and the signals a step can wait for

### Adapter Layer
- **Window Geometry** — Detects the game window size on each platform
- **XS Telemetry Reader** — Reads and parses telemetry snapshots from `.xsdat` files
- **Hint Renderer** — Draws the current step and next moves
- **Install Helper** — Sets up the mod and embeds the telemetry script
- **Parser** — Loads build orders and extracts each step's signals
- **Sound Player** — Plays the step and completion cues
- **Overlay API** — Manages the macOS overlay window

### External Systems
- **Age of Empires II** — The running game (read-only)
- **Telemetry File** — Live game state snapshots written by the XS mod (`.xsdat`)
- **Game Install** — Game resources (stock maps, data files)
- **User Profile** — Directory where the mod is installed

### Embedded Resources
- **Build Orders** — Build order definitions from AoEbuddy
- **Step Icons** — PNG images for step visualization; gaps are tracked in `fixme.md`
- **XS Telemetry Script** — Script executed by the game mod

## Data Flow

The train use case loads the build orders, waits for the telemetry file, opens
the overlay, and follows the game state until the build order completes or the
user cancels. The install use case finds the game and profile, writes the
telemetry script and mod, and wraps the stock map. The dump use case reads the
latest snapshot and prints it.

The code is the source of truth for the order of calls within each use case.

## Component Diagram

```mermaid
graph TB
    subgraph CLI["CLI Layer"]
        TrainCmd["train command"]
        InstallCmd["install command"]
        DumpCmd["dump command"]
    end

    subgraph UseCase["Application Layer (Use Cases)"]
        TrainUC["train use case"]
        InstallUC["install use case"]
        DumpUC["dump use case"]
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
        BO_JSON["Build Orders<br/>(JSON)"]
        Icons["Step Icons<br/>(PNG)"]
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
5. **Platform-specific adapters** — Window geometry has per-platform implementations; the overlay is macOS-only

## References

- [ADR 0006](adr/0006-package-structure.md) — Package structure (domain, application, adapters)
- [ADR 0007](adr/0007-xs-telemetry.md) — XS telemetry approach
- [ADR 0008](adr/0008-embedded-resources.md) — Embedded resources strategy
- [ADR 0013](adr/0013-build-process-and-distribution.md) — Build and release process
- [ADR 0015](adr/0015-use-cases-and-cli-targets.md) — Use cases in separate packages
- [docs/coding.md](coding.md) — System metaphor: "The coach, the playbook, and the overlay"
