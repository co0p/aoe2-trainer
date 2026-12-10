# Architecture

- **Screen Capture** — finds the game window so the overlay can be placed on it.
- **XS Telemetry Reader** — reads the latest game state snapshot that the XS mod writes to the `.xsdat` file.
- **Hint Renderer** — draws the current and next step as an overlay.
- **Progression Tracker** — matches observed game state against the active build order and tracks step progress.
- **Build Order Reader** — loads and validates build order definitions.
