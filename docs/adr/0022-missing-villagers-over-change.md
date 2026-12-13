# 0022 — Missing villagers over change from the previous step

- Amends: 0004
- Date: 2026-12-13

## Context

ADR 0004 shows the change from the previous step beside each resource count, as a `+N` or `-N`. The green `+x` for villagers still needed was added to the overlay later, without an ADR. When both were shown, the wood cell read `3 +3 +3`: two green markers that look alike but mean different things.

## Decision

The distribution row shows only what the player still has to do. Beside a resource count it shows a green `+x`, where `x` is the number of villagers that resource is missing from the step's target. It shows nothing when the target is met.

The change from the previous step is no longer drawn. `hint.Render` and `hint.PNG` no longer take the previous step.

## Rationale

- The player works towards the step in front of them, not the one just finished.
- One marker per resource keeps the row readable at game speed.

## Alternatives considered

- Keep the change and draw it in another colour or position. Rejected: the row is small, and a second marker adds noise without helping the next action.

## Consequences

- The previous-step change is no longer on screen. The progression tracker still exposes the previous step; it is not used by the overlay.
- ADR 0004's "change from the previous step" is withdrawn.

## Implementation Status

- ✓ Distribution row draws only the missing count (`internal/adapters/hint`)
- ✓ Session no longer passes the previous step to the renderer
