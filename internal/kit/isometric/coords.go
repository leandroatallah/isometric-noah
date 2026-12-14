// Package isometric provides coordinate math for a classic diamond-grid
// isometric projection. It has no dependency on any game framework; all
// functions operate on plain integers (pixel coordinates).
//
// # Coordinate model
//
// World space: flat 2D pixel grid. Physics and game logic run here. One tile
// spans TileW pixels along world X and TileH pixels along world Y, so tile
// (col, row) has its top corner at world (col*TileW, row*TileH).
//
// Screen space: projected pixel positions used only for rendering. The
// projection matches Tiled's isometric renderer:
//
//	sx = OriginX + (wx/TileW - wy/TileH) * (TileW/2) * Scale
//	sy = OriginY + (wx/TileW + wy/TileH) * (TileH/2) * Scale - altitude*Scale
//
// For the standard 64×32 tile and Scale = 1, tile (1,0) moves (+32, +16) on
// screen and tile (0,1) moves (-32, +16).
//
// # Integer arithmetic
//
// Positions are integers. Screen coordinates are rounded to the nearest pixel,
// so very small world deltas can quantize to the same screen pixel. Use a
// larger Scale to render the world at a smaller (zoomed-out) size.
package isometric

import "math"

// IsoConfig holds the projection parameters for a classic diamond-grid view.
type IsoConfig struct {
	TileW   int     // tile width in pixels (default 64)
	TileH   int     // tile height in pixels (default 32)
	OriginX int     // screen X that corresponds to world (0, 0)
	OriginY int     // screen Y that corresponds to world (0, 0)
	Scale   float64 // screen scale; 0 and 1 both mean native size
}

// DefaultIsoConfig returns a configuration for 64×32 pixel tiles with the
// screen origin at (0, 0) and native scale.
func DefaultIsoConfig() IsoConfig {
	return IsoConfig{TileW: 64, TileH: 32}
}

// ScaleOr1 returns the configured scale, treating zero as 1.
func (c IsoConfig) ScaleOr1() float64 {
	if c.Scale <= 0 {
		return 1
	}
	return c.Scale
}

// WorldToScreenF is the floating-point projection used for sub-pixel rendering.
// WorldToScreen rounds this value to the nearest pixel.
func (c IsoConfig) WorldToScreenF(wx, wy, altitude float64) (sx, sy float64) {
	if c.TileW == 0 || c.TileH == 0 {
		return wx, wy - altitude
	}
	scale := c.ScaleOr1()
	u := wx / float64(c.TileW)
	v := wy / float64(c.TileH)
	sx = float64(c.OriginX) + (u-v)*float64(c.TileW)/2*scale
	sy = float64(c.OriginY) + (u+v)*float64(c.TileH)/2*scale - altitude*scale
	return
}

// WorldToScreen converts a world-space pixel position (wx, wy) and an altitude
// (pixels above the ground plane) to screen-space pixel coordinates.
//
// altitude raises the entity visually upward on screen (decreases sy).
func (c IsoConfig) WorldToScreen(wx, wy, altitude int) (sx, sy int) {
	fx, fy := c.WorldToScreenF(float64(wx), float64(wy), float64(altitude))
	return int(math.Round(fx)), int(math.Round(fy))
}

// ScreenToWorld converts screen-space pixel coordinates back to world-space
// pixel coordinates, assuming altitude = 0 (ground plane).
//
// The inverse is exact when the screen point corresponds exactly to a world
// pixel at the configured scale; rounding otherwise quantizes to the nearest
// world pixel.
func (c IsoConfig) ScreenToWorld(sx, sy int) (wx, wy int) {
	if c.TileW == 0 || c.TileH == 0 {
		return sx, sy
	}
	scale := c.ScaleOr1()
	px := (float64(sx) - float64(c.OriginX)) / scale
	py := (float64(sy) - float64(c.OriginY)) / scale
	u := px/float64(c.TileW) + py/float64(c.TileH)
	v := py/float64(c.TileH) - px/float64(c.TileW)
	return int(math.Round(u * float64(c.TileW))), int(math.Round(v * float64(c.TileH)))
}

// ScreenVectorFromWorld returns the screen-space direction of a world-space
// vector (wx, wy). Screen X grows to the right and screen Y grows downward.
// The origin and the scale shift and resize the result but never change its
// direction, so they are ignored.
func (c IsoConfig) ScreenVectorFromWorld(wx, wy float64) (sx, sy float64) {
	if c.TileW == 0 || c.TileH == 0 {
		return wx, wy
	}
	u := wx / float64(c.TileW)
	v := wy / float64(c.TileH)
	return (u - v) * float64(c.TileW) / 2, (u + v) * float64(c.TileH) / 2
}

// IsoDepth returns the painter's-algorithm sort key for an entity at world
// position (wx, wy). Entities with a lower key are drawn first (behind).
//
// For diamond-grid isometric, the correct depth order is wx + wy: entities
// further toward the bottom of the screen (higher sum) are drawn on top.
func IsoDepth(wx, wy int) int {
	return wx + wy
}
