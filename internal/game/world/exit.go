package world

import (
	"image"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// DefaultExitInteractRange is the fallback world-pixel range used when the
// projection has no positive tile dimensions.
const DefaultExitInteractRange = 64

// ExitInteractable is the game-layer interactable body for one Tiled exit. It
// implements the kit's interactable surface (CanInteract, Interact) plus
// InteractionPrompt so the HUD can show the exit label. Coordinates are world
// space; the interaction range derives from IsoConfig tile dimensions.
type ExitInteractable struct {
	*bodyphysics.CollidableBody

	exitID         string
	targetLocation string
	targetSpawn    string
	promptLabel    string
	interactRange  int
	router         *Router
}

// ExitInteractRange returns the world-pixel reach for an exit given the
// projection. Half of the larger tile dimension stays local to one tile while
// scaling with the map's configured tile geometry.
func ExitInteractRange(cfg isometrickit.IsoConfig) int {
	tile := cfg.TileW
	if cfg.TileH > tile {
		tile = cfg.TileH
	}
	if tile <= 0 {
		return DefaultExitInteractRange
	}
	r := tile / 2
	if r <= 0 {
		return DefaultExitInteractRange
	}
	return r
}

// NewExitInteractable builds the world-space body for a parsed tilemap exit.
// Unknown target locations are kept intact so pressing E in range logs a
// rejection and leaves the current scene untouched.
func NewExitInteractable(
	exit *tilemap.Exit,
	cfg isometrickit.IsoConfig,
	router *Router,
) *ExitInteractable {
	if exit == nil {
		return nil
	}
	width := max(exit.Width, 0)
	height := max(exit.Height, 0)
	shape := bodyphysics.NewRect(0, 0, width, height)
	cb := bodyphysics.NewCollidableBodyFromRect(shape)
	cb.SetPosition(exit.X, exit.Y)
	cb.SetID("EXIT_" + exit.ID)
	cb.SetIsObstructive(false)

	return &ExitInteractable{
		CollidableBody: cb,
		exitID:         exit.ID,
		targetLocation: exit.TargetLocation,
		targetSpawn:    exit.TargetSpawn,
		promptLabel:    exit.PromptLabel,
		interactRange:  ExitInteractRange(cfg),
		router:         router,
	}
}

// NewExitInteractables builds every Tiled Exits object on the map in map
// order. A nil map yields nil.
func NewExitInteractables(
	tm *tilemap.Tilemap,
	cfg isometrickit.IsoConfig,
	router *Router,
) []*ExitInteractable {
	if tm == nil {
		return nil
	}
	exits := tm.GetExits()
	result := make([]*ExitInteractable, 0, len(exits))
	for _, exit := range exits {
		if e := NewExitInteractable(exit, cfg, router); e != nil {
			result = append(result, e)
		}
	}
	return result
}

// ExitID returns the source Tiled exit identifier.
func (e *ExitInteractable) ExitID() string {
	if e == nil {
		return ""
	}
	return e.exitID
}

// TargetLocation returns the raw target location property from Tiled.
func (e *ExitInteractable) TargetLocation() string {
	if e == nil {
		return ""
	}
	return e.targetLocation
}

// TargetSpawn returns the raw target spawn marker property from Tiled.
func (e *ExitInteractable) TargetSpawn() string {
	if e == nil {
		return ""
	}
	return e.targetSpawn
}

// PromptLabel returns the authored prompt label, or a generated fallback.
func (e *ExitInteractable) PromptLabel() string {
	if e == nil {
		return ""
	}
	if e.promptLabel != "" {
		return e.promptLabel
	}
	if e.targetLocation != "" {
		return "Travel to " + e.targetLocation
	}
	return "Travel"
}

// InteractionPrompt satisfies the HUD prompt provider interface.
func (e *ExitInteractable) InteractionPrompt() string {
	return e.PromptLabel()
}

// InteractRange returns the world-pixel reach of the exit.
func (e *ExitInteractable) InteractRange() int {
	if e == nil {
		return 0
	}
	return e.interactRange
}

// CanInteract reports whether the player is within the exit's world-space
// reach. The check uses collision rectangles expanded by the tile-derived
// interaction range; disabled while a transition is already running.
func (e *ExitInteractable) CanInteract(player body.Collidable) bool {
	if e == nil || e.CollidableBody == nil || player == nil {
		return false
	}
	if e.router != nil && e.router.ctx != nil && e.router.ctx.SceneManager != nil &&
		e.router.ctx.SceneManager.IsTransitioning() {
		return false
	}
	expanded := e.Position().Inset(-e.interactRange)
	if expanded.Empty() {
		return false
	}
	for _, rect := range collisionRectsOrPosition(player) {
		if expanded.Overlaps(rect) {
			return true
		}
	}
	return false
}

// Interact requests travel to the exit target. Validation and error logging
// live in Router.Travel so a rejected exit never fades or mutates the scene.
func (e *ExitInteractable) Interact(_ body.Collidable) {
	if e == nil || e.router == nil {
		return
	}
	if err := e.router.Travel(Location(e.targetLocation), e.targetSpawn); err != nil {
		return
	}
}

func collisionRectsOrPosition(b body.Collidable) []image.Rectangle {
	if b == nil {
		return nil
	}
	if rects := b.CollisionPosition(); len(rects) > 0 {
		return rects
	}
	return []image.Rectangle{b.Position()}
}
