package gamenpcs

import (
	"image"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
)

// animalKeepOutBody marks a body that defines an animal-only no-enter zone,
// such as a tree patch whose trunks leave walkable gaps for Noah.
type animalKeepOutBody interface {
	AnimalKeepOutRect() (image.Rectangle, bool)
}

type removableBody interface {
	IsRemoved() bool
}

// canAnimalOccupy reports whether an animal body at (x,y) avoids obstructive
// bodies and animal-only keep-out zones.
func canAnimalOccupy(space body.BodiesSpace, self body.Collidable, x, y int) bool {
	if space == nil || self == nil {
		return true
	}
	shape := self.GetShape()
	if shape == nil {
		return true
	}
	candidate := image.Rect(x, y, x+shape.Width(), y+shape.Height())
	for _, other := range space.Bodies() {
		if other == nil || other.ID() == self.ID() {
			continue
		}
		if removed, ok := other.(removableBody); ok && removed.IsRemoved() {
			continue
		}
		if zone, ok := other.(animalKeepOutBody); ok {
			if rect, has := zone.AnimalKeepOutRect(); has && candidate.Overlaps(rect) {
				return false
			}
		}
		if !other.IsObstructive() {
			continue
		}
		for _, rect := range animalCollisionRects(other) {
			if candidate.Overlaps(rect) {
				return false
			}
		}
	}
	return true
}

func animalCollisionRects(b body.Collidable) []image.Rectangle {
	rects := b.CollisionPosition()
	if len(rects) == 0 {
		return []image.Rectangle{b.Position()}
	}
	return rects
}

// moveAnimalPosition clamps the target to map bounds and applies animal-only
// obstacles, sliding along one axis when the full step is blocked.
func moveAnimalPosition(space body.BodiesSpace, b body.Collidable, nx, ny int) (int, int) {
	if b == nil {
		return nx, ny
	}
	x, y := b.GetPositionMin()
	nx, ny = clampBodyPosition(space, b, nx, ny)
	if nx == x && ny == y {
		return x, y
	}
	if canAnimalOccupy(space, b, nx, ny) {
		return nx, ny
	}
	if nx != x && canAnimalOccupy(space, b, nx, y) {
		return nx, y
	}
	if ny != y && canAnimalOccupy(space, b, x, ny) {
		return x, ny
	}
	return x, y
}

// knockBackPosition limits a push on Noah to the map bounds and stops it at
// obstacles, sliding along one axis when the full step is blocked. Animal-only
// zones do not apply, because Noah can walk between trees.
func knockBackPosition(space body.BodiesSpace, b body.Collidable, nx, ny int) (int, int) {
	x, y := b.GetPositionMin()
	nx, ny = clampBodyPosition(space, b, nx, ny)
	for _, p := range []image.Point{{X: nx, Y: ny}, {X: nx, Y: y}, {X: x, Y: ny}} {
		if !entersObstacle(space, b, p.Sub(image.Pt(x, y))) {
			return p.X, p.Y
		}
	}
	return x, y
}

// entersObstacle reports whether moving b by delta overlaps an obstructive body
// that b does not overlap yet. Ignoring current overlaps lets b move out.
func entersObstacle(space body.BodiesSpace, b body.Collidable, delta image.Point) bool {
	if space == nil {
		return false
	}
	rects := animalCollisionRects(b)
	overlaps := func(other image.Rectangle, by image.Point) bool {
		for _, r := range rects {
			if r.Add(by).Overlaps(other) {
				return true
			}
		}
		return false
	}
	for _, other := range space.Bodies() {
		if other == nil || other.ID() == b.ID() || !other.IsObstructive() {
			continue
		}
		if removed, ok := other.(removableBody); ok && removed.IsRemoved() {
			continue
		}
		for _, rect := range animalCollisionRects(other) {
			if overlaps(rect, delta) && !overlaps(rect, image.Point{}) {
				return true
			}
		}
	}
	return false
}

// steppingAnimal is an animal actor that moves by position instead of velocity.
type steppingAnimal interface {
	body.Collidable
	RefreshCollisions()
	FaceWorldVector(dx, dy float64)
}

// stepAnimal walks the animal to (nx,ny) and turns its sprite along the step.
// Animals moved by position have no velocity, so the direction resolver cannot
// turn them. Resets that teleport an animal must use SetPosition instead. It
// reports whether the animal moved.
func stepAnimal(b steppingAnimal, nx, ny int) bool {
	x, y := b.GetPositionMin()
	if nx == x && ny == y {
		return false
	}
	b.SetPosition(nx, ny)
	b.RefreshCollisions()
	b.FaceWorldVector(float64(nx-x), float64(ny-y))
	return true
}
