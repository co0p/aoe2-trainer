# Architecture

- **Screen Capture** — captures the game window with ScreenCaptureKit.
- **HUD Reader** — reads the game state from captured frames using OCR and the HUD layout.
- **Hint Renderer** — draws the current and next step as an overlay.
- **Progression Tracker** — matches observed game state against the active build order and tracks step progress.
- **Build Order Reader** — loads and validates build order definitions.
