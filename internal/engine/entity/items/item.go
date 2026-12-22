package items

import (
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
)

type ItemType string

type ItemMap[T Item] map[ItemType]func(x, y int, id string) T

// ItemAreaMap maps Tiled rectangle item types to constructors that expand one
// rectangle into several items. x and y are the rectangle's top-left corner in
// world pixels; width and height are its world-space size.
type ItemAreaMap[T Item] map[ItemType]func(x, y, width, height int, id string) []T

type StatData struct {
	Id string `json:"id"`
}

type Item interface {
	body.MovableCollidable
	body.Drawable

	Update(space body.BodiesSpace) error
	IsRemoved() bool
	SetRemoved(value bool)
}
