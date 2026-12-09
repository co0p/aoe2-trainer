# 0005 — Coding structure

- Date: 2026-12-09

## Context

The repository holds two commands, a shared domain, and adapters for the screen, OCR, HTML, and files. Without shared coding rules each package renames domain concepts, duplicates the same pipeline, and lets mechanism types leak into the domain. docs/coding.md holds the day-to-day rules. This ADR records the structural decisions behind them.

## Decision

### Use the system metaphor

The trainer is a coach, the build order is the playbook, and the overlay is the coach calling the next play.

- The coach observes and speaks. It never controls the player or the game.
- A Step is a play. A Trigger decides when the Step becomes current.
- The progression tracker is the scorekeeper. It compares the live game state with the playbook.
- The hint strip is the coach's call: the current Step, the villager split, and the moves.

A change that makes the trainer act like a player, turns the playbook into a script, or lets an adapter speak for the coach is out of scope.

### Use the ubiquitous language

Use the terms in docs/glossary.md in code, tests, and documentation. Do not introduce synonyms: a Step is not a task or a node, a Build order is not a plan or a recipe, a Trigger is not an event.

Name code after the domain, not the mechanism. `progression` advances the current Step because of a Trigger; it does not walk a list.

### Keep the bounded contexts separate

- Domain: `internal/domain/buildorder`, `internal/domain/progression`, `internal/domain/gamestate`.
- Application: `internal/application/extractor`, `internal/application/chat`.
- Adapters: `internal/adapters/*`.
- Commands: `cmd/<app>`.

`BuildOrder` is the aggregate root. `Step`, `VillagerSplit`, `Move`, and `Target` are value objects. `gamestate.State` is a read model of the live game, not a second playbook.

Keep adapter types out of the domain: no HTML nodes, PNG bytes, OCR text, or AppKit windows in `buildorder`, `progression`, or `gamestate`.

### Add code only when the domain needs it

- Write the caller first, then the helper.
- Do not add a type, interface, or cache because a future feature might want it.
- Delete an abstraction when its replacement lands.
- Do not store state that no policy reads.
- Add a repository method only when an application service calls it.

### Keep one path per domain operation

- When the same pipeline appears twice, extract it.
- Put a shared domain policy in one helper.
- Handle an empty aggregate once, in the general case.
- Delete guards that cannot be reached.

### Reuse what is already there

- Use the standard library or an existing dependency before writing a loop.
- Do not shadow predeclared identifiers.
- Hand-roll only the parts a dependency cannot express.

### Let the domain data shape the code

- Use a slice when the order does not matter.
- Use a named struct or table when a loop needs a name and a destination.
- Use a small helper instead of repeating the same expression in every branch.

## Rationale

- A shared metaphor and vocabulary make the domain readable without translating between packages.
- Explicit contexts keep the domain testable without a screen, a network, or a window server.
- One path per operation prevents two copies from drifting apart.
- Adding code only on demand keeps the surface small and the ownership clear.
- Reviewers can reject a change that crosses a boundary or renames a domain term.

## Alternatives considered

- Rely on docs/coding.md alone. Rejected: a checklist says what to do, not why the structure exists.
- Organise by feature instead of by context. Rejected: the domain is shared across commands and adapters.
- Add a generic `utils` or `models` package. Rejected: it hides ownership and invites boundary violations.
- Duplicate pipelines per adapter. Rejected: the HUD reader already showed how quickly the copies diverge.

## Consequences

- docs/coding.md remains the working checklist; this ADR records the reasons behind it.
- Adapter-specific duplication is allowed when sharing would leak a mechanism into the domain.
- A change that adds a new domain concept must also add or update the glossary.
- The rules are enforceable in review, not by the compiler.
