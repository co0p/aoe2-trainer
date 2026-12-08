# 0002 — Use Go as the main language

- Status: Accepted
- Date: 2026-12-08

## Context

The project needs one language for all apps: the extractor, the trainer, and the supporting tools.

## Decision

Use Go as the main language.

## Rationale

- **Types.** Structs and interfaces make the build order model explicit and keep apps consistent.
- **Fast testing.** The standard toolchain builds and runs tests quickly, which suits the small, testable packages this project uses.
- **Platform support.** Go targets macOS and other platforms without per-platform application code, apart from the platform-specific capture and overlay layers.
