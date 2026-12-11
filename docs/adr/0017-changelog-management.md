# 0017 — Changelog management

- Date: 2026-12-11

## Context

The project needs a consistent way to document releases and changes. Without a structured approach, release notes become inconsistent or incomplete, making it hard for users and contributors to understand what changed between versions.

## Decision

Maintain a `CHANGELOG.md` file in the repository root that documents all releases in reverse chronological order. Each release entry includes a version number and a bullet-point list of significant changes.

**Rules:**
1. File is named `CHANGELOG.md` in the repository root
2. Versions follow semantic versioning (e.g., 0.1.0, 1.0.0)
3. Newest version appears first
4. Each version section includes a headline and bullet-point list
5. Bullet points describe user-facing or significant internal changes
6. Changes are added when explicitly requested by the user, not automatically

**Prompt for adding versions:**

```
Scan the recent git commits, add a new version section to CHANGELOG.md. 
Add a headline for the version and a short bullet-point list summarizing 
the changes. Do not commit and push the changes.
```

**Example format:**

```markdown
# Changelog

## 0.2.0

- Added feature X
- Fixed bug Y
- Refactored module Z

## 0.1.0

- Initial release with core functionality
```

## Rationale

- **User communication**: Users can quickly see what changed between versions
- **Release planning**: Contributors can see the project's evolution
- **Git history**: Maintains a human-readable summary separate from commit log
- **Version tracking**: Provides a single source of truth for released versions
- **Manual control**: Changes are added only when requested, avoiding noise

## Alternatives considered

- **Git tags only**: Lacks human-readable summaries; requires reviewing commits
- **Auto-generated from commits**: Too noisy; commit messages don't always describe user impact
- **Keep in releases**: Less discoverable than a standard CHANGELOG.md file

## Consequences

- One additional file to maintain alongside code
- Release notes are always up-to-date when explicitly requested
- Contributors can easily reference the changelog in documentation and announcements

## Implementation Status

- [x] Create `CHANGELOG.md` with 0.1.0 release notes
- [ ] Add prompt for changelog updates to agent guidance
