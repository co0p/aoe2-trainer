# Coding

Keep implementations small, domain-shaped, and direct. Use this document with
docs/testing.md and the domain language in docs/glossary.md.

## System metaphor

Kent Beck's system metaphor for this project:

> The trainer is a coach, the build order is the playbook, and the overlay is the
> coach calling the next play.

The metaphor sets the boundary between the domain and the game:

- The coach observes and speaks. It never controls the player or the game.
- The playbook is the source of truth. A Step is a play, and a Trigger decides
  when the Step becomes current.
- The progression tracker is the scorekeeper. It compares the live game state
  with the playbook and advances the current Step.
- The hint strip is the coach's call: the current Step, the villager split, and
  the next moves.
- If a change makes the trainer act like a player, turn the playbook into a
  script, or let an adapter speak for the coach, stop and reconsider.

## Use the ubiquitous language

- Use the terms in docs/glossary.md in code, tests, and documentation: Build
  order, Step, Trigger, Age, Villager, Resource, Population, Game time, Game
  speed, Idle time, and Uptime.
- Do not introduce synonyms. A Step is not a task or a node; a Build order is
  not a plan or a recipe; a Trigger is not an event.
- Name code after the domain, not the mechanism. `progression` advances the
  current Step because of a Trigger; it does not "walk the list".
- Use Domain-Driven Design terms when they clarify the role of a type:
  aggregate, value object, repository, domain service, read model, application
  service, and anti-corruption layer.

## Know the bounded contexts

- Domain: build orders, progression, and game state. `BuildOrder` is the
  aggregate root; `Step`, `VillagerSplit`, `Move`, and `Target` are value
  objects.
- Application: use cases that coordinate the domain and adapters.
- Adapters: platform and I/O concerns such as parsing, telemetry, rendering,
  installation, and window geometry.
- `gamestate.State` is a read model of the live game, not a second playbook.
- Keep adapter types out of the domain: no HTML nodes, PNG bytes, XS records, or
  AppKit windows in domain packages.
- Keep the repository, the AoEbuddy anti-corruption layer, and the application
  service that coordinates them separate.

## Add code only when the domain needs it

- Write the caller first, then the helper. Do not add a type, interface, or
  cache because a future feature might want it.
- Delete an abstraction when its replacement lands; keep one path.
- Do not store state that no policy reads.
- Add a repository method only when an application service calls it.

## Keep one path per domain operation

- Put a shared domain policy in one helper.
- Handle an empty aggregate once.
- Delete guards that cannot be reached.
- Keep build-tagged adapters in sync.

## Reuse what is already there

- Use the standard library or an existing dependency before writing a loop.
- Do not shadow names from the predeclared identifiers.
- Hand-roll only the parts a dependency cannot express. The hint strip and
  wrapped step text are drawn by hand because no library draws those shapes for
  us.

## Let the domain data shape the code

- Use a slice when order matters and a map when it does not.
- Use a small helper instead of repeating the same expression in every branch.
- Prefer a named struct or table when a loop needs a name and a destination.
  Do not build anonymous flag combinations just to avoid one field.

## Define long text as constants

- Extract all text longer than one line to a constant at the top of the package or file.
- Extract any text that appears more than once, even if short.
- Use backticks for multi-line strings to preserve formatting.
- Name constants after what they are for, not what they say. `usageText` instead of `helpMessage`.
- Group related constants together with a comment. Keep help text, errors, and status messages in separate blocks.
- **Benefit**: Code logic stands out, messages are centralized, diffs are cleaner, and localization is easier.
- **Example**: See `cmd/aoe2-trainer/main.go` for the pattern. See ADR 0016 for the rationale.

## Review checklist

- Is the name in docs/glossary.md? If not, should it be?
- Which bounded context owns this code, and does it stay inside it?
- Is an adapter type leaking into the domain?
- Does the change enforce or read an aggregate invariant?
- Is this function or type called anywhere? If not, delete it.
- Is this the second copy of the same sequence? Extract it.
- Does the standard library or an existing dependency already do this?
- Can a slice, table, or one helper replace repeated branches?
- Is the empty case handled once, or in several places?
- Did the change leave a platform stub, test, or doc reference behind?
