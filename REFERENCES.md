# References

External data sources and assets used in this project.

## Build Orders

**Source:** [AoEBuddy](https://aoebuddy.com/)  
**Data:** 39 build order strategies with author and source URL  
**Use:** Embedded in binary; displayed with author credit

## Step Icons

**Source:** [qwyt/aoe2-de-civ-icons](https://github.com/qwyt/aoe2-de-civ-icons)  
**Data:** 23 step icons (11 technologies, 12 buildings)  
**Use:** Rendered in overlay

## Sounds

**Source:** [Kenney](https://kenney.nl/) — [Interface Sounds](https://kenney.nl/assets/interface-sounds) and [Music Jingles](https://kenney.nl/assets/music-jingles)  
**License:** [CC0 1.0](http://creativecommons.org/publicdomain/zero/1.0/) (public domain)  
**Data:**
- `resources/sounds/step-complete.wav` — `Audio/confirmation_001.ogg` from Interface Sounds
- `resources/sounds/build-order-complete.wav` — `Audio/Pizzicato jingles/jingles_PIZZI10.ogg` from Music Jingles

The OGG files were converted to 16-bit WAV with `ffmpeg -c:a pcm_s16le`, because macOS `afplay` does not play OGG.  
**Use:** Played when a step is accomplished and when the build order is complete

## Game Assets

**Source:** Age of Empires II: Definitive Edition  
**Data:** XS APIs, game constants, Arabia.rms stock map  
**Use:** Telemetry script reads game state via XS API

## Acknowledgments

- AoEBuddy community for curated build orders
- qwyt for maintaining the icon repository
- Ensemble Studios and Relic Entertainment for AoE2DE
