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
