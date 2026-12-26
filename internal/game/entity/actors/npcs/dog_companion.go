package gamenpcs

import (
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

const (
	// DogFollowSpeed is the companion's pace on the horizontal screen axis, in
	// pixels per frame. It is a little above Noah's 1.45 so the dog can catch
	// up after it stopped to wait.
	DogFollowSpeed = 1.7

	// DogFollowStartRange is the world-pixel gap between the dog and Noah at
	// which the dog starts to walk. It works as a leash: the dog waits at its
	// spot until Noah is this far away.
	DogFollowStartRange = 160

	// DogFollowStopRange is the world-pixel gap at which the dog stops walking,
	// so it stands beside Noah instead of on top of him. It is smaller than
	// DogFollowStartRange so the dog does not flicker near one threshold.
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
// walks toward a target actor once the target gets far enough away. Steering
// sets the body velocity in world space before the shared character update
// runs, so the movement transition handler switches between Idle and Walking
// for us and the 8-way facing resolves from the same velocity as the walk
// animation.
type DogCompanion struct {
	*isoactor.IsoCharacter
	cfg        isometrickit.IsoConfig
	speed      float64
	startRange float64
	stopRange  float64
	moving     bool
	target     func() (FollowTarget, bool)
	species    animals.SpeciesID
	role       animals.Role
}

// SpeciesID returns the roster species this companion belongs to.
func (d *DogCompanion) SpeciesID() animals.SpeciesID {
	if d == nil {
		return ""
	}
	return d.species
}

// Role returns the shared utility role this companion carries.
func (d *DogCompanion) Role() animals.Role {
	if d == nil || d.role == "" {
		return animals.RoleNone
	}
	return d.role
}

// HasRole reports whether the companion carries the requested role.
func (d *DogCompanion) HasRole(role animals.Role) bool {
	return d != nil && d.Role() == role
}

// Update steers toward the target, then advances the character. The dog
// stays out of tree patches so it does not walk between trunks.
func (d *DogCompanion) Update(space body.BodiesSpace) error {
	prevX, prevY := d.GetPositionMin()
	d.steer()
	if err := d.IsoCharacter.Update(space); err != nil {
		return err
	}
	curX, curY := d.GetPositionMin()
	if !canAnimalOccupy(space, d, curX, curY) {
		d.SetPosition(prevX, prevY)
		d.RefreshCollisions()
	}
	return nil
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

// SetFollowRanges sets the world-pixel gaps that start and stop the follow and
// clears the latch, so the dog waits for Noah to get away again. Values that
// are not positive, or that invert the leash, restore the defaults.
func (d *DogCompanion) SetFollowRanges(start, stop float64) {
	if start <= 0 || stop <= 0 || start < stop {
		start, stop = DogFollowStartRange, DogFollowStopRange
	}
	d.startRange = start
	d.stopRange = stop
	d.moving = false
}

// FollowRanges returns the world-pixel gaps that start and stop the follow.
func (d *DogCompanion) FollowRanges() (start, stop float64) {
	return d.startRange, d.stopRange
}

// Following reports whether the dog is walking toward the target now.
func (d *DogCompanion) Following() bool {
	return d.moving
}

// steer sets the body velocity toward the target while the leash says the dog
// should walk, and stops it otherwise.
func (d *DogCompanion) steer() {
	if d.Immobile() {
		d.stand()
		return
	}
	target, ok := d.Target()
	if !ok || target == nil {
		d.stand()
		return
	}

	dx, dy := d.gapTo(target)
	if !d.updateFollowLatch(math.Hypot(dx, dy)) {
		d.stand()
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
	vx16, vy16 := screenVelocityToWorld(d.cfg, sx/mag*d.speed, sy/mag*d.speed)
	d.SetVelocity(vx16, vy16)
}

// gapTo returns the world-space vector from the dog's foot anchor to the
// target's foot anchor.
func (d *DogCompanion) gapTo(target FollowTarget) (dx, dy float64) {
	tx, ty := footAnchor(target)
	ox, oy := footAnchor(d)
	return float64(tx - ox), float64(ty - oy)
}

// updateFollowLatch applies the leash and returns true while the dog walks.
// The walk starts when the gap reaches the start range and holds until the gap
// closes to the stop range. The latch makes the rule repeat every time Noah
// comes close and walks away again.
func (d *DogCompanion) updateFollowLatch(gap float64) bool {
	if d.moving {
		if gap <= d.stopRange {
			d.moving = false
		}
		return d.moving
	}
	if gap >= d.startRange {
		d.moving = true
	}
	return d.moving
}

// stand clears the follow latch and the body motion, so the character falls
// back to Idle.
func (d *DogCompanion) stand() {
	d.moving = false
	d.halt()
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
