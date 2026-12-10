# SPEC — 082-iso-phase-scene

## Package
`internal/kit/scenes/phases/isometric` (`isometricphasescene`)

## Decision: compose, don't duplicate

The beat-em-up phase scene is ~870 lines (pause menu, sequences, goals, death,
tilemap lifecycle). Duplicating it for one draw-order change is unacceptable, so
the isometric scene **embeds** `*beatemupphasescene.BeatemupPhaseScene` and
replaces only the genre-specific parts through small, documented hooks added to
the beat-em-up scene (defaults unchanged):

| Hook | Purpose |
|---|---|
| `SortBodies func([]body.Collidable) []body.Collidable` | painter order; iso installs `draworder.SortByIsoDepth` |
| `SetBodyDrawer(func(*ebiten.Image, body.Collidable) bool)` | per-body draw; return `true` when handled |
| `SetShadowDrawer(func(*ebiten.Image, []body.Collidable))` | projected ground shadows |
| `BeforeCameraUpdate func()` | retarget camera in screen space each frame |
| `Camera() *enginecamera.Controller` | camera access after `OnStart` |
| `TilemapScene() *scene.TilemapScene` | tilemap access for `IsoProjection` install |

`fullDraw` now honours the body/shadow hooks for every body (not just actors).
With nil hooks the beat-em-up behaviour is byte-for-byte the same.

## Files

| File | Action |
|---|---|
| `internal/kit/scenes/phases/genres.go` | modify — add `GenreIsometric` |
| `internal/engine/render/draworder/draworder.go` | modify — `SortByIsoDepth` (key `x16+y16`) |
| `internal/kit/render/shadow/shadow.go` | modify — `DrawAt` (draw precomputed bounds) |
| `internal/kit/scenes/phases/beatemup/scene.go` | modify — extension hooks above |
| `internal/kit/actors/isometric/isometric_character.go` | fix — `ScreenPosition` used `GetPositionMin` (altitude already subtracted) and applied altitude twice; now uses `GetPosition16` + `fp16.From16` |
| `internal/kit/scenes/phases/isometric/options.go` | new — `Player`, `Options`, `NewWithOptions` |
| `internal/kit/scenes/phases/isometric/scene.go` | new — `IsoPhaseScene` |
| `internal/kit/scenes/phases/isometric/scene_test.go` | new — projection, order, camera, shadow, items |
| `internal/kit/scenes/phases/isometric/options_test.go` | new — validation/defaults |
| `internal/kit/scenes/phases/isometric/scene_internal_test.go` | new — `applyIsoProjection` |

## Rendering model

- Physics/collision is unchanged flat world XY.
- Projection is affine, so each sprite is **translated** by
  `ScreenPosition() - GetPositionMin()`; sprites stay upright (billboard).
- Depth key is `wx + wy` (`SortByIsoDepth`, stable sort).
- Shadows project the ground-plane foot center (`ComputeBounds` + altitude),
  then draw through the camera.
- Camera is fixed-center and follows the player's projected position; world
  bounds are cleared (projected-extent clamping is in the epic parking lot).
- On `OnStart`, a tilemap with `"orientation": "isometric"` receives
  `isometric.NewTileProjection(cfg)` when it has none, enabling `ParseBaseIso`.

## Test triples

### Draw order — `[AC-2]`
```
pre:  bodies near(0,0), mid(0,50), far(100,0) inserted far,near,mid
act:  scene.Draw(headless)
post: draw calls == [near, mid, far]
```

### Camera follows projected position — `[AC-3]`
```
pre:  player world (100,100), DefaultIsoConfig → projected (0,100)
act:  OnStart()
post: camera not following; center == (0,100)
```

### Camera tracks each frame — `[AC-3]`
```
pre:  player moved to world (200,40)
act:  BeforeCameraUpdate()
post: center == player.ScreenPosition()
```

### Shadows projected — `[AC-4]`
```
pre:  airborne body world anchor (60,40), size 16×16, alt 10
act:  scene.Draw with shadow oval drawer spy
post: oval center == cfg.WorldToScreen(68, 56, 0)
```

### Items / unknown bodies / nil options
```
pre:  removable item, plain collidable, body with nil ImageOptions
post: item drawn once, removed item skipped, unknown body ignored, no panic
```

### Tilemap projection install — `[AC-1]`
```
pre:  Tilemap{Orientation:"isometric"} (and orthogonal / preconfigured / nil)
act:  applyIsoProjection(tm, cfg)
post: true + projection set only for the unconfigured iso map
```

### Genre constant — `[AC-5]`
```
pre:  GenrePlatformer, GenreBeatemup, GenreIsometric
post: all distinct, none zero
```

## Post-conditions
- `go test ./...` exits 0
- `golangci-lint run` on touched packages: 0 issues
- `internal/kit/scenes/phases/isometric` coverage: 93.3%
