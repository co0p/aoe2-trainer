# 0020 — Signal-driven step progression

- Amends: 0007, 0011
- Date: 2026-12-13

## Context

ADR 0007 advances the tracker on villager counts. ADR 0011 reads techs and buildings from telemetry but leaves advancing on that state to a later decision. Steps that name a technology, building or unit, such as "On reaching Feudal Age, build a Stable" in step 12 of `02-1-stable-scouts`, have no villager target and so advance on a 30-second timer. Build order extraction now records these requirements as signals on each step, and telemetry reports the counts they need.

## Decision

A step with signals is done when both hold:

- its villager target, if any, is met; and
- the game reports every signal at its count. Technologies are researched or not. Buildings and units must reach the count, and a missing count is read as one.

The tracker holds on a step with signals until it is done. It does not advance on the timer.

A step without signals keeps the rules from ADR 0007 and the 30-second timer. A villager target never moves the tracker past a step that still has unmet signals.

The final step is complete when its villager target, its villager split and its signals are all met.

## Rationale

- The game states what it has, so the tracker does not infer progress from timing.
- Holding on a step keeps the HUD on what the player still has to do, which fixes steps 12 to 19 being skipped or shown as a timer.
- A step done by villagers alone could skip a required building, so the villager rule stops at the first step whose signals are not met.

## Alternatives considered

- Keep the timer as a fallback for signal steps. Rejected for now: a fixed 30 seconds is too short for Castle Age and too long for a Mill. A fallback needs a per-step time, which the build orders do not give.
- Advance on any one signal. Rejected: step 17 needs a Mining Camp, a Blacksmith and Castle Age.

## Consequences

- A step whose signal the telemetry never reports holds until the match ends. Unit signals depend on ADR 0019, which is not yet verified in a live match.
- Steps with a location mention, such as "under the Town Center", are met from the start.
- Completion needs the final step's signals, so a build order ending on a unit no longer completes early.

## Implementation Status

- ✓ Tracker holds signal steps and completes on the final signals (`internal/domain/progression`)
- ✓ Session passes the full game state to the tracker
- ☐ Verified in a live match
