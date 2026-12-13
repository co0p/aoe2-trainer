# 0021 — Step signal icons in the action strip

- Amends: 0004, 0010
- Date: 2026-12-13

## Context

ADR 0020 makes a step wait for its signals: the technologies, buildings and units named in the step. The action strip shows one icon for the step, which is often only one of the things the step needs. Step 19 of `02-1-stable-scouts` says "make the first Knights and add a Town Center", but its icon is Castle Age, so the player cannot see the Knight or Town Center requirement in the strip.

## Decision

The action strip shows the icons of the step's signals after the step icon, in the order of the step text.

- Each signal icon is 28 px square, with a 6 px gap. The strip shows at most four.
- A signal whose icon is the step icon is not repeated.
- A signal without an icon is not drawn. Dock has no icon today; see `fixme.md`.
- The step text starts after the last signal icon. Its wrapping and font are unchanged from ADR 0010.
- At completion the banner replaces the step and its signal icons, as the step icon does today.

Mill uses the Mill on berries icon, `icons/objects/68.png`.

## Rationale

- A player reads icons faster than text under game pressure. The strip already uses icons for the step.
- Showing the requirements next to the step makes it clear what the trainer is waiting for.
- Four icons fit the 88 px strip height and leave room for the text. A fifth would crowd the step text and need a smaller icon size.

## Alternatives considered

- Show the signals as text. Rejected: the step text already says them, and text takes more room.
- Show all signals, shrinking the icons. Rejected: icons under 24 px are hard to read at the strip's size.

## Consequences

- A step with more than four signals shows the first four. The step text still names the rest.
- The text area is narrower on steps with signals, so long text wraps sooner.
- The layout is checked by tests, not in the game.

## Implementation Status

- ☐ Signal icons drawn in the action strip
- ☐ Mill icon added to the step icon map
