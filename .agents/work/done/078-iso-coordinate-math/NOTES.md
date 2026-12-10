# NOTES — 078-iso-coordinate-math

## Design Choices

**Formula derivation.** The diamond-grid projection maps a square world grid onto a rotated 45° screen view. For tile dimensions `TileW × TileH` (with standard `TileH = TileW/2`):
- X screen axis = world NE diagonal → `(wx - wy) * (TileW/2) / (TileH/2)` = `(wx - wy) * 2` for 64×32
- Y screen axis = world SE diagonal → `(wx + wy) / 2`

This is the standard 2D isometric formula used by Tiled's isometric renderer. The factor `halfW/halfH = TileW/TileH` is the aspect ratio of the tile diamond face.

**Integer arithmetic.** All coordinates are integers (world pixels). Division by 2 in `ScreenToWorld` truncates; the round-trip is exact only when `wx+wy` is even and `wx-wy` is divisible by `halfW/halfH`. For the default 64×32 config, this means world coords must be even. This is acceptable: entities use fp16 internally and only call `ScreenToWorld` for coarse hit-testing (e.g. mouse clicks on the grid), where tile-level accuracy suffices.

**No fp16 here.** This package operates on pixel integers, not fp16. Callers that hold fp16 positions call `fp16.From16(x16)` before passing to `WorldToScreen`.

## Risks

- Integer truncation in `ScreenToWorld` on odd coordinates — documented in SPEC post-conditions. Not a bug; callers should round to even if precision matters.
- `halfW/halfH` integer division for non-power-of-2 tile sizes could round incorrectly. Acceptable for first version; non-standard tile sizes are out of scope.

## Future

- Float-precision variant (`WorldToScreenF`) for sub-pixel rendering if needed.
- Tile-coordinate overload: `WorldToScreenTile(tx, ty int)` that takes tile indices rather than pixel offsets (useful for tilemap cursor highlighting).

## Playtest

**Standalone:** No — requires story 082-iso-phase-scene or later to see visual output.
Until then, verified via unit tests only.
