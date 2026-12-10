# SPEC — 084-iso-kenney-farm-map

## Goal
Make the Kenney "Isometric Miniature Farm" Tiled sample usable by the isometric
demo. The map is a real Tiled asset: external TSX tileset, image-collection
tiles (256×512 canvases on a 256×128 grid), a raised layer offset, and sprites
taller than one tile.

## Assets
Moved into `assets/tilemap/kenney-isometric-farm/`:

| File | Purpose |
|---|---|
| `kenney-isometric-farm.tmj` | 60×32 isometric map, `Sample.tsx` tileset |
| `Sample.tsx` | external image-collection tileset (local ids 12–22) |
| `Sprites/*.png` | one 256×512 sprite per tile (CC0, Kenney) |

Changes to the map:

- added `PlayerStart` object layer at world `(8048, 2112)` — body foot lands on
  tile `(31, 16)`'s diamond center;
- added empty `Obstacles` and `Endpoint` object layers so the phase start path
  does not log missing-layer warnings.

## Engine changes

### `internal/engine/render/tilemap`

- `Tileset.Source` + external TSX loader (`tileset_external.go`), supporting:
  - grid tilesets (`<image>`), and
  - image-collection tilesets (`<tile><image>`), stored in `Tileset.TileImages`.
- `Layer.OffsetX/OffsetY` from `offsetx`/`offsety`.
- `IsoProjection.Scale` (0/1 = native) and `ScaleOr1`.
- `tilesetGraphics` centralises tile lookup for grid and collection tilesets.
- `ParseToImage` iso path:
  - `isoBounds` walks painted tiles, applies layer offsets and tall-image
    overhang, and returns native bounds;
  - canvas = scaled painted bounds (cropped, not `width*tilewidth`);
  - base `GeoM` translates the cropped image back to its world screen origin so
    camera alignment is preserved (`Reset` restores the base transform).
- `ParseBaseIso`:
  - Tiled cell anchor: image bottom-left at cell bottom-left;
  - depth sort by `x+y` before drawing;
  - draws image collections with their own pixel sizes.
- Canvas sizing is now safe for maps whose projected extent differs from the
  orthogonal grid extent.

### `internal/kit/isometric`

Projection rewritten to Tiled-compatible, scale-aware math:

```
sx = OriginX + (wx/TileW - wy/TileH) * (TileW/2) * Scale
sy = OriginY + (wx/TileW + wy/TileH) * (TileH/2) * Scale - altitude*Scale
```

`ScreenToWorld` is the inverse; results are rounded to nearest pixel.
`NewTileProjection` forwards `Scale`.

### Demo

- `IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}` → one map tile renders as
  64×32 px.
- Phase 3 renamed **Isometric Farm**, tilemap path points at the moved asset.
- Player keeps the cody sprite (32 px, half a screen tile) and existing speed;
  movement is ~1 map tile per second.

## Tests
- external image-collection tileset load (MapFS fixture);
- external grid TSX load;
- missing external tileset error;
- iso bounds with tall image + layer offset;
- iso cropped/scaled canvas;
- coords: Tiled projection, scale, round-trip on tile multiples;
- demo map: orientation, tile size, external tileset (11 images), `PlayerStart`,
  rendered canvas `448×292`.

## Post-conditions
- `go build ./...`, `go test ./...`, `golangci-lint run ./...` clean.
- Old `iso-000.tmj` retained as a small fixture; no phase references it.
