# Use Cases

Use cases are application services. They coordinate the domain and adapters to
handle one user request, and stay independent of CLI parsing and OS details.

## Use cases

- **Train** — Runs a build order session from telemetry data, from waiting for
  the file through the live overlay until the build order completes or the user
  cancels.
- **Install** — Installs the telemetry script and mod.
- **Dump** — Prints the latest game state from a telemetry file.

The CLI in `cmd/aoe2-trainer` routes commands to these use cases. The code is
the source of truth for inputs, behaviour, and tests.

## Adding a use case

Add the application service, test it, then route a CLI command to it.

## Related ADRs

- `docs/adr/0015-use-cases-and-cli-targets.md` — Use cases in their own packages
- `docs/adr/0014-extensible-map-support.md` — Multi-map support
