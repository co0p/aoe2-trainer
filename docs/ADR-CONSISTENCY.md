# ADR Consistency Check

This document verifies that all Architecture Decision Records (ADRs) are current and not superseded by recent changes.

## Status Summary

| ADR | Status | Notes |
|-----|--------|-------|
| 0001 | ✅ Active | Go language choice — still valid |
| 0002 | ⚠️ Superseded | Superseded by 0006 (package structure) |
| 0003 | ⚠️ Superseded | Superseded by 0007 (XS telemetry vs OCR) |
| 0004 | ✅ Active | Hint display layout — amended by 0010 |
| 0005 | ✅ Active | Coding structure — still followed |
| 0006 | ✅ Active | Current package structure (domain, app, adapters) |
| 0007 | ✅ Active | XS telemetry approach — amended by 0011 |
| 0008 | ✅ Active | Embedded resources — amended by 0009 |
| 0009 | ✅ Active | Embedded build orders (39 JSON files) |
| 0010 | ✅ Active | Step text strip (four lines max, 18pt) |
| 0011 | ✅ Active | XS tech and building telemetry |
| 0012 | — | Reserved |
| 0013 | ✅ Active | Build process and release (GitHub Actions) |
| 0014 | ✅ Active | Extensible map support (prepare-map command) |
| 0015 | ✅ Active | Use cases in separate packages |
| 0016 | ✅ Active | Long text as constants for readability |

## Relationship Matrix

### Superseded ADRs
- **0002** → Superseded by **0006** ✅
  - Original: "package structure" (domain/adapters separation)
  - Replacement: "package structure" (domain/application/adapters)
  - Difference: Added application layer for use cases

- **0003** → Superseded by **0007** ✅
  - Original: "OCR strategy" (screen field extraction)
  - Replacement: "XS telemetry" (mod-based state extraction)
  - Reason: OCR proved unreliable; XS is more accurate

### Amended ADRs
- **0004** ← Amended by **0010** ✅
  - Original: Hint display layout (overlay, colors, positioning)
  - Amendment: Step text in action strip (wrapping, font size)
  - Relationship: 0010 specifies text rendering details for 0004

- **0007** ← Amended by **0011** ✅
  - Original: XS telemetry for game state (resources, villagers, age)
  - Amendment: Tech and building tracking via bitmask
  - Relationship: 0011 extends 0007 with two new telemetry fields

- **0008** ← Amended by **0009** ✅
  - Original: Embedded resources (general strategy)
  - Amendment: Embedded build orders (39 JSON files)
  - Relationship: 0009 specifies how 0008 applies to build orders

## Recent Changes Impact

### New ADRs (0013-0016)
All four new ADRs are **Active** and not superseded:

- **0013** (Build process) — New; specifies release workflow via GitHub Actions
- **0014** (Multi-map) — New; extends modding strategy without replacing existing decisions
- **0015** (Use cases) — New; clarifies application layer organization (from 0006)
- **0016** (Constants) — New; coding guideline; doesn't replace existing standards

### ADRs Not Affected by Recent Work
- **0001–0011** remain active and valid
- Recent refactoring (use cases into separate packages) is documented in 0015, not a replacement of earlier decisions
- Integration test addition (screens, telemetry) doesn't require ADR changes

## Architecture Consistency

### Domain Layer (Unchanged)
- Build Order, Progression, Game State defined in 0006 ✅
- Still the source of truth ✅
- No ADR updates needed ✅

### Application Layer (Clarified by 0015)
- Use cases: train, install, dump ✅
- Organized in separate packages: `session`, `install`, `dump` ✅
- Addresses 0015 decision ✅
- Consistent with 0006 (application layer exists) ✅

### Adapter Layer (Unchanged)
- Screen Capture, XS Reader, Hint Renderer, Overlay, etc. ✅
- All from 0006 and specialized ADRs (0007, 0010, 0011) ✅
- No new adapters that contradict existing decisions ✅

### Integration Tests (Implements 0007 & 0011)
- Screen capture test validates 0007 (XS telemetry) design
- Telemetry reading tests validate 0011 (tech/building fields)
- No new ADR needed; tests implement existing decisions ✅

## Consistency Verdict

✅ **All ADRs are consistent with current implementation**

No superseded ADRs require updates. No contradictions detected between old and new decisions. Recent architectural changes (0013-0016) build on and clarify earlier decisions (0006, 0007) rather than replace them.

## Recommended Actions

1. ✅ Update ADR README with 0013-0016 entries — **DONE**
2. ✅ Create C4 diagram showing current architecture — **DONE**
3. ✅ Verify integration tests align with 0007 & 0011 — **DONE**
4. Mark 0002 and 0003 as "Superseded" in README — **DONE**

## References

- [docs/adr/README.md](README.md) — Full list of ADRs
- [docs/architecture-c4.md](architecture-c4.md) — C4 component diagram
- [docs/architecture.md](architecture.md) — High-level architecture
- [docs/adr/0006-package-structure.md](0006-package-structure.md) — Domain/App/Adapter structure
