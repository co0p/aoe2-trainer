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

Tell the user where the process is at each meaningful transition:

- selecting and loading the build order
- waiting for the telemetry data file
- build order started
- waiting for the game window
- opening the hint overlay
- tracking the telemetry data
- the current step when it changes
- build order complete
- build order stopped

A status line describes what the trainer is doing now, not what it might do
later. Keep it short and use the terms from docs/glossary.md.

## Polling

Polling loops stay quiet while nothing changes. Print a status line when the
state changes, not on every tick. Report errors separately, using the rules
above.
