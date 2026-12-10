# NOTES — 079-iso-tilemap-rendering

## Design Choices

**Layer violation avoided.** `engine/render/tilemap` must not import `kit`. The projection parameters are needed in both places. Solution: define `IsoProjection` in the `tilemap` package (a plain struct, no logic). `kit/isometric` imports `tilemap` and provides `NewTileProjection(IsoConfig) tilemap.IsoProjection` for kit-layer callers. This keeps the struct in one place without a layering violation.

**`IsoProjection` on `Tilemap` vs passed per-call.** Stored as a pointer on `Tilemap` so `ParseToImage` (called without arguments) can branch automatically. The scene sets `tilemap.IsoProjection = &proj` once after loading, then calls `Image()` normally.

**Tile Y offset.** In Tiled's isometric export, tile sprites are drawn from their bottom-left anchor (Tiled convention). The `sy - ts.Tileheight` shift in `ParseBaseIso` aligns the visual tile top to the computed screen Y. This matches Tiled's own renderer behaviour.

**Map size for isometric.** An N×M isometric map needs a larger canvas than `N*TileW × M*TileH` because tiles fan out in a diamond. `ParseToImage` currently sizes the canvas as `layer.Width*Tilewidth × layer.Height*Tileheight`. For isometric maps this will clip edges; the scene should provide a larger off-screen canvas or use a render target sized to the diamond extents. First version accepts this limitation — real maps will be sized appropriately.

## Risks

- Tiles near the diamond edges may be partially clipped by the fixed-size canvas. Acceptable for first version.
- `ParseBaseIso` pre-renders to a static image just like `ParseBase`; animated tiles are not supported (out of scope for the epic).

## Future

- Dynamic canvas sizing based on map diamond extents: `(W+H)*halfW × (W+H)*halfH`
- Tile z-layer ordering for objects taller than one tile (buildings, trees)

## Playtest

**Standalone:** No — requires story 082-iso-phase-scene to wire into a runnable scene.
Verified via unit tests only until then.
