# 0018 — Platform-specific window geometry detection

- Date: 2026-12-11

## Context

The hint strip (ADR 0004) needs to position itself relative to the game window's actual dimensions. The XS telemetry system (ADR 0007) provides game state but not screen resolution or HUD geometry—the game's XS API has no functions to expose those values.

On macOS, the OCR system implicitly reads from a captured screen. On Linux and Windows, screen reading is not practical, and the XS scripting language does not provide screen dimensions, leaving the trainer unable to scale the hint strip correctly.

The HUD layout is fixed by the game and scales proportionally with the window size. The trainer only needs the window's width and height to calculate where to draw the hint strip.

## Decision

Query the game window's dimensions using platform-specific APIs at startup:

- **macOS**: Use native `Cocoa` APIs via cgo to get the active window frame
- **Linux**: Use X11 or Wayland APIs to query the focused or specific window size
- **Windows**: Use Windows API (`GetWindowRect`, `FindWindow`) to get the game window dimensions

Store the window geometry in a simple `Geometry` struct with `Width` and `Height`. Retrieve it once when the overlay starts, before entering the main loop. If the window is resized mid-session, the geometry stays fixed to avoid flickering or recalibration needs.

**Implementation:**

```go
type Geometry struct {
    Width  int32
    Height int32
}

// internal/adapters/window/window.go
func GetGameWindowGeometry() (Geometry, error) {
    // Platform-specific implementation
}
```

## Rationale

- Each platform has well-established APIs for querying window dimensions
- Querying at startup keeps the implementation simple and avoids repeated OS calls
- Fixed geometry for the session prevents flickering if the player resizes the window
- Platform-specific code is isolated in a single adapter package
- The hint strip code (ADR 0004) can use the geometry directly without knowing about platform details

## Alternatives considered

- **Hardcode aspect ratios**: Assumes a fixed resolution; breaks on unusual screen sizes
- **Query every frame**: Unnecessary overhead; most players don't resize mid-session
- **Use telemetry to pass resolution**: XS doesn't have access to screen dimensions
- **Relative positioning only**: Still requires knowing some reference dimension to avoid hardcoded pixel values

## Consequences

- Each platform needs its own implementation; bugs in one don't affect others
- The trainer requires platform-specific C libraries (Cocoa on macOS, X11/Wayland on Linux, Windows SDK on Windows)
- cgo is used on macOS and Linux; Windows uses built-in APIs
- If the player resizes the game window, the overlay position and size stay the same until the trainer is restarted
- The hint strip layout code becomes independent of platform, using the geometry struct

## Implementation Status

- [x] Create `internal/adapters/window` package
- [x] Implement `GetGameWindowGeometry()` for macOS using ScreenCaptureKit
- [x] Implement `GetGameWindowGeometry()` for Linux using X11
- [x] Implement `GetGameWindowGeometry()` for Windows using Windows API
- [x] Refactor `HintFrame()` to use window-relative positioning
- [x] Update session to use window geometry instead of screencapture
- [x] Remove screen recording permission requirement
- [x] Update README with platform notes
