# 078-iso-coordinate-math

## As a...
A game developer building an isometric game with this framework,

## I want...
A pure-math package `kit/isometric` that converts between world pixel coordinates and isometric screen coordinates, with no Ebiten dependency,

## So that...
All isometric rendering and input hit-testing can be built on a single, well-tested coordinate foundation without coupling to any game framework type.

## Acceptance Criteria
- [ ] `IsoConfig` struct holds tile size and screen origin; `DefaultIsoConfig()` returns 64×32 tiles at origin (0,0)
- [ ] `WorldToScreen(wx, wy, altitude int) (sx, sy int)` converts world pixels to screen pixels using the diamond formula
- [ ] `ScreenToWorld(sx, sy int) (wx, wy int)` is the inverse of `WorldToScreen` on the ground plane (altitude=0)
- [ ] Altitude shifts `sy` by `-altitude`; `sx` is unaffected
- [ ] `IsoDepth(wx, wy int) int` returns `wx + wy` as the painter's-algorithm sort key
- [ ] No `github.com/hajimehoshi/ebiten/v2` import in the package
- [ ] All tests pass: `go test ./internal/kit/isometric/...`
