# 0011 — XS telemetry for techs and buildings

- Amends: 0007
- Amended by: 0019, 0020
- Date: 2026-12-10

## Context

ADR 0007 reads villager counts and resources from the XS snapshot. Steps that research a technology or build a building, such as "Research Loom" or "Make a range", have no villager signal, so the tracker skips them. The XS API can report both: `xsGetTechState(techId, playerId)` returns a `cTechState`, where `3` is done, and `xsGetObjectCount(playerId, objectId)` counts the alive objects of one ID.

The step icons already name the technology or building, and `resources/resources.go` maps each icon to its game ID in the file path, for example `technologies/22.png` for Loom and `objects/12.png` for Barracks.

## Decision

Extend the snapshot to version 2. A record keeps the fields of version 1 and adds two groups:

- A tech bitmask, `techBits`. Bit `i` is set when the tech at index `i` of the tracked list is done. The list is fixed, and the XS script and the Go reader use the same order.
- One building count per tracked object ID, in the order of the tracked list.

The tracked techs are the technologies named by build order icons: Horse Collar (14), Loom (22), Feudal Age (101), Castle Age (102), Imperial Age (103), Fletching (199), Bodkin Arrow (200), Bow Saw (203), Double-Bit Axe (202), Bloodlines (435), and Wheelbarrow (213).

The tracked buildings are the building object IDs named by build order icons: Archery Range (10), Barracks (12), Blacksmith (18), Farm (50), Siege Workshop (49), Mill (68), House (70), Town Center (71), Palisade Wall (72), Watch Tower (79), Castle (82), Market (84), Stable (86), Monastery (30), Dock (45), Lumber Camp (562), and Mining Camp (584).

The checksum still covers every field between the version and the checksum, and it is still written last. Version 1 records are rejected, so an old file is never read as a new one.

## Rationale

- The game reports tech state and building counts directly, so the trainer does not infer them from villager targets.
- A bitmask keeps the tech part of the record to one integer.
- Tracking only the IDs in the build orders keeps the record short and the XS work bounded.
- The IDs come from the same mapping the hint uses for its icons, so a step and its signal stay in step.

## Alternatives considered

- Read the building counts by unit class. Rejected: classes group units, such as every house variant, and a build order names one building.
- Store each tech as its own integer. Rejected: eleven integers for a single flag each.
- Read the tech state on the Go side from a larger record. Rejected: the XS script is the only place the game state can be read.

## Consequences

- The record grows from 16 to 33 fields. Version 1 files stop parsing.
- The tracked IDs appear in two places, the XS script and the Go reader. They must change together, and the reader's test checks the order.
- Tech and building state is available to the reader. Advancing the tracker on that state is a separate decision.
- The game IDs have to be confirmed in a live match, since the XS script cannot run in this environment.

## Implementation Status

Verified in a live match (99 seconds into Dark Age skirmish):
- ✓ XS script compiles without errors
- ✓ Version 2 snapshots write correctly
- ✓ Tech state reported: Loom (22) done
- ✓ Building counts accurate: 2 houses, all others zero
- ✓ Villager and resource data present and correct
- ✓ Reader parses v2 format and rejects v1
