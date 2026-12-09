# 0006 — Package structure

- Date: 2026-12-09
- Supersedes: 0002

## Context

ADR 0002 described a flat `internal/` layout: `internal/parser`, `internal/pagefetch`, `internal/jsonfile`, `internal/extractor`, and `internal/buildorder`. At the time the extractor was the only application.

The trainer added screen capture, OCR, HUD reading, hint rendering, an overlay window, and progression tracking. A flat layout no longer shows which packages are domain policy, which are use cases, and which are replaceable mechanisms.

## Decision

Split `internal/` into three layers and keep `cmd/` as the composition root:

```
cmd/<app>/main.go
internal/domain/<context>/
internal/application/<use case>/
internal/adapters/<mechanism>/
```

### Domain

`internal/domain` holds the model and the policies that do not depend on the outside world.

- `buildorder` defines `BuildOrder`, `Step`, `VillagerSplit`, `Move`, and `Target`. It imports only the standard library.
- `progression` decides the current Step and when the build order is complete. It imports `buildorder` and `gamestate`.
- `gamestate` models the observed game state. It imports nothing from the project.

Domain packages import no application or adapter package.

### Application

`internal/application` holds use cases that coordinate the domain.

- `extractor` declares the `Fetcher`, `Parser`, and `Writer` interfaces it needs and runs fetch, parse, and write in order. It imports `buildorder` only.
- `chat` interprets the start and stop commands from OCR text. It imports only the standard library.

Application packages import domain packages and their own interfaces. They do not import adapters.

### Adapters

`internal/adapters` holds the mechanisms that talk to the outside world.

- `pagefetch` fetches HTTP pages.
- `parser` converts aoebuddy HTML into a `buildorder.BuildOrder`.
- `jsonfile` loads and writes build order JSON.
- `ocr` turns an encoded image into text.
- `screencapture` finds and captures the game window.
- `hud` turns a captured frame into a `gamestate.State`.
- `hint` renders a Step as a PNG.
- `overlay` displays the hint window.

Adapters import the domain types they produce or consume and the standard library or third-party libraries they need. They are not imported by domain or application packages. Platform-specific adapters keep their `!darwin` stubs in the same package.

### Commands

`cmd/<app>/main.go` is the composition root. It constructs concrete adapters and injects them into the application service or domain policy.

- `cmd/aoe2-trainer` wires the build order loader, screen capture, HUD reader, progression tracker, hint renderer, and overlay.
- `cmd/build-order-extract` wires the page fetcher, parser, and JSON writer into the extractor.

A command may import any layer. Nothing imports a command.

### Naming

- A package folder is named after its package.
- A package with a single source file names the file after the folder, for example `internal/domain/progression/progression.go`.
- `cmd` uses `main.go` because the Go toolchain fixes that name.
- Tests live beside the package in `_test.go` files.

## Dependency rule

Dependencies point inward:

- `cmd` depends on application, adapters, and domain.
- `application` depends on domain.
- `adapters` depend on domain.
- `domain` depends only on the standard library and other domain packages.

A package may not import another package that points back toward an adapter.

## Rationale

- The path states the role: domain policy, use case, or mechanism.
- The domain stays testable without a game window, a screen, a network, or a file.
- Adapters can be replaced without editing the use case that consumes them.
- Commands stay thin and contain wiring, not policy.
- A new contributor can find the dependency direction from the folder names alone.

## Alternatives considered

- Keep the flat layout from ADR 0002. Rejected: the trainer adds mechanisms that would sit beside the domain with no visible boundary.
- Organise by feature (`trainer`, `extractor`). Rejected: both features share `buildorder` and `progression`.
- Put everything under `pkg/`. Rejected: there are no external consumers.
- Split into separate Go modules. Rejected: the commands ship together and the extra versioning buys nothing.

## Consequences

- Import paths are longer.
- Adding a mechanism means adding a folder under `internal/adapters`.
- Adapter changes stay local; domain changes ripple through application and adapters.
- ADR 0002 is superseded and kept as a historical record.
