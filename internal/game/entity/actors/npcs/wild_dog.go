package gamenpcs

import (
	"image"
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

const (
	// WildDogWanderRadius is the fallback authored radius used when a marker
	// omits a positive one. The dog stays fixed at its map spot.
	WildDogWanderRadius = 96

	// WildDogApproachRange is the world-pixel gap between Noah and the dog
	// that triggers the tutorial speech. It is large so the dialogue opens
	// while the dog is still far away, before the player touches it.
	WildDogApproachRange = 1024

	// DogInteractRadius is the default world-pixel interaction radius around
	// the dog when a marker omits interact_radius.
	DogInteractRadius = 96
)

// WildDogConfig is the authored configuration for a map-spawned wild dog.
type WildDogConfig struct {
	ID             string
	Location       string
	Behaviour      animals.Behaviour
	Use            animals.UseKind
	Rule           animals.TamingRule
	WanderRadius   float64
	InteractRadius int
	X, Y           int
}

// WildDogNPC is a map animal dog: it is always docile, stays fixed at its
// authored map spot, and exposes explicit capture/activation through its
// animals.Interaction. It never attacks or triggers failure/reset.
type WildDogNPC struct {
	*isoactor.IsoCharacter

	animal      *animals.Animal
	interaction *animals.Interaction
	player      func() (body.Collidable, bool)
	onApproach  func()
	onCapture   func()
	onActivate  func()
	onFrame     func(body.Collidable)
	approach    bool
	activated   bool
	radius      float64
	home        image.Point
}

// NewWildDogNPC builds a docile map dog from a Tiled marker spec. If the store
// already has a captured record for the ID, the actor starts captured so
// forest re-entry restores the captured dog at its map spot.
func NewWildDogNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spec WildDogConfig,
	store animals.Store,
) (*WildDogNPC, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[actors.StatData](ctx.Assets, dogSprite)
	if err != nil {
		return nil, err
	}
	stateMap, err := builder.BuildStateMap(spriteData)
	if err != nil {
		return nil, err
	}
	dog, err := isoactor.NewIsoCharacter(
		ctx,
		ctx.Assets,
		stateMap,
		spriteData,
		builder.BodyRectFromSpriteData(spriteData),
		nil,
		cfg,
	)
	if err != nil {
		return nil, err
	}
	if err := builder.ConfigureCharacter(dog, spriteData, statData, stateMap, spec.ID); err != nil {
		return nil, err
	}
	dog.ClearSkills()
	if err := dog.SetMaxSpeed(0); err != nil {
		return nil, err
	}
	dog.SetPosition(spec.X, spec.Y)
	dog.SetID(spec.ID)
	dog.RefreshCollisions()

	// The tutorial dog is always docile regardless of authored or stale
	// configuration; it never attacks or fails taming.
	animal := animals.NewAnimal(animals.Config{
		ID:        spec.ID,
		Location:  spec.Location,
		Behaviour: animals.BehaviourDocile,
		Use:       spec.Use,
		Rule:      spec.Rule,
	})
	if store != nil && store.AnimalCaptured(spec.ID) {
		animal.Capture()
	}
	interaction := animals.NewInteraction(animal, dog, cfg, store)
	interactRadius := spec.InteractRadius
	if interactRadius <= 0 {
		interactRadius = DogInteractRadius
	}
	interaction.SetRangePx(interactRadius)
	if input.CommandsReader != nil {
		interaction.SyncInputState(input.CommandsReader())
	}

	radius := spec.WanderRadius
	if radius <= 0 {
		radius = WildDogWanderRadius
	}
	footX, footY := footAnchor(dog)
	npc := &WildDogNPC{
		IsoCharacter: dog,
		animal:       animal,
		interaction:  interaction,
		radius:       radius,
		home:         image.Point{X: footX, Y: footY},
	}
	if ctx != nil && ctx.ActorManager != nil {
		npc.player = func() (body.Collidable, bool) {
			actor, found := ctx.ActorManager.GetPlayer()
			if !found || actor == nil {
				return nil, false
			}
			collidable, ok := actor.(body.Collidable)
			return collidable, ok
		}
	}
	return npc, nil
}

