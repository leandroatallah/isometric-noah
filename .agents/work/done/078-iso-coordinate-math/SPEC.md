# SPEC — 078-iso-coordinate-math

## Package
`internal/kit/isometric` — no Ebiten import allowed.

## Types

```go
type IsoConfig struct {
    TileW   int // tile width px (default 64)
    TileH   int // tile height px (default 32)
    OriginX int // screen X of world (0,0)
    OriginY int // screen Y of world (0,0)
}

func DefaultIsoConfig() IsoConfig // TileW=64, TileH=32, OriginX=0, OriginY=0
```

## Functions

### WorldToScreen `[AC-1][AC-2][AC-3]`
```
func (c IsoConfig) WorldToScreen(wx, wy, altitude int) (sx, sy int)

halfW := c.TileW / 2  // 32 for default
halfH := c.TileH / 2  // 16 for default
sx = c.OriginX + (wx-wy)*halfW/c.TileH   // general: scale by halfW/halfH
sy = c.OriginY + (wx+wy)*halfH/c.TileW - altitude
```

Derivation for 64×32 (halfW=32, halfH=16):
  sx = OriginX + (wx-wy)*32/32  → OriginX + (wx-wy)
  sy = OriginY + (wx+wy)*16/64 - alt → OriginY + (wx+wy)/4 - alt

Wait — correct general formula using aspect ratio:
  halfW = TileW/2, halfH = TileH/2
  sx = OriginX + (wx - wy) * halfW / halfH   [scales by tile aspect]
  sy = OriginY + (wx + wy) / 2               [always /2 for diamond]
  sy -= altitude

For 64×32: halfW/halfH = 32/16 = 2, so sx = OriginX + (wx-wy)*2, sy = OriginY + (wx+wy)/2 - alt.

**Canonical implementation:**
```go
func (c IsoConfig) WorldToScreen(wx, wy, altitude int) (sx, sy int) {
    halfW := c.TileW / 2
    halfH := c.TileH / 2
    sx = c.OriginX + (wx-wy)*halfW/halfH
    sy = c.OriginY + (wx+wy)/2 - altitude
    return
}
```

### ScreenToWorld `[AC-2]`
```
func (c IsoConfig) ScreenToWorld(sx, sy int) (wx, wy int)

// Inverse of WorldToScreen at altitude=0:
// sx - OriginX = (wx-wy) * halfW/halfH  → let dX = (sx-OriginX)*halfH/halfW
// sy - OriginY = (wx+wy) / 2            → let dY = (sy-OriginY)*2
// wx = (dY + dX) / 2
// wy = (dY - dX) / 2

halfW := c.TileW / 2
halfH := c.TileH / 2
dX := (sx - c.OriginX) * halfH / halfW
dY := (sy - c.OriginY) * 2
wx = (dY + dX) / 2
wy = (dY - dX) / 2
```

### IsoDepth `[AC-4]`
```go
func IsoDepth(wx, wy int) int { return wx + wy }
```

## Test Triples `[AC-1..5]`

### WorldToScreen — origin
```
pre:  cfg = DefaultIsoConfig()
act:  sx, sy = cfg.WorldToScreen(0, 0, 0)
post: sx == 0, sy == 0
```

### WorldToScreen — positive wx
```
pre:  cfg = DefaultIsoConfig()
act:  sx, sy = cfg.WorldToScreen(2, 0, 0)
post: sx == 4, sy == 1    // (2-0)*2=4, (2+0)/2=1
```

### WorldToScreen — positive wy
```
pre:  cfg = DefaultIsoConfig()
act:  sx, sy = cfg.WorldToScreen(0, 2, 0)
post: sx == -4, sy == 1   // (0-2)*2=-4, (0+2)/2=1
```

### WorldToScreen — altitude shifts sy only
```
pre:  cfg = DefaultIsoConfig(); alt=5
act:  sx0,sy0 = cfg.WorldToScreen(2,2,0); sx1,sy1 = cfg.WorldToScreen(2,2,5)
post: sx0 == sx1; sy1 == sy0 - 5
```

### WorldToScreen — custom origin
```
pre:  cfg = IsoConfig{TileW:64,TileH:32,OriginX:100,OriginY:50}
act:  sx, sy = cfg.WorldToScreen(0, 0, 0)
post: sx == 100, sy == 50
```

### ScreenToWorld — round-trip
```
pre:  cfg = DefaultIsoConfig(); inputs = {(0,0),(4,1),(-4,1),(0,2),(10,0)}
act:  for each (wx,wy): sx,sy = WorldToScreen(wx,wy,0); rx,ry = ScreenToWorld(sx,sy)
post: rx == wx, ry == wy  (integer round-trip; use even coords to avoid integer truncation)
```

### IsoDepth — ordering
```
pre:  a=(0,0), b=(1,0), c=(0,1), d=(1,1)
act:  da=IsoDepth(0,0); db=IsoDepth(1,0); dc=IsoDepth(0,1); dd=IsoDepth(1,1)
post: da < db; da < dc; db == dc; dd > db
```

## Post-conditions
- Package has zero imports from `github.com/hajimehoshi/ebiten/v2`
- `go test ./internal/kit/isometric/...` exits 0
- Round-trip holds for all world coords divisible by 2 (integer arithmetic; document the even-coord constraint)
