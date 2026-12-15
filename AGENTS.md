# AGENTS.md

Guidance for AI agents working in this repository.

## Communication

- **Never ask multiple-choice questions.** Do not present options as a numbered or bulleted menu, and do not use question/selection UI to force a pick.
- **Never invent or assume.** Do not guess requirements, APIs, file formats, library behavior, or intent. If something is unclear or underspecified, stop and ask one direct question before acting.
- Do not pick a default silently. State what you don't know, then ask.
- **Follow the order of the user's commands.** If a message asks for several steps, execute them in the order written. Do not skip, merge, or reorder them. Finish and report one step before starting the next. For example, "research x, write a doc, then refactor" means do the research, then create the doc, then refactor.
- Keep messages short and concise. Lead with what you did, then any caveats. No filler, no restating the request.
- One question at a time, in plain prose.
- Do not ask for confirmation before routine work (creating files, running builds, committing when asked). Ask only when an action is destructive or irreversible.

## Scope

- Do only what was asked. Do not add unrequested sections, documents, diagrams, tables, examples, files, or refactors.
- If something seems missing or useful, ask before adding it.
- Clean up only what your change touched. Don't clean the forest, clean the campground.

## Testing

- Work test-first: write the test, run it, confirm it fails for the expected reason, then implement until it passes.
- Run `go test ./...` and `go vet ./...` from the repository root before finishing.
- Put tests next to the package they test, in `_test.go` files.
- Do not hit the network in unit tests; use local fixtures.

## Docs

- [README.md](README.md) — project goal and user workflow. Keep it focused on what users need to know to get started: installation, usage, troubleshooting. Do not include technical implementation details, platform requirements that are not blockers (like "X11 required" for Linux), or what does not work yet. Those belong in ADRs or docs/.
- [docs/testing.md](docs/testing.md) — testing approach and philosophy
- [docs/coding.md](docs/coding.md) — system metaphor, domain language, and review checklist
- [docs/architecture.md](docs/architecture.md) — project structure
- [docs/build.md](docs/build.md) — build commands and output
- [docs/observability.md](docs/observability.md) — logging and status output
- [docs/milestones.md](docs/milestones.md) — planned milestones
- [docs/adr/README.md](docs/adr/README.md) — architecture decision records
- [docs/glossary.md](docs/glossary.md) - domain terms used throughout the project

**Documentation principles:**
- Document facts that exist, not facts that are absent. Example: "Linux: requires X11" is implementation detail; "macOS: fully tested and working" is a fact.
- README is for users who want to use the tool. Keep it simple, action-oriented, and focused on the happy path.
- Technical details, platform-specific requirements (unless they block users), and future work belong in ADRs or docs/, not README.

## Detail level

- Documents stay high level: describe intent, boundaries, and the shape of the system. The code is the source of truth for how it works.
- Do not reproduce implementation in prose. Numbered walkthroughs of a loop, per-field behaviour, exact counts, and call sequences are too detailed; a short paragraph explaining the purpose is enough.
- When a specific detail matters, state the rule and refer to the code or the relevant ADR instead of restating it.

## Git

- Do not commit and push on your own. Only commit and push when explicitly asked by the user.

## Releases

- When adding a new version to CHANGELOG.md: scan recent git commits, add a headline for the version, and create a short bullet-point list summarizing changes.
- See docs/adr/0017-changelog-management.md for the changelog format and approach.

## Links

- `AGENTS.md` is the root document and the only place that links to other documents.
- Do not add links between any other documents. Refer to another document by its plain path instead.
