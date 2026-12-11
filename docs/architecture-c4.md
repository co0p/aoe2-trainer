# Architecture - C4 Component Diagram

The trainer architecture consists of three layers: Domain (business logic), Application (use cases), and Adapters (external interactions).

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

## Layer Descriptions

### CLI Layer
- **train, install, dump commands** — Parse command-line arguments and route to use cases

### Application Layer (Use Cases)
- **train use case** — Runs a build order training session with real-time overlay
- **install use case** — Installs the telemetry mod into the game
- **dump use case** — Prints the latest game state snapshot to stdout

### Domain Layer
- **Build Order** — Immutable playbook defining steps, triggers, and progression
- **Progression** — Tracks which step is current based on game state
- **Game State** — Read model of the live game (resources, villagers, age, techs, buildings)

### Adapter Layer
- **Screen Capture** — Finds the game window on macOS using ScreenCaptureKit
- **XS Reader** — Reads and parses XS telemetry snapshots from .xsdat files
- **Hint Renderer** — Draws the current step hint as a PNG image
- **Install Helper** — Sets up mod structure and embeds scripts
- **Parser** — Loads build orders from JSON files
- **Overlay API** — macOS overlay window management

### External Systems
- **Age of Empires II** — The running game (read-only)
- **Telemetry File** — Live game state snapshots written by XS script
- **Game Install** — Game resources (stock maps, etc.)
- **User Profile** — Where the mod is installed

### Embedded Resources
- **Build Orders** — 39 JSON definitions from AoEbuddy
- **Step Icons** — 23 PNG images for step visualization
- **XS Script** — Telemetry script embedded in the application

## Data Flow (Training Session)

1. **User runs** `aoe2-trainer train <file>`
2. **CLI** routes to train use case
3. **Use case**:
   - Loads build orders from embedded JSON
   - Waits for telemetry file to appear
   - Finds game window via screen capture
   - Opens overlay
4. **Loop**:
   - XS reader reads latest snapshot from telemetry file
   - Game state is parsed (resources, villagers, age, techs, buildings)
   - Progression tracks current step based on state
   - Hint renderer draws current step + next moves
   - Overlay displays the hint image
5. **Exit** when user cancels or build order completes

## Data Flow (Installation)

1. **User runs** `aoe2-trainer install`
2. **CLI** routes to install use case
3. **Use case**:
   - Detects game install and profile paths
   - Embeds telemetry XS script from resources
   - Creates mod structure in profile
   - Wraps stock Arabia.rms with #includeXS directive
4. **Result** — Trainer Telemetry mod appears in-game

## ADR References

- [ADR 0006](0006-package-structure.md) — Package structure (domain, application, adapters)
- [ADR 0007](0007-xs-telemetry.md) — XS telemetry approach
- [ADR 0008](0008-embedded-resources.md) — Embedded resources strategy
- [ADR 0013](0013-build-process-and-distribution.md) — Build and release process
- [ADR 0015](0015-use-cases-and-cli-targets.md) — Use cases in separate packages
