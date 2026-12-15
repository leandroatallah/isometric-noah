package gameitems

import (
	"image"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
)

// ResourceInteractRange is the world-pixel margin around a resource node's
// collision rectangle in which the player can use the interact key. The map
// uses large 256×128 world tiles, so the margin keeps the key prompt forgiving
// without allowing harvesting from across a tile.
const ResourceInteractRange = 32

// inInteractRange reports whether the player's collision rectangle is within
// ResourceInteractRange of the resource node's collision rectangle.
func inInteractRange(node, player body.Collidable) bool {
	if node == nil || player == nil {
		return false
	}

	nodeRects := collisionRectsOrPosition(node)
	playerRects := collisionRectsOrPosition(player)
	for _, nr := range nodeRects {
		expanded := nr.Inset(-ResourceInteractRange)
		for _, pr := range playerRects {
			if expanded.Overlaps(pr) {
				return true
			}
		}
	}
	return false
}

func collisionRectsOrPosition(b body.Collidable) []image.Rectangle {
	rects := b.CollisionPosition()
	if len(rects) > 0 {
		return rects
	}
	return []image.Rectangle{b.Position()}
}
