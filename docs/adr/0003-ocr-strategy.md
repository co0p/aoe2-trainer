# 0003 — Field-level OCR for the game state

- Superseded by: 0007
- Date: 2026-12-08

## Context

The trainer needs the current game state from the AoE2 DE top bar: the four resource stockpiles, the villager assignment, the total and idle villager counts, and the current age. The resource bar order is wood, food, gold, and stone. The small number under each resource icon is the number of villagers gathering that resource. The number under the two-person icon is the total villager count. The yellow idle-villager button shows the idle count. The age appears to the right of the resource bar.

The existing OCR adapter sends a whole captured frame to macOS Vision and returns one newline-joined string. That is enough to find chat commands, but it loses the position and grouping needed for numeric game state. Vision also tends to drop small single-digit counters, especially `0`, when they are read in isolation.

## Experiments

All experiments used `testdata/chatmessage.png` (3024x1962). Experiments 1-3 used the existing Vision adapter; experiment 4 compares OCR engines.

1. Whole-frame OCR.
   Output: `200`, `| 200`, `100`, `200`, `Dark Age`, `Chat`, `aoe2-trainer start`.
   Reads the four stockpiles and the age. It does not read villager counts or population, and the values are an unlabeled list mixed with chat text. Field association is impossible from the output alone.

2. Resource-bar crop OCR.
   Crop the top-left 1300x100 region and OCR it.
   Output: `200`, `200`, `100`, `200`, `4/5`, `Dark Age`.
   Reads stockpiles, population, and age. It still misses all gatherer counts, the total villager count, and the idle count.

3. Field-level crop OCR with preprocessing.
   Crop each field separately: four stockpile amounts, four gatherer counts, total villagers, idle villagers, and age. Upscale small crops (4x-6x) before OCR. For the small counters, compose the counter glyph with a known game-font stockpile number (for example `200`), OCR the composite, and strip the known prefix. This gives Vision enough digit context to read isolated `0`s.
   Output: wood 200, food 200, gold 100, stone 200; gatherers wood 0, food 0, gold 0, stone 0; total villagers 3; idle villagers 3; age Dark Age. All expected values.

4. Cross-engine check on the resource-bar crop.
   The same 1300x100 resource-bar crop was sent to Tesseract 5.5.1 and RapidOCR (PaddleOCR PP-OCR via ONNX Runtime).
   - Vision: `200`, `200`, `100`, `200`, `4/5`, `Dark Age`.
   - Tesseract: partial amounts and age, heavily corrupted by the HUD background; no villager counters.
   - RapidOCR: `200`, `200`, `200`, `4/5`, `100`, `Dark Age`; no villager counters.
   All three engines missed the gatherer counts, total villagers, and idle count. Upscaling and thresholding did not recover them from the bar crop.

## Decision

Read the game state with field-level crops rather than whole-frame OCR.

- Crop each field from a calibrated HUD layout.
- Upscale small fields before OCR.
- For single-digit counters, prepend a known game-font digit sequence from the same frame, OCR the composite, and strip the prefix.
- Parse digits from each field's OCR result and map by crop position, not by output order.
- Keep the current Vision adapter as the recognition engine.

## Rationale

- The field crops are the only approach that read the villager assignment and idle count in the experiment.
- The cross-engine check showed that Tesseract and RapidOCR did not recover the small counters from the bar crop either, so the field-level crop is the deciding change, not the OCR engine.
- Mapping by crop position removes the ambiguity of reading order and keeps chat text out of the result.
- The prefix technique works with the game's own font and does not depend on a system font or a hand-built digit classifier.
- The approach stays within the existing OCR adapter and macOS Vision dependency.

## Consequences

- The HUD layout must be known. The first implementation can use coordinates measured from a reference capture and scale them with the window. A later calibration step can replace fixed coordinates if the HUD scale changes.
- Field-level OCR makes several Vision calls per frame instead of one. The caller should read game state at a lower frequency than chat polling, or batch fields that can share a crop.
- Tesseract adds an external runtime and performed worse on the HUD. RapidOCR adds a Python/ONNX runtime and did not read the counters from the bar crop. Neither is worth adopting while Vision is already available.
- OCR remains probabilistic. A field that cannot be parsed should leave the previous game state unchanged rather than overwrite it with zero.
- Tests should use the captured fixture and assert the full parsed state, including zeros, so the prefix technique stays covered.
