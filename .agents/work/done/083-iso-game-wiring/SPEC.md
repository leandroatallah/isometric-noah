# SPEC — 083-iso-game-wiring

## Goal
Make the isometric genre runnable from the game layer: register a scene, a
phase entry, a tilemap asset, and a minimal player.

## Files

| File | Action |
|---|---|
| `internal/game/scenes/types/types.go` | modify — `SceneIsometricPhase` |
| `internal/game/scenes/phases/router.go` | modify — map `GenreIsometric` |
| `internal/game/scenes/init_scenes.go` | modify — register scene factory |
| `internal/game/app/phases_list.go` | modify — phase ID 3, `assets/tilemap/iso-000.tmj`, `NoGoalType` |
| `internal/game/scenes/phases/isometric/scene.go` | new — `NewIsometricPhaseScene`, demo `IsoConfig` |
| `internal/game/scenes/phases/isometric/player.go` | new — `newIsoPlayer` from cody sprites |
| `internal/game/scenes/phases/isometric/scene_test.go` | new — asset load + iso render |
| `internal/game/scenes/phases/router_test.go` | new — genre → scene mapping |
| `assets/tilemap/iso-000.tmj` | new — 6×6 diamond map, `orientation: isometric`, `PlayerStart` |

## Demo configuration

- `IsoConfig{TileW: 32, TileH: 16, OriginX: 160}` matches Tiled's
  32×16 world tile pitch for this map (world position of tile `(x,y)` is
  `(32x, 16y)`, which is exactly what `ParseBaseIso` feeds the projection).
- Player reuses `assets/entities/player/cody.json` through
  `kit/actors/isometric.NewIsoCharacter` (IsoMovementSkill + beat-em-up physics).
  Combat wiring is intentionally omitted; this story is integration, not polish.
- `PlayerStart` object at world `(80,48)`; body is 32×32 so its foot center lands
  on tile `(3,3)`.
- Phase has `NoGoalType` and no sequence: pure sandbox.

## Access
- `go run main.go -skip-intro` boots phases; `F2` opens the phase overlay and
  lists **Isometric Demo**. Start is also available from the main menu → current
  phase (platformer), then F2 to jump.

## Tests
```
demo tilemap loads:     orientation == "isometric"; PlayerStart == (80,48)
demo tilemap renders:   ParseToImage → 192×96 canvas, no error
router:                 platformer/beatemup/isometric map to distinct scene types; unknown panics
```

## Post-conditions
- `go build ./...` and `go test ./...` pass
- `golangci-lint run` on touched packages: 0 issues
