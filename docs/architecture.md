# Architecture

- **Screen Capture** — captures the game window with ScreenCaptureKit and derives game state from the frames.
- **Hint Renderer** — draws the current and next step as an overlay.
- **Progression Tracker** — matches observed game state against the active build order and tracks step progress.
- **Build Order Reader** — loads and validates build order definitions.
