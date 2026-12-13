# 0019 — XS telemetry for military units

- Amends: 0011
- Date: 2026-12-13

## Context

ADR 0011 reads techs and buildings from the XS snapshot. Build order steps also ask for units, such as "make the first Knights" in step 19 of `02-1-stable-scouts`. The snapshot cannot show whether a unit exists, so a step that waits for a unit has no signal and the tracker can only move it on a timer.

Villagers are already counted by class. Buildings are counted by object ID with `xsGetObjectCount(playerId, objectId)`. Military units are named by their object IDs in the step icons, for example Knight (38) and Scout Cavalry (448), so they can follow the building approach.

## Decision

Extend the snapshot to version 3. A record keeps the fields of version 2 and adds one count per tracked military unit after the building counts.

The tracked units are the military unit object IDs named by build order icons: Archer (4), Cavalry Archer (39), Crossbowman (24), Hand Cannoneer (5), Battering Ram (35), Knight (38), Man-at-Arms (75), Militia (74), Scorpion (279), Scout Cavalry (448), Skirmisher (7), Spearman (93), and Organ Gun (1001).

Each count is the number of alive units of that ID for the local player. Monk, Fishing Ship and the animals are not tracked.

The checksum still covers every field between the version and the checksum, and it is still written last. Version 2 records are rejected, so an old file is never read as a new one.

## Rationale

- The count uses the same XS call as the buildings, so the XS script and the Go reader change in the same way as in 0011.
- Object IDs come from the same icon mapping the hint uses, so a unit named in a step has a count to match.
- Tracking only the units named in build orders keeps the record short.

## Alternatives considered

- Count units by class. Rejected: classes group units of different types, and a step names one unit.
- Track every military unit in the game. Rejected: the record grows with unit types no build order uses.
- Keep version 2 and add units to a separate file. Rejected: two files would have to stay in step, and the reader would need to match them.

## Consequences

- The record grows by 13 fields. Version 2 files stop parsing.
- The tracked IDs are defined once in the Go signal catalog (`internal/domain/signal`), which sets the reader and the parser lists. The XS script must define the same IDs; a test checks that it does.
- The reader exposes unit counts. Advancing the tracker on unit counts is a separate decision.
- `xsGetObjectCount` is used for units the same way it is used for buildings. It has to be confirmed in a live match, since the XS script cannot run in this environment.

## Implementation Status

Not yet verified in a live match:
- ✓ Reader and XS script use version 3 with the same tracked order
- ☐ XS script compiles in the game
- ☐ Unit counts are non-zero for a live Knight or Scout Cavalry
