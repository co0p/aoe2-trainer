# Observability

The command line is how the trainer tells the user what it is doing and what
went wrong. Messages must be useful without reading the source.

## Errors

- Log every error. Do not discard an error with `_` or an empty `continue`.
- Write errors in human-readable language: say what failed and include the
  underlying cause. For example: `could not read the telemetry data: no complete snapshot`.
- Keep the `aoe2-trainer:` prefix so the source is clear in a busy terminal.
- Send errors to standard error and status updates to standard output.
- Do not repeat the same error on every polling tick. Log it once, then log it
  again only after a successful read or a different error.

## Status updates

Report each meaningful transition, such as loading the build order, waiting for
telemetry, opening the overlay, a step change, completion, or stop. A status
line describes what the trainer is doing now, not what it might do later. Keep
it short and use the terms from docs/glossary.md.

## Polling

Polling loops stay quiet while nothing changes. Print a status line when the
state changes, not on every tick. Report errors separately, using the rules
above.
