# 079-iso-tilemap-rendering

## As a...
A game developer building an isometric level with this framework,

## I want...
The tilemap renderer to understand Tiled's `"orientation": "isometric"` field and place tiles using the diamond projection formula,

## So that...
I can create levels in Tiled with isometric orientation and have them render correctly in-game without touching orthogonal maps.

## Acceptance Criteria
- [ ] `Tilemap.Orientation` field is populated from the `.tmj` JSON `"orientation"` key
- [ ] `ParseBaseIso(layer, result, proj)` draws tiles at diamond-projected screen positions
- [ ] `ParseToImage` calls `ParseBaseIso` automatically when `Tilemap.IsoProjection` is set and orientation is `"isometric"`; falls back to `ParseBase` otherwise
- [ ] `IsoProjection` struct lives in the `tilemap` package (no kit import in engine)
- [ ] `kit/isometric` exposes `NewTileProjection(cfg IsoConfig) tilemap.IsoProjection` for kit-layer callers
- [ ] A new `ParseBaseIso` test covers: tile (0,0) at origin, tile (1,0) offset right+down, tile (0,1) offset left+down
- [ ] All existing tilemap tests pass unchanged
