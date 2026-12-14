# ADR-010 — Isometric Projection in Kit, Physics in World Space

## Quick Reference

- **When to cite:** Changing isometric projection, movement, rendering, or input
  hit-testing.
- **Key constraint:** Physics and game logic run in flat world XY. Screen
  projection is a render-time concern.
- **DO:** Put projection math in `internal/kit/isometric`; sort drawables with
  `draworder.SortByIsoDepth`.
- **DON'T:** Run collision in screen space; bake tile dimensions into game or
  engine packages; use projected coordinates for gameplay state.

## Status

Accepted (implemented by stories `078`–`084`)

## Context

The framework originally supported platformer and beat-em-up genres whose
screen-space Y axis carried gameplay meaning (gravity, altitude, depth lanes).
An isometric game needs a diamond-grid visual projection, but its physics,
resource placement, animal pathing, and puzzle triggers are easier to reason
about on a flat world plane.

Coupling physics to the projection would make collision shapes diamond-shaped,
complicate fixed-point math, and make tests depend on rendering parameters.
Coupling projection to the engine would force every genre to know about
isometric tiles.

## Decision

- **World space is canonical.** Bodies, actors, items, resources, and triggers
  store positions in flat `(x, y)` world pixels, using fp16 internally. Physics,
  collision, and AI run in this space.
- **Screen space is a projection.** `internal/kit/isometric` converts world
  positions to screen positions for drawing and converts pointer positions back
  for hit-testing.
- **Tile geometry is configuration.** `IsoConfig` carries `TileW`, `TileH`,
  origin, and scale. Game code supplies the config for its Tiled map; no package
  hardcodes 64×32.
- **Depth is a world-space key.** Draw order uses `IsoDepth(wx, wy) = wx + wy`,
  implemented by `draworder.SortByIsoDepth`. Sprites draw upright (billboard)
  at their projected foot anchor.
- **Isometric assembly lives in kit.** `kit/actors/isometric`,
  `kit/scenes/phases/isometric`, and `kit/skills` compose the engine; the game
  layer only wires the player, map, and rules.
- **Tiled object coordinates convert at read time.** Tiled stores isometric
  object positions and rectangle sizes on a square grid measured in tile
  heights. `engine/render/tilemap` scales object X and width by
  `Tilewidth/Tileheight` (and leaves Y unchanged) before producing world-space
  spawn points or collision bodies. Object obstacles without a `body_id`
  property also take the unique Tiled object ID, because the physics space keys
  bodies by ID.
- **Tile images share the world-space projection.** Tiled anchors an isometric
  tile image's bottom-left half a tile left of the cell coordinate, so its top
  vertex lands on the projected cell vertex. The tilemap renderer uses the same
  anchor, keeping floor tiles, walls, actor sprites, and collision debug boxes
  on the same diamond. Debug boxes project their world-space edges and then run
  them through the camera transform (not a fixed top-left subtraction), so they
  follow camera pan, zoom, and rotation.

## Consequences

- Projection changes cannot regress physics tests.
- Isometric rendering can be unit-tested without a GPU by testing coordinate
  transforms, depth keys, and draw-order sorting.
- Elevation must be modelled explicitly (altitude or future depth-lane
  extension), not inferred from screen Y.
- Screen-space input needs an inverse projection; tests must account for
  integer quantization.
- Other genres remain unaffected because the engine has no isometric
  dependency.

## References

- `internal/kit/isometric/coords.go` — projection and inverse projection.
- `internal/kit/scenes/phases/isometric/scene.go` — draw pipeline and camera.
- `internal/engine/render/draworder/` — iso depth sorting.
- Stories `078-iso-coordinate-math` through `084-iso-kenney-farm-map`.
