# 0004 — Display hints in a strip below the resource bar

- Amended by: 0010, 0021, 0022
- Date: 2026-12-08

## Context

The trainer knows the current build order step. A step may carry a wanted villager distribution (`VillagerSplit`) and one or more moves (`Moves`). The player needs to compare that distribution with the live counts in the resource bar and know which villagers to reassign.

The blue rounded rectangle in `testdata/chatmessage.png` marks the distribution area. At the reference size (3024x1962) it spans x 11-1312 and y 156-216. Its usable interior is about 34 px high, so it holds one line of HUD-sized content, not a paragraph. The red square at the far right of the same image marks the action and king area, spanning x 2906-3003 and y 165-254.

The game already teaches the player to read the resource bar in the order wood, food, gold, stone. The hint strip should reuse that order and those positions.

## Decision

Render the hint strip across the area marked by the blue rectangle and the red square, scaled with the game window.

### Layout

- The strip is one row, with the distribution under the resource bar and the action area at the far right. Each area has a dark translucent background.
- The left part holds the wanted distribution. The four resource cells are centred under the matching resource icons in the HUD, in the order wood, food, gold, stone. The reference centres are x 68, 225, 382, and 539. Each cell shows the resource icon and the wanted villager count for the current step.
- The right part sits at the far right of the game screen and holds the moves and the king. The moves are right-aligned against the king. Each move is a chip reading `amount from → to`, for example `2 food → wood`. For a new villager, `from` is omitted and the chip reads `+3 → food`.
- If a step has no distribution, the distribution cells are hidden and the action area stays where it is. If a step has no moves, only the king is shown.
- If there are more moves than fit, show as many as fit and a `+N` chip. The full list remains in the build order text.

### Visual encoding

- The wanted count is white. The change from the previous step is shown as a small `+N` or `-N` beside the count.
- A resource that gains villagers is tinted green; a resource that loses villagers is tinted red; unchanged resources stay neutral. This mirrors the green/yellow/red timing feedback described in the README.
- The source and destination of a move use the same resource icon as the distribution cells, so the player does not have to translate names.
- The strip uses the game's resource icons at roughly 60% of their HUD size and a font size that fits the 34 px interior. No text is smaller than the smallest HUD label.

### Action indicator

- When the live villager split differs from the step's wanted split, show the king portrait as a small circular badge at the far right of the action area, after the moves. The badge has a gold ring and an exclamation mark.
- The badge is hidden when the split matches, so its appearance is the signal to act.
- The badge sits in reserved space, so showing or hiding it does not move the distribution or the moves.

### Completion indicator

- When the final step's targets are met, replace the moves area with a green `Build order complete` banner and put a green check badge in the king slot. The badge stays at the far right whether or not the final step has a distribution.
- The strip border turns green on the distribution and action areas. The final distribution stays visible when the last step has one.
- Completion latches, so OCR noise does not remove the banner once it is shown.

### Update model

- The strip is generated once per step, alert or completion change, not per frame. The trainer renders it to an image and updates the overlay window.
- The strip is display-only and never captures input.

## Rationale

- Aligning the four wanted counts under the game's own resource icons turns the strip into a direct comparison: the player reads actual above, wanted below. This is faster than a sentence and does not require remembering the resource order.
- The moves are the only part that needs words or arrows. Keeping them in a separate zone means a step with several moves does not disturb the distribution row.
- A single row fits the measured strip area and stays out of the game view. Two rows would force smaller text and make the strip harder to read at a glance.
- Showing deltas and colour lets the player see what changed even when the absolute distribution is already correct.
- Rendering per step keeps the OCR loop and the overlay loop independent. The overlay does not need to know about build orders or OCR.

## Alternatives considered

- A sentence such as "Send 2 villagers from food to wood". Rejected: slow to parse under game pressure and does not scale to several moves.
- Four counts without the HUD alignment. Rejected: the player has to map the order themselves.
- A popup or tooltip. Rejected: it covers the game and needs interaction.
- A second panel above or beside the resource bar. Rejected: the blue rectangle is the measured free area and keeps the hint next to the live counts.

## Consequences

- The overlay must support replacing its image when the step changes. The current `overlay.Show` takes a single image and blocks; it needs an update path or a window that can swap the image.
- The trainer needs the resource icon assets, or a small fallback set of coloured glyphs. The icons must be legible at the strip height.
- The strip has no room for the full step text or the timer. Those remain outside this strip; the strip is the distribution-and-moves row.
- The layout depends on the HUD geometry. The coordinates scale with the window, like the OCR layout, and need recalibration if the HUD scale changes.
- Tests should render the strip for a step with a distribution only, moves only, both, and more moves than fit, and assert the layout does not overflow the measured rectangle.
