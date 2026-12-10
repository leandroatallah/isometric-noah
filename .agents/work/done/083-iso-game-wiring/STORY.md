# Story 083 — Isometric Game Wiring (Demo Level)

**Epic:** Isometric Genre
**Status:** done
**Depends on:** 082-iso-phase-scene

## Goal

Wire the isometric scene into `internal/game/` as a runnable demo level. This is
the integration story — it proves the kit layer works end-to-end and gives you a
live scene to iterate on with actual tilemap art.

## Deliverables

### `internal/game/scenes/` (modify)

Register a new isometric scene in `init_scenes.go` / `scene_phase_reboot.go`.

### `internal/game/app/phases_list.go` (modify)

Add an isometric phase entry pointing to a new tilemap asset.

### `assets/tilemap/iso-000.tmj` (new — provided by you)

A minimal Tiled isometric map (diamond grid, 64×32 tiles). Placeholder until you
provide real art: a flat ground layer is sufficient. The file must have:
- `"orientation": "isometric"`
- A `PlayerStart` object layer with one object
- At least one tile layer

### `internal/game/entity/actors/` (new sub-package or file)

A minimal isometric player using `kit/actors/isometric.NewIsoCharacter` and an
existing sprite (repurpose `climber.json` or `cody.json` for initial wiring;
proper iso sprites come later).

### Tilemap placeholder (optional)

If no tilemap is available yet, generate a code-side 10×10 flat grid using solid
color tiles so the scene is runnable without art assets.

## Acceptance Criteria

- [x] `go run main.go` launches and the isometric scene is accessible from the menu
      (or auto-loaded as a boot scene for the demo)
- [x] Player moves in WASD with correct iso visual axes
- [x] Tilemap renders with diamond-grid projection
- [x] No existing scene (menu, platformer phase) is broken
- [x] `go test ./...` passes

## Notes

- This story intentionally uses placeholder art. The goal is a runnable integration,
  not a polished level.
- If the tilemap is not ready when this story starts, implement the procedural
  placeholder (solid-color tiles drawn directly in the scene's `Draw` method)
  behind a build flag or config option, and wire real assets when available.
- Story is marked done when the scene runs without panic and movement + rendering
  are visually correct.
