# 0010 — Step text in the action strip

- Amends: 0004
- Date: 2026-12-10

## Context

ADR 0004 put the action and the king at the right of the hint strip. The action was a row of move chips, such as "6 → food", which showed only the amount and the destination. Most steps have a clear sentence in the build order, such as "Send 2 vills to build a mill", and the chips lost that wording.

The strip is 98 px high, the height the overlay is measured for. Build order steps run up to 333 characters, so the text has to wrap, and it cannot take more than four lines in that height.

## Decision

- The step text replaces the move chips. It sits to the right of the step icon and to the left of the king.
- The text is drawn in an 18 pt face, in lines of 22 px, and wraps on word boundaries. It uses at most four lines. If a step still does not fit, its last line ends with an ellipsis.
- The action strip is 88 px high, starting 5 px from the top, so four lines fit inside the 98 px strip.
- The distribution cells and their 28 pt counts are unchanged.
- The `moves` field is removed from the build order model and the parser. The renderer no longer reads it, and the JSON files no longer carry it.

## Rationale

- The step text states the action in the player's words. A chip showed only a number and a resource.
- Four lines at 18 pt hold all 786 steps in the current build orders. No step is cut off.
- Removing `moves` keeps the data equal to what the strip shows. A field no code reads would drift out of date.

## Alternatives considered

- Keep the move chips beside the text. Rejected: the strip would have to be wider, and the chips repeat what the text already says.
- Keep 28 pt text and show two lines. Rejected: 141 of the 786 steps would be cut off.
- Keep `moves` in the data for later use. Rejected: unused code and data drift; the field can be added again if a later design needs it.

## Consequences

- The step text is smaller than the distribution counts. The counts are the figures the player checks first, so they keep the larger size.
- A step text longer than four lines at 18 pt loses its end to the ellipsis. Adding a longer build order may require a new check.
- Bringing back move chips needs the parser and the model to read `moves` again, and the build orders to be downloaded again.
- ADR 0004 describes the move chips. Its other decisions still apply.
