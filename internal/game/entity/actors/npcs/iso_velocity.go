package gamenpcs

import (
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// screenVelocityToWorld converts a screen-space velocity in pixels per frame
// into a world-space velocity in 1/16 px units. It inverts the projection the
// same way IsoMovementSkill does, so every NPC in this package shares one
// definition of pace.
func screenVelocityToWorld(cfg isometrickit.IsoConfig, sx, sy float64) (vx16, vy16 int) {
	scale := cfg.ScaleOr1()
	aspect := float64(cfg.TileW) / float64(cfg.TileH)
	wx := (sx + aspect*sy) / scale
	wy := (sy - sx/aspect) / scale
	unit := float64(fp16.To16(1))
	return int(math.Round(wx * unit)), int(math.Round(wy * unit))
}
