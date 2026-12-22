package world

import (
	"image"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// Exit is a non-obstructive interactable marker that routes to another
// location. Its footprint and interaction margin derive from IsoConfig.
type Exit struct {
	*bodyphysics.CollidableBody

	spec           tilemap.ExitPoint
	interactMargin int
	outlineRect    image.Rectangle
	onRoute        func(ExitRoute) error
	isOpen         func() bool
}

// NewExit constructs an exit body centered on the world marker. An authored
// rect (positive Width/Height) becomes the footprint and outline; a point
// marker keeps the IsoConfig-derived footprint and a one-tile outline.
func NewExit(spec tilemap.ExitPoint, cfg isometrickit.IsoConfig, onRoute func(ExitRoute) error) *Exit {
	w, h := exitFootprint(cfg)
	authored := spec.Width > 0 && spec.Height > 0
	if authored {
		w, h = spec.Width, spec.Height
	}
	x, y := spec.X-w/2, spec.Y-h/2
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetID(spec.ID)
	b.SetPosition(x, y)

	outlineRect := image.Rect(x, y, x+w, y+h)
	if !authored {
		tileW, tileH := cfg.TileW, cfg.TileH
		if tileW <= 0 {
			tileW = w
		}
		if tileH <= 0 {
			tileH = h
		}
		outlineRect = image.Rect(
			spec.X-tileW/2, spec.Y-tileH/2,
			spec.X-tileW/2+tileW, spec.Y-tileH/2+tileH,
		)
	}
	return &Exit{
		CollidableBody: b,
		spec:           spec,
		interactMargin: exitInteractMargin(cfg),
		outlineRect:    outlineRect,
		onRoute:        onRoute,
	}
}

// NewGatedExit constructs an exit whose availability is evaluated live by
// isOpen. A nil isOpen callback means the exit is always open.
func NewGatedExit(
	spec tilemap.ExitPoint,
	cfg isometrickit.IsoConfig,
	onRoute func(ExitRoute) error,
	isOpen func() bool,
) *Exit {
	exit := NewExit(spec, cfg, onRoute)
	exit.isOpen = isOpen
	return exit
}

// Locked reports whether the gate callback currently rejects travel.
func (e *Exit) Locked() bool {
	return e != nil && e.isOpen != nil && !e.isOpen()
}

// InteractionOutlineRect returns the world-space rectangle the scene traces
// with its highlight outline.
func (e *Exit) InteractionOutlineRect() image.Rectangle {
	if e == nil {
		return image.Rectangle{}
	}
	return e.outlineRect
}

func exitFootprint(cfg isometrickit.IsoConfig) (w, h int) {
	w = cfg.TileW / 4
	if w <= 0 {
		w = 1
	}
	h = cfg.TileH / 4
	if h <= 0 {
		h = 1
	}
	return w, h
}

func exitInteractMargin(cfg isometrickit.IsoConfig) int {
	m := cfg.TileH / 4
	if m <= 0 {
		m = cfg.TileW / 8
	}
	if m <= 0 {
		m = 8
	}
	return m
}

// TargetLocation returns the parsed destination location.
func (e *Exit) TargetLocation() Location {
	if e == nil {
		return ""
	}
	return Location(e.spec.TargetLocation)
}

// TargetSpawn returns the parsed destination spawn marker.
func (e *Exit) TargetSpawn() string {
	if e == nil {
		return ""
	}
	return e.spec.TargetSpawn
}

// InteractionPrompt returns the locked prompt while gated, otherwise the
// authored prompt or a non-empty fallback.
func (e *Exit) InteractionPrompt() string {
	if e == nil {
		return ""
	}
	if e.Locked() {
		if e.spec.LockedPrompt != "" {
			return e.spec.LockedPrompt
		}
		return "Complete the Ark first"
	}
	if e.spec.Prompt != "" {
		return e.spec.Prompt
	}
	if e.spec.TargetLocation != "" {
		return "Travel to " + e.spec.TargetLocation
	}
	return "Travel"
}

// CanInteract reports whether the player is within the exit's interaction
// margin.
func (e *Exit) CanInteract(player body.Collidable) bool {
	if e == nil || player == nil {
		return false
	}
	nodeRects := collisionRectsOrPosition(e.CollidableBody)
	playerRects := collisionRectsOrPosition(player)
	for _, nr := range nodeRects {
		expanded := nr.Inset(-e.interactMargin)
		for _, pr := range playerRects {
			if expanded.Overlaps(pr) {
				return true
			}
		}
	}
	return false
}

// Interact routes when the player is in range, the gate is open, and logs
// callback errors.
func (e *Exit) Interact(player body.Collidable) {
	if e == nil || !e.CanInteract(player) || e.Locked() || e.onRoute == nil {
		return
	}
	err := e.onRoute(ExitRoute{
		TargetLocation: e.TargetLocation(),
		TargetSpawn:    e.TargetSpawn(),
	})
	if err != nil {
		log.Printf("world exit %q route failed: %v", e.spec.ID, err)
	}
}

func collisionRectsOrPosition(b body.Collidable) []image.Rectangle {
	rects := b.CollisionPosition()
	if len(rects) > 0 {
		return rects
	}
	return []image.Rectangle{b.Position()}
}
