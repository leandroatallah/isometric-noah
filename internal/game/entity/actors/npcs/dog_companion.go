package gamenpcs

import (
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

const (
	// DogFollowSpeed is the companion's pace on the horizontal screen axis, in
	// pixels per frame. It is a little above Noah's 1.45 so the dog can catch
	// up after it stopped to wait.
	DogFollowSpeed = 1.7

	// DogFollowStopRange is the world-pixel distance at which the dog stops
	// walking, so it stands beside Noah instead of on top of him.
	DogFollowStopRange = 72
)

// FollowTarget is the minimum a companion needs from the actor it follows: the
// body's top-left world position and its size, which together give the foot
// anchor the sprite is drawn on.
type FollowTarget interface {
	GetPositionMin() (x, y int)
	GetShape() body.Shape
}

// DogCompanion is the Noah companion dog. It is an isometric character that
// walks toward a target actor. Steering sets the body velocity in world space
// before the shared character update runs, so the movement transition handler
// switches between Idle and Walking for us and the 8-way facing resolves from
// the same velocity as the walk animation.
type DogCompanion struct {
	*isoactor.IsoCharacter
	cfg       isometrickit.IsoConfig
	speed     float64
	stopRange float64
	target    func() (FollowTarget, bool)
}

// Update steers toward the target, then advances the character.
func (d *DogCompanion) Update(space body.BodiesSpace) error {
	d.steer()
	return d.IsoCharacter.Update(space)
}

// SetTarget installs the actor lookup the dog follows. A nil lookup, or a
// lookup that reports false, leaves the dog standing.
func (d *DogCompanion) SetTarget(lookup func() (FollowTarget, bool)) {
	d.target = lookup
}

// Target reports the actor the dog is following.
func (d *DogCompanion) Target() (FollowTarget, bool) {
	if d.target == nil {
		return nil, false
	}
	return d.target()
}

// SetFollowSpeed overrides the companion's screen-space pace in pixels per
// frame. Non-positive values restore DogFollowSpeed.
func (d *DogCompanion) SetFollowSpeed(pxPerFrame float64) {
	if pxPerFrame <= 0 {
		pxPerFrame = DogFollowSpeed
	}
	d.speed = pxPerFrame
}

// FollowSpeed returns the companion's screen-space pace in pixels per frame.
func (d *DogCompanion) FollowSpeed() float64 {
	return d.speed
}

// steer sets the body velocity toward the target, or stops the dog when there
// is no target or the target is already close enough.
func (d *DogCompanion) steer() {
	if d.Immobile() {
		d.halt()
		return
	}
	target, ok := d.Target()
	if !ok || target == nil {
		d.halt()
		return
	}

	dx, dy := d.gapTo(target)
	if math.Hypot(dx, dy) <= d.stopRange {
		d.halt()
		return
	}

	// The pace is a screen-space speed, so project the world gap first: the
	// dog then moves at the same visual pace whichever way it runs on the
	// diamond grid.
	sx, sy := d.cfg.ScreenVectorFromWorld(dx, dy)
	mag := math.Hypot(sx, sy)
	if mag == 0 {
		d.halt()
		return
	}
	vx16, vy16 := d.worldVelocity(sx/mag*d.speed, sy/mag*d.speed)
	d.SetVelocity(vx16, vy16)
}

// gapTo returns the world-space vector from the dog's foot anchor to the
// target's foot anchor.
func (d *DogCompanion) gapTo(target FollowTarget) (dx, dy float64) {
	tx, ty := footAnchor(target)
	ox, oy := footAnchor(d)
	return float64(tx - ox), float64(ty - oy)
}

// halt clears the body motion so the character falls back to Idle.
func (d *DogCompanion) halt() {
	d.SetVelocity(0, 0)
	d.SetAcceleration(0, 0)
}

// footAnchor returns the world point the sprite is drawn on: the bottom-center
// of the body.
func footAnchor(t FollowTarget) (x, y int) {
	minX, minY := t.GetPositionMin()
	shape := t.GetShape()
	return minX + shape.Width()/2, minY + shape.Height()
}

// worldVelocity converts a screen-space velocity in pixels per frame into a
// world-space velocity in 1/16 px units. It inverts the projection the same way
// IsoMovementSkill does, so both actors share one definition of pace.
func (d *DogCompanion) worldVelocity(sx, sy float64) (vx16, vy16 int) {
	scale := d.cfg.ScaleOr1()
	aspect := float64(d.cfg.TileW) / float64(d.cfg.TileH)
	wx := (sx + aspect*sy) / scale
	wy := (sy - sx/aspect) / scale
	unit := float64(fp16.To16(1))
	return int(math.Round(wx * unit)), int(math.Round(wy * unit))
}
