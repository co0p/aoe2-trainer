# Releases

## 0.2.0

- Overlay shows how many more villagers each resource needs, as a green +x
- Overlay shows the icons of the technologies, buildings and units a step needs
- Steps advance when the game reports what they ask for, such as Feudal Age, a Stable or Knights, instead of on timers alone
- Plays a sound when a step is done and a different sound when the build order is complete
- Trainer closes 30 seconds after the build order is complete
- Fixed steps being skipped when villagers reached the highest villager target
- Telemetry counts military units and reports its record version, shown in the terminal and the game chat
- Build orders include the signals each step waits for; `make extract-build-orders` re-extracts them
- `make build` builds every app, including `build-order-extract`

## 0.1.0

- Reorganized application layer with use cases in their own packages
- Added ADR consistency check and C4 architecture diagram
- Merged architecture files into single architecture.md
- Implemented build order fetching and parsing
- Added unified command interface
- Initial setup and working demo
