# SPEC — 079-iso-tilemap-rendering

## Files Changed

| File | Action |
|---|---|
| `internal/engine/render/tilemap/tilemap.go` | add `Orientation string` field + `IsoProjection` struct + `IsoProjection *IsoProjection` field |
| `internal/engine/render/tilemap/tilemap_draw.go` | add `ParseBaseIso`; modify `ParseToImage` to branch on orientation |
| `internal/kit/isometric/projection.go` | add `NewTileProjection(IsoConfig) tilemap.IsoProjection` |
| `internal/engine/render/tilemap/tilemap_draw_iso_test.go` | new tests |

## New types in `internal/engine/render/tilemap/tilemap.go`

```go
// IsoProjection holds the diamond-grid projection parameters used by ParseBaseIso.
// It lives in this package so engine/render/tilemap has no kit dependency.
type IsoProjection struct {
    TileW   int // tile width px
    TileH   int // tile height px
    OriginX int // screen X of world (0,0)
    OriginY int // screen Y of world (0,0)
}
```

Add fields to `Tilemap`:
```go
Orientation   string         `json:"orientation"` // "orthogonal"|"isometric"
IsoProjection *IsoProjection // nil = orthogonal; set by caller before ParseToImage
```

## `ParseBaseIso` signature and logic

```go
func (t *Tilemap) ParseBaseIso(layer *Layer, result *ebiten.Image, proj IsoProjection)

for i, rawID in layer.Data:
    if rawID == 0: continue
    tileID, flipH, flipV, flipD = extractGIDAndFlags(rawID)
    ts = t.findTileset(tileID)
    if ts == nil || ts.EbitenImage == nil: continue

    srcRect = tilesetSourceRect(ts, tileID)
    tile = ts.EbitenImage.SubImage(srcRect)

    op = &ebiten.DrawImageOptions{}
    applyFlips(op, flipH, flipV, flipD, float64(ts.Tilewidth), float64(ts.Tileheight))

    tileX = i % layer.Width
    tileY = i / layer.Width

    // Convert tile grid coords to world pixels (tile-unit × tile size)
    wx := tileX * proj.TileW
    wy := tileY * proj.TileH

    // Project to screen
    halfW := proj.TileW / 2
    halfH := proj.TileH / 2
    sx := proj.OriginX + (wx-wy)*halfW/halfH
    sy := proj.OriginY + (wx+wy)/2

    // Tiles are drawn from top-left; shift up by tile height so tile top aligns
    op.GeoM.Translate(float64(sx), float64(sy - ts.Tileheight))

    result.DrawImage(tile, op)
```

## `ParseToImage` modification

```go
// Before the layer loop, determine draw function:
useIso := t.IsoProjection != nil && t.Orientation == "isometric"

// In the layer loop, replace t.ParseBase(layer, result) with:
if useIso {
    t.ParseBaseIso(layer, result, *t.IsoProjection)
} else {
    t.ParseBase(layer, result)
}
```

## `kit/isometric/projection.go`

```go
import "github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"

// NewTileProjection converts an IsoConfig into the tilemap package's projection
// type. Kit-layer callers use this; engine-layer callers construct IsoProjection directly.
func NewTileProjection(cfg IsoConfig) tilemap.IsoProjection {
    return tilemap.IsoProjection{
        TileW:   cfg.TileW,
        TileH:   cfg.TileH,
        OriginX: cfg.OriginX,
        OriginY: cfg.OriginY,
    }
}
```

## Test triples

### ParseBaseIso — tile (0,0) at proj origin
```
pre:  proj={TileW:64,TileH:32,OriginX:0,OriginY:0}; 1-tile layer, GID=1
      wx=0,wy=0 → sx=0, sy=0 → draw at (0, 0-tileH)
act:  ParseBaseIso called on result image
post: DrawImage called at GeoM translation (0, -tileH)
```
(Verified structurally: use a 1×1 pixel tileset and check pixel colour at expected position.)

### ParseBaseIso — tile (1,0) shifts right+down
```
pre:  proj default; tileX=1,tileY=0
      wx=64, wy=0 → sx=(64-0)*2=128, sy=(64+0)/2=32 → draw at (128, 32-32)=(128,0)
```

### ParseBaseIso — tile (0,1) shifts left+down
```
pre:  proj default; tileX=0,tileY=1
      wx=0, wy=32 → sx=(0-32)*2=-64, sy=(0+32)/2=16 → draw at (-64, 16-32)=(-64,-16)
```

### ParseToImage — orthogonal map unaffected
```
pre:  Tilemap with Orientation="" (default), IsoProjection=nil
act:  ParseToImage
post: ParseBase called; ParseBaseIso never called
```

## Post-conditions
- Existing `TestParseTilemap*` tests pass
- `go test ./internal/engine/render/tilemap/...` exits 0
- No `kit` import in `internal/engine/render/tilemap`
