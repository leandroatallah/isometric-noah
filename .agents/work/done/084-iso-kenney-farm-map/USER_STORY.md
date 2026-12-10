# 084-iso-kenney-farm-map

## As a game developer

## I want to load and play the Kenney isometric farm sample map (external
image-collection tileset) in the isometric demo

## So that the isometric genre is validated against a real Tiled asset with tall
sprites, layer offsets, and large tiles

## Acceptance Criteria
- [x] `LoadTilemap` resolves external TSX tilesets, including image-collection tilesets
- [x] Layer `offsetx`/`offsety` are parsed and applied when rendering
- [x] Isometric rendering uses Tiled cell anchoring (bottom-left) and supports tall tile images
- [x] Isometric canvas is cropped/allocated from painted bounds, not map grid extents
- [x] `IsoConfig` supports a screen `Scale`
- [x] World↔screen projection matches Tiled diamond math
- [x] Demo phase uses the Kenney farm map via `assets/tilemap/kenney-isometric-farm/`
- [x] `go test ./...` passes and `golangci-lint run ./...` reports 0 issues
