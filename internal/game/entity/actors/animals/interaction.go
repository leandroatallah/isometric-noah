package animals

import (
	"image"
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// Store persists animal capture and activation state across scenes.
type Store interface {
	AnimalCaptured(id string) bool
	AnimalActive(id string) bool
	CaptureAnimal(id string, use UseKind, location string) bool
	ActivateAnimal(id, location string) bool
}

const (
	// DefaultStatusHoldFrames is how long status-change feedback remains
	// visible when the player is out of approach range.
	DefaultStatusHoldFrames = 120

	capturePromptText   = "Capture animal"
	companionPromptText = "Activate companion"
	mountPromptText     = "Ride mount"
)

// ApproachMargin returns the forgiveness margin around an animal body in world
// pixels. It derives from the configured isometric tile height, then width,
// with an 8-pixel fallback for zero configs.
func ApproachMargin(cfg isometrickit.IsoConfig) int {
	if cfg.TileH > 0 {
		return cfg.TileH / 4
	}
	if cfg.TileW > 0 {
		return cfg.TileW / 8
	}
	return 8
}

// Interaction provides explicit capture and companion/mount activation for one
// animal body in world space.
type Interaction struct {
	animal       *Animal
	body         body.Collidable
	margin       int
	rangePx      int
	store        Store
	captureHeld  bool
	activateHeld bool
	activateGate func() bool
}

// SetActivationGate installs a predicate that must allow a companion-action
// press before this animal responds. Scenes use it so one press reaches only
// one animal. A nil gate allows every press.
func (i *Interaction) SetActivationGate(gate func() bool) {
	if i == nil {
		return
	}
	i.activateGate = gate
}

// DistanceTo returns the center-to-center world distance to the player.
func (i *Interaction) DistanceTo(player body.Collidable) float64 {
	if i == nil || i.body == nil || player == nil {
		return math.Inf(1)
	}
	ax, ay := bodyCenter(i.body)
	px, py := bodyCenter(player)
	return math.Hypot(ax-px, ay-py)
}

// ActionResult reports which explicit edge action occurred this frame.
type ActionResult struct {
	Captured  bool
	Activated bool
}

// NewInteraction wires an animal body to a state store using the isometric
// approach range derived from cfg.
func NewInteraction(animal *Animal, animalBody body.Collidable, cfg isometrickit.IsoConfig, store Store) *Interaction {
	return &Interaction{
		animal: animal,
		body:   animalBody,
		margin: ApproachMargin(cfg),
		store:  store,
	}
}

func collisionRectsOrPosition(b body.Collidable) []image.Rectangle {
	if b == nil {
		return nil
	}
	rects := b.CollisionPosition()
	if len(rects) > 0 {
		rects = append([]image.Rectangle(nil), rects...)
		return rects
	}
	return []image.Rectangle{b.Position()}
}

func bodiesInRange(node, player body.Collidable, margin int) bool {
	if node == nil || player == nil {
		return false
	}
	for _, nr := range collisionRectsOrPosition(node) {
		expanded := nr.Inset(-margin)
		for _, pr := range collisionRectsOrPosition(player) {
			if expanded.Overlaps(pr) {
				return true
			}
		}
	}
	return false
}

// SetMargin sets the forgiveness margin around the animal body for the
// default overlap range. A zero margin requires actual body overlap.
func (i *Interaction) SetMargin(px int) {
	if i == nil {
		return
	}
	if px < 0 {
		px = 0
	}
	i.margin = px
}

// SetRangePx sets an explicit world-pixel interaction radius around the
// animal. Non-positive values restore the default collision-margin range.
func (i *Interaction) SetRangePx(px int) {
	if i == nil {
		return
	}
	if px < 0 {
		px = 0
	}
	i.rangePx = px
}

func bodyCenter(b body.Collidable) (x, y float64) {
	rects := collisionRectsOrPosition(b)
	if len(rects) == 0 {
		return 0, 0
	}
	rect := rects[0]
	return float64(rect.Min.X) + float64(rect.Dx())/2, float64(rect.Min.Y) + float64(rect.Dy())/2
}

// InRange reports whether the player is in interaction range. An explicit
// range uses center-to-center world distance; otherwise the player's collision
// rectangle must overlap the animal body expanded by the approach margin.
func (i *Interaction) InRange(player body.Collidable) bool {
	if i == nil || i.animal == nil || i.body == nil || player == nil {
		return false
	}
	if i.rangePx > 0 {
		ax, ay := bodyCenter(i.body)
		px, py := bodyCenter(player)
		return math.Hypot(ax-px, ay-py) <= float64(i.rangePx)
	}
	return bodiesInRange(i.body, player, i.margin)
}

// CapturePrompt returns the capture prompt when the animal is wild, its taming
// rule is complete, and the player is in approach range. A named animal uses
// its noun (for example "Capture cow").
func (i *Interaction) CapturePrompt(player body.Collidable) string {
	if i == nil || i.animal == nil || !i.animal.CanCapture() || !i.InRange(player) {
		return ""
	}
	if name := i.animal.Name(); name != "" {
		return "Capture " + name
	}
	return capturePromptText
}

// CompanionPrompt returns the activation prompt for captured usable animals
// that are in range and not already active. Capture-only animals return "".
func (i *Interaction) CompanionPrompt(player body.Collidable) string {
	if i == nil || i.animal == nil || i.store == nil {
		return ""
	}
	if i.animal.Lifecycle() != LifecycleCaptured || !i.animal.Use().Usable() || !i.InRange(player) {
		return ""
	}
	if i.store.AnimalActive(i.animal.ID()) {
		return ""
	}
	switch i.animal.Use() {
	case UseCompanion:
		return companionPromptText
	case UseMount:
		return mountPromptText
	default:
		return ""
	}
}

// TryCapture performs explicit capture once when the animal is in range, its
// taming rule is complete, and the store accepts the capture record.
func (i *Interaction) TryCapture(player body.Collidable) bool {
	if i == nil || i.animal == nil || i.store == nil {
		return false
	}
	if !i.InRange(player) || !i.animal.CanCapture() {
		return false
	}
	if !i.store.CaptureAnimal(i.animal.ID(), i.animal.Use(), i.animal.Location()) {
		return false
	}
	return i.animal.Capture()
}

// TryActivateUse activates a captured usable animal once through the store.
// Wild, capture-only, out-of-range, and already-active animals are rejected.
func (i *Interaction) TryActivateUse(player body.Collidable) bool {
	if i == nil || i.animal == nil || i.store == nil {
		return false
	}
	if i.animal.Lifecycle() != LifecycleCaptured || !i.animal.Use().Usable() || !i.InRange(player) {
		return false
	}
	if i.store.AnimalActive(i.animal.ID()) {
		return false
	}
	return i.store.ActivateAnimal(i.animal.ID(), i.animal.Location())
}

// SyncInputState records the current key hold state without dispatching any
// action. Scenes call it on start so arriving with E or the companion key held
// does not immediately trigger capture or activation.
func (i *Interaction) SyncInputState(cmds input.PlayerCommands) {
	if i == nil {
		return
	}
	i.captureHeld = cmds.Interact
	i.activateHeld = cmds.CompanionAction
}

// HandleInput edge-detects capture and companion-action inputs. At most one
// action is dispatched per frame and capture takes precedence. Held keys do
// not repeat actions.
func (i *Interaction) HandleInput(player body.Collidable, cmds input.PlayerCommands) ActionResult {
	if i == nil {
		return ActionResult{}
	}
	captureEdge := cmds.Interact && !i.captureHeld
	activateEdge := cmds.CompanionAction && !i.activateHeld
	i.captureHeld = cmds.Interact
	i.activateHeld = cmds.CompanionAction

	var result ActionResult
	if captureEdge {
		result.Captured = i.TryCapture(player)
		if result.Captured {
			return result
		}
	}
	if activateEdge && (i.activateGate == nil || i.activateGate()) {
		result.Activated = i.TryActivateUse(player)
	}
	return result
}
