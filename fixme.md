# FIXME

## Missing Step Icons

`TestStepIconsCoverBuildOrders` skips these two missing icons (documented in test).

- **Dock** — Used by "Generic 19-pop Hybrid Opening". The dataset names the docks "Dock" (IDs 45, 47, 51, 133, 805–808). None of these has an image in the `qwyt/aoe2-icon-resources` repo.
- **Fortified Church** — Used by "Armenian Spear Rush Into Fast Castle Relic Control". The dataset's closest entry is "Rock Church" (ID 1378). It has no image in that repo either.

**Needed**: An image source for each, then add the files under `resources/icons/` and map them in `StepIcons` in `resources/resources.go`.
