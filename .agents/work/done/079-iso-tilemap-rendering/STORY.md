# Story 079 — Isometric Tilemap Rendering

**Epic:** Isometric Genre
**Status:** backlog
**Depends on:** 078-iso-coordinate-math

## Goal

Extend `engine/render/tilemap` to render Tiled `.tmj` maps with
`"orientation": "isometric"`. Orthogonal maps are unaffected.

## Deliverables

### `internal/engine/render/tilemap/tilemap.go` (modify)

Add one field to `Tilemap`:
```go
Orientation string `json:"orientation"` // "orthogonal" (default) | "isometric"
```

No other struct changes.

### `internal/engine/render/tilemap/tilemap_draw.go` (modify)

Add `ParseBaseIso(layer *Layer, result *ebiten.Image, cfg isometric.IsoConfig)`.

The iso draw loop maps tile grid coordinates `(tileX, tileY)` to screen via:
```go
sx, sy := cfg.WorldToScreen(tileX * cfg.TileW, tileY * cfg.TileH, 0)
op.GeoM.Translate(float64(sx), float64(sy - ts.Tileheight))
```

Tiles are drawn in row-major order (same as `ParseBase`). Painter's algorithm
sorting is handled at the entity layer, not here — the tilemap background is
pre-rendered to a single `*ebiten.Image` as today.

Modify `ParseToImage` to call `ParseBaseIso` when `t.Orientation == "isometric"`,
and `ParseBase` otherwise.

**Important:** `IsoConfig` is passed by the caller (the scene), not stored on
`Tilemap`. Add an optional `IsoConfig *isometric.IsoConfig` field to `Tilemap`
that `ParseToImage` reads. Nil means orthogonal.

### `internal/engine/render/tilemap/drawing_test.go` (extend)

Add a test: construct a minimal 2×2 isometric layer, call `ParseBaseIso`, verify
that tile (0,0) is drawn at the origin and tile (1,0) is offset right+down.
Use a 1×1 pixel tileset image to keep the test lightweight.

## Acceptance Criteria

- [ ] `Tilemap.Orientation` field is populated correctly from `.tmj` JSON
- [ ] `ParseBaseIso` places tiles using the diamond formula, not the grid formula
- [ ] Existing `ParseBase` / orthogonal path is unchanged
- [ ] Existing tilemap tests all pass
- [ ] New iso rendering test passes

## Notes

- The import path for `IsoConfig` will be
  `github.com/boilerplate/ebiten-template/internal/kit/isometric` — this is an
  `engine` package importing a `kit` package, which violates the layering rule.
  **Resolution:** move `IsoConfig` to `engine/render/isometric` (a new tiny engine
  sub-package, no game-logic dependency), and have `kit/isometric` re-export it.
  Alternatively, duplicate the small struct. Decide at implementation time; the
  simplest clean option is to put the struct in `engine/render/tilemap` itself as
  `TileProjection` and have `kit/isometric` wrap it. Document the decision.
- Tiled's isometric origin: tile (0,0) renders at the top of the diamond, not
  top-left. The `OriginX` in `IsoConfig` should be set to `mapWidth/2` by the scene.
