# Epic: Isometric Genre

> **Status:** Foundation complete. Game-specific work now lives in the
> [Isometric Noah — MVP](../isometric-noah/EPIC.md) epic.

## Goal

Add a 2D classic diamond-grid isometric genre to the framework, following the
Bastion/Hades reference style. WASD movement in world XY space, visually projected
onto a 45° diamond grid. All existing genres (platformer, top-down, beat-em-up)
are unaffected.

## Coordinate Model

```
World:  (wx, wy)  — flat 2D pixel space, physics runs here, fp16 internally
Screen: (sx, sy)  — visual projection, only used for rendering and input hit-testing

Projection (IsoConfig; default 64×32 tiles, origin (0, 0)):
  aspect = (TileW/2) / (TileH/2)        // 2 for 64×32
  sx = OriginX + (wx - wy) * aspect
  sy = OriginY + (wx + wy) / 2 - altitude

Inverse (altitude = 0):
  dX = (sx - OriginX) / aspect
  dY = (sy - OriginY) * 2
  wx = (dY + dX) / 2
  wy = (dY - dX) / 2
```

Integer arithmetic: `ScreenToWorld` is exact only when world coords are even
(`(wx+wy)` and `(wx-wy)*aspect` must divide without remainder). Entities store
fp16 positions; convert with `fp16.From16` before projecting.

Altitude (Z axis): available from the existing altitude system. First version is
flat (single ground plane). Elevation gates can extend it later via the existing
`DepthLaneBody` pattern.

## Acceptance Criteria

- Isometric tilemap (Tiled `.tmj`, `"orientation": "isometric"`) renders correctly
  with the diamond-grid projection
- WASD moves the player in world XY; visual movement follows the projected axes
- Draw order is correct (painter's algorithm: sort by `worldX + worldY`)
- `kit/isometric` provides `WorldToScreen` and `ScreenToWorld` transforms, fully
  unit-tested without Ebiten
- A new `GenreIsometric` constant exists in `kit/scenes/phases/genres.go`
- An isometric kit scene (`kit/scenes/phases/isometric`) works analogously to the
  beat-em-up scene
- All existing genres pass regression tests unchanged

## Child Stories

| Story | Status | Notes |
|---|---|---|
| `078-iso-coordinate-math` | done | `internal/kit/isometric/coords.go` — projection math + unit tests |
| `079-iso-tilemap-rendering` | done | `Orientation` field + `ParseBaseIso` in `engine/render/tilemap` |
| `080-iso-movement-skill` | done | `internal/kit/skills/iso_move.go` — WASD with iso axis remapping |
| `081-iso-character-archetype` | done | `internal/kit/actors/isometric/` — `IsoCharacter` wrapping engine Character |
| `082-iso-phase-scene` | done | `internal/kit/scenes/phases/isometric/` — full scene wiring |
| `083-iso-game-wiring` | done | `internal/game/scenes/phases/isometric/` + `assets/tilemap/iso-000.tmj` demo level |

## Out of Scope (first version)

- Elevation / multi-floor collision gating (use flat AABB; extend later via `DepthLaneBody`)
- Animated tile rendering
- Click-to-move (can be added later using existing `ClickToMoveSkill`)
- Isometric lighting or shadows beyond existing shadow component

## Decisions

- **Tile size default**: 64×32 px per tile (configurable via `IsoConfig`)
- **World units**: pixels, stored as fp16 — same convention as all other genres; no tile-unit abstraction
- **Physics**: reuse `BeatEmUpMovementModel` unmodified; `IsoMovementSkill` only remaps WASD to world XY axes
- **Rendering separation**: iso rendering goes in `kit/isometric` + minimal extension to `engine/render/tilemap`; engine layer unchanged beyond the `Orientation` field
- **Collision**: flat 2D AABB in world space — the visual projection is irrelevant to physics
