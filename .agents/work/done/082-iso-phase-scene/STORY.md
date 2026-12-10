# Story 082 — Isometric Phase Scene

**Epic:** Isometric Genre
**Status:** done
**Depends on:** 079-iso-tilemap-rendering, 081-iso-character-archetype

## Goal

Create `kit/scenes/phases/isometric/` — the full genre-reusable isometric phase
scene, mirroring `kit/scenes/phases/beatemup/`. Add `GenreIsometric` to
`kit/scenes/phases/genres.go`.

## Deliverables

### `internal/kit/scenes/phases/genres.go` (modify)

```go
const (
    GenrePlatformer phases.Genre = iota + 1
    GenreBeatemup
    GenreIsometric   // NEW
)
```

### `internal/kit/scenes/phases/isometric/options.go`

```go
type Options struct {
    Player      IsoActorEntity
    Enemies     []IsoActorEntity
    Items       []items.ItemEntity
    IsoConfig   isometric.IsoConfig
    // ... same pattern as beatemup Options
}
```

### `internal/kit/scenes/phases/isometric/scene.go`

Mirrors `beatemupphasescene` with these differences:

**Update loop** — identical to beat-em-up (physics runs in world XY).

**Draw loop:**
1. Draw tilemap pre-rendered image (iso projection applied by `ParseBaseIso`).
2. Collect all entities (player + enemies + items).
3. Sort by `isometric.IsoDepth(wx, wy)` using `draworder.SortByIsoDepth` (new
   function in `engine/render/draworder`, or inline — TBD).
4. For each entity, call `entity.ScreenPosition()` and draw at that screen position.
5. Draw shadows at `isoConfig.WorldToScreen(wx, wy, 0)` (ground-projected).
6. Draw UI / HUD on top (no projection applied).

**Camera** — follows `player.ScreenPosition()`, not world position. The existing
`enginecamera` works in screen space so no changes needed.

### `internal/kit/scenes/phases/isometric/scene_test.go`

- Scene constructs and runs `Update` + `Draw` for N frames without panic
- Draw order: entity further down-right (higher IsoDepth) is drawn after entity
  up-left — verify by inspecting draw call order via a mock draw recorder

## Acceptance Criteria

- [x] `GenreIsometric` constant exists and doesn't collide with existing values
- [x] Scene draws tilemap using iso projection
- [x] Entity draw order follows `IsoDepth` (painter's algorithm)
- [x] Camera follows player screen position
- [x] All existing beatemup and platformer scene tests still pass
- [x] New scene tests pass: `go test ./internal/kit/scenes/phases/isometric/...`

## Notes

- `SortByIsoDepth` sort key: for entity at world `(wx, wy)`, key = `wx + wy`.
  This can be a new function in `engine/render/draworder` alongside the existing
  `SortByGroundYAltitude`, or implemented inline in the scene. Keep it in
  `draworder` for reusability.
- The tilemap background is still pre-rendered to a single `*ebiten.Image` (same
  as today). Only dynamic entities need per-frame depth sorting.
- Pause menu, sequence skip, and dialogue integration: carry over from beat-em-up
  scene — do not duplicate, extract shared logic if needed.
