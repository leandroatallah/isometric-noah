// Package isometric provides coordinate math for a classic diamond-grid
// isometric projection. It has no dependency on any game framework; all
// functions operate on plain integers (pixel coordinates).
//
// # Coordinate model
//
// World space: flat 2D pixel grid. Physics and game logic run here.
// Screen space: projected pixel positions used only for rendering.
//
// For a tile of dimensions TileW × TileH, the projection is:
//
//	sx = OriginX + (wx - wy) * (TileW/2) / (TileH/2)
//	sy = OriginY + (wx + wy) / 2 - altitude
//
// For the standard 64×32 tile (TileW/TileH aspect = 2):
//
//	sx = OriginX + (wx - wy) * 2
//	sy = OriginY + (wx + wy) / 2 - altitude
//
// # Integer arithmetic
//
// All values are integers. [ScreenToWorld] is exact only when both wx and wy
// are even (so that (wx+wy) and (wx-wy)*aspect are both divisible without
// remainder). For the default 64×32 config this means world pixel coords
// should be multiples of 2. Entities store positions as fp16; convert with
// fp16.From16 before passing to these functions.
package isometric

// IsoConfig holds the projection parameters for a classic diamond-grid view.
type IsoConfig struct {
	TileW   int // tile width in pixels (default 64)
	TileH   int // tile height in pixels (default 32)
	OriginX int // screen X that corresponds to world (0, 0)
	OriginY int // screen Y that corresponds to world (0, 0)
}

// DefaultIsoConfig returns a configuration for 64×32 pixel tiles with the
// screen origin at (0, 0).
func DefaultIsoConfig() IsoConfig {
	return IsoConfig{TileW: 64, TileH: 32}
}

// WorldToScreen converts a world-space pixel position (wx, wy) and an altitude
// (pixels above the ground plane) to screen-space pixel coordinates.
//
// altitude raises the entity visually upward on screen (decreases sy).
func (c IsoConfig) WorldToScreen(wx, wy, altitude int) (sx, sy int) {
	halfW := c.TileW / 2
	halfH := c.TileH / 2
	sx = c.OriginX + (wx-wy)*halfW/halfH
	sy = c.OriginY + (wx+wy)/2 - altitude
	return
}

// ScreenToWorld converts screen-space pixel coordinates back to world-space
// pixel coordinates, assuming altitude = 0 (ground plane).
//
// The inverse is exact for even world coordinates; odd coordinates may be off
// by one due to integer truncation.
func (c IsoConfig) ScreenToWorld(sx, sy int) (wx, wy int) {
	halfW := c.TileW / 2
	halfH := c.TileH / 2
	dX := (sx - c.OriginX) * halfH / halfW
	dY := (sy - c.OriginY) * 2
	wx = (dY + dX) / 2
	wy = (dY - dX) / 2
	return
}

// IsoDepth returns the painter's-algorithm sort key for an entity at world
// position (wx, wy). Entities with a lower key are drawn first (behind).
//
// For diamond-grid isometric, the correct depth order is wx + wy: entities
// further toward the bottom of the screen (higher sum) are drawn on top.
func IsoDepth(wx, wy int) int {
	return wx + wy
}
