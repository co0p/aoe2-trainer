# 0013 — Build process and distribution

- Date: 2026-12-11

## Context

The trainer is a Go application with embedded assets (build orders, icons, XS script) distributed as binaries for multiple platforms. Users must be able to install the trainer and its mod without building from source. The build process must be reproducible, testable, and automate platform-specific compilation.

## Decision

The build process uses:

1. **Source building:**
   - Go 1.26+ compiles all binaries in `cmd/` to `bin/`
   - `make build` builds all apps (aoe2-trainer, install, xs-lint, build-order-extract, xsdata-dump)

2. **Testing and validation:**
   - `go test ./...` runs all unit tests
   - `go vet ./...` checks for suspicious constructs
   - `make lint-xs` validates XS scripts using the embedded xs-lint tool

3. **GitHub Actions CI/CD:**
   - **Test workflow** (`test.yml`):
     - Runs on every push to `main` and all PRs
     - Runs tests, linting, and XS validation
     - Blocks merges if tests fail

   - **Release workflow** (`release.yml`):
     - Triggers on tags matching `v0.*` (e.g., `v0.1.0`, `v0.2.0`)
     - Builds binaries for four targets:
       - Linux (amd64)
       - macOS (amd64)
       - macOS (arm64, Apple Silicon)
       - Windows (amd64)
     - Runs full test suite and validation on each target
     - Creates `.tar.gz` archives (Linux/macOS) and `.zip` archive (Windows)
     - Publishes all artifacts to GitHub Releases

4. **Release tagging:**
   - `make release VERSION=0.1.0` creates a git tag and pushes it
   - GitHub Actions automatically builds and publishes binaries
   - Semantic versioning: major version stays 0, increment minor for each release

5. **Installation:**
   - Users download platform-specific binaries from GitHub Releases
   - `./bin/install` configures the mod in the player's Steam profile
   - No build tools required for end users

## Rationale

- **Embedded assets:** Building all assets into the binary removes runtime dependencies and simplifies distribution. Users cannot add custom build orders; the binary contains all strategies.
- **GitHub Actions:** Automated, reproducible builds for all platforms ensure consistency. Tests run on release builds to catch issues before distribution.
- **Semantic versioning with 0.x:** Major version 0 signals beta status; minor version increments allow rapid updates without API stability guarantees.
- **Minimal user setup:** Downloaded binaries run immediately on the user's system; only the game installation and Steam profile matter.

## Alternatives considered

- **Package managers (Homebrew, apt, etc.):** Rejected: adds complexity and dependency management; direct releases are simpler for a niche tool.
- **Docker:** Rejected: unnecessary for a desktop app; binary distribution is more user-friendly.
- **User-editable build orders:** Rejected: JSON files in a data directory would complicate deployment, versioning, and testing. Embedded orders ship with the binary and are tested before release.
- **Platform-specific installers (MSI, DMG):** Rejected: GitHub releases with pre-built binaries are sufficient; users extract and run.

## Consequences

- End users need only the binary and a terminal; they do not install Go or build tools.
- Release builds are fully tested before publication, reducing post-release bugs.
- Assets are immutable after release; users cannot customize build orders per binary (they can contribute to the main repo instead).
- Each release creates four separate artifacts; users must download the correct one for their OS and CPU.
- Cross-compilation is automatic; developers can release from any platform.

## Implementation Status

- ✓ GitHub Actions workflows created (test.yml, release.yml)
- ✓ Makefile targets for `build` and `release VERSION=...`
- ✓ All tests pass on main branch
- ✓ XS validation passes
- ✓ Release workflow tested (ready to tag first release)