// Animal returns the animal model owned by this actor.
func (d *WildDogNPC) Animal() *animals.Animal {
	if d == nil {
		return nil
	}
	return d.animal
}

// Interaction returns the explicit capture/activation handler for this actor.
func (d *WildDogNPC) Interaction() *animals.Interaction {
	if d == nil {
		return nil
	}
	return d.interaction
}

// SetOnApproach installs the callback run once when the player first enters
// the dog's approach range.
func (d *WildDogNPC) SetOnApproach(fn func()) {
	if d == nil {
		return
	}
	d.onApproach = fn
}

// SetOnCapture installs the callback run once when capture succeeds.
func (d *WildDogNPC) SetOnCapture(fn func()) {
	if d == nil {
		return
	}
	d.onCapture = fn
}

// SetOnActivated installs the callback run once when companion activation
// succeeds.
func (d *WildDogNPC) SetOnActivated(fn func()) {
	if d == nil {
		return
	}
	d.onActivate = fn
}

// SetOnFrame installs a per-update callback used by the scene to refresh the
// shared status overlay.
func (d *WildDogNPC) SetOnFrame(fn func(body.Collidable)) {
	if d == nil {
		return
	}
	d.onFrame = fn
}

// CallPrompt returns "" because the dog has no vocal taming action.
func (d *WildDogNPC) CallPrompt(_ body.Collidable) string {
	return ""
}

// Hint returns "" because the dog has no hostile back-away hint.
func (d *WildDogNPC) Hint(_ body.Collidable) string {
	return ""
}

// WanderRadius returns the authored marker radius in world pixels. The dog no
// longer moves; the value stays available for map metadata and tests.
func (d *WildDogNPC) WanderRadius() float64 {
	if d == nil {
		return 0
	}
	return d.radius
}

// HomeFoot returns the world foot anchor the dog was spawned at.
func (d *WildDogNPC) HomeFoot() (x, y int) {
	if d == nil {
		return 0, 0
	}
	return d.home.X, d.home.Y
}

// Moving reports whether the dog is walking. It is always false because the
// tutorial dog stays fixed.
func (d *WildDogNPC) Moving() bool {
	return false
}

// Activated reports whether this actor already handed off to the companion.
func (d *WildDogNPC) Activated() bool {
	if d == nil {
		return false
	}
	return d.activated
}

// InApproachRange reports whether the player is close enough to trigger the
// tutorial speech. The dog stays fixed, so only the player moves.
func (d *WildDogNPC) InApproachRange(player body.Collidable) bool {
	if d == nil || player == nil {
		return false
	}
	dx, dy := footGap(d, player)
	return math.Hypot(dx, dy) <= WildDogApproachRange
}

func footGap(a, b body.Collidable) (dx, dy float64) {
	ax, ay := bodyFoot(a)
	bx, by := bodyFoot(b)
	return float64(bx - ax), float64(by - ay)
}

func bodyFoot(b body.Collidable) (x, y int) {
	if b == nil {
		return 0, 0
	}
	rects := b.CollisionPosition()
	if len(rects) == 0 {
		rects = []image.Rectangle{b.Position()}
	}
	rect := rects[0]
	return rect.Min.X + rect.Dx()/2, rect.Max.Y
}

// Update handles approach/capture/activation edges, updates status feedback,
// and advances the character at its fixed map spot.
func (d *WildDogNPC) Update(space body.BodiesSpace) error {
	var player body.Collidable
	if d.player != nil {
		player, _ = d.player()
	}
	if player != nil && !d.Immobile() {
		if !d.approach && d.InApproachRange(player) {
			d.approach = true
			if d.onApproach != nil {
				d.onApproach()
			}
		}
		if d.interaction != nil && input.CommandsReader != nil {
			res := d.interaction.HandleInput(player, input.CommandsReader())
			if res.Captured && d.onCapture != nil {
				d.onCapture()
			}
			if res.Activated && !d.activated {
				d.activated = true
				d.halt()
				if d.onActivate != nil {
					d.onActivate()
				}
				return nil
			}
		}
	}
	if d.onFrame != nil {
		d.onFrame(player)
	}
	d.halt()
	return d.IsoCharacter.Update(space)
}

func (d *WildDogNPC) halt() {
	d.SetVelocity(0, 0)
	d.SetAcceleration(0, 0)
}
