package gamenpcs

import (
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

const (
	// WolfDefaultVisionRadius is the default food-sense radius in world pixels.
	WolfDefaultVisionRadius = 160
	// WolfDefaultCalmHoldFrames is how long a calm wolf stays calm.
	WolfDefaultCalmHoldFrames = 180
	// WolfDefaultFoodSteps is how many food landings tame a wolf.
	WolfDefaultFoodSteps = 3
	// WolfAttackCooldownFrames bounds hostile attacks.
	WolfAttackCooldownFrames = 60
	// WolfAttackRangePx is the gap at which a hostile wolf hits Noah.
	WolfAttackRangePx = 24.0
	// WolfChaseSpeed is the hostile wolf's pace in world pixels per frame.
	WolfChaseSpeed = 1.5
	// WolfApproachSpeed is the pace while walking to landed food.
	WolfApproachSpeed = 2.0
	// WolfApproachMaxFrames is how long the wolf tries to reach landed food before
	// it gives up. Food at the edge of the default vision radius takes about 115.
	WolfApproachMaxFrames = 180
	// WolfEatFrames is how long the wolf eats at the food point.
	WolfEatFrames = 30
	// WolfFoodReachPx is the gap at which the wolf starts eating.
	WolfFoodReachPx = 10.0
)

// WildWolfNPC is the wild wolf: hostile near Noah, calmed by F, tamed by
// offered food that lands inside its vision radius, and captured with E after
// all food steps complete.
type WildWolfNPC struct {
	*isoactor.IsoCharacter

	animal          *animals.Animal
	interaction     *animals.Interaction
	store           animals.Store
	player          func() (body.Collidable, bool)
	interactRadius  float64
	visionRadius    float64
	spookRadius     float64
	awarenessRadius float64
	calmHoldFrames  int
	calmRemaining   int
	eating          bool
	ateAtFood       bool
	foodX, foodY    int
	eatFrames       int
	approachFrames  int
	attackCooldown  int
	callHeld        bool
	shoutHeld       bool
	rootFrames      int
	rootDX          float64
	rootDY          float64
	onApproach      func()
	onCapture       func()
	onFrame         func(body.Collidable)
}

// NewWildWolfNPC builds a wild wolf from a map animal spec.
func NewWildWolfNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spec WildCowConfig,
	store animals.Store,
) (*WildWolfNPC, error) {
	wolfChar, err := newAnimalCharacter(ctx, cfg, wolfSprite, spec.X, spec.Y, spec.ID)
	if err != nil {
		return nil, err
	}

	vision := spec.VisionRadius
	if vision <= 0 {
		vision = WolfDefaultVisionRadius
	}
	calm := spec.CalmHoldFrames
	if calm <= 0 {
		calm = WolfDefaultCalmHoldFrames
	}
	rule := spec.Rule
	if rule == nil {
		steps := spec.FoodSteps
		if steps <= 0 {
			steps = WolfDefaultFoodSteps
		}
		rule = animals.NewOfferFoodRule(steps)
	}

	name := spec.Name
	if name == "" {
		name = "wolf"
	}
	wolf := animals.NewAnimal(animals.Config{
		ID:        spec.ID,
		Location:  spec.Location,
		Name:      name,
		Behaviour: spec.Behaviour,
		Mood:      animals.MoodDocile,
		Use:       spec.Use,
		Rule:      rule,
	})
	wolf.SetStatusLabel(cowStatusLabel)
	restoreWolf(wolf, store)

	interaction := animals.NewInteraction(wolf, wolfChar, cfg, store)
	interaction.SetRangePx(spec.InteractRadius)
	if input.CommandsReader != nil {
		interaction.SyncInputState(input.CommandsReader())
	} else {
		interaction.SyncInputState(input.PlayerCommands{})
	}

	npc := &WildWolfNPC{
		IsoCharacter:    wolfChar,
		animal:          wolf,
		interaction:     interaction,
		store:           store,
		awarenessRadius: float64(spec.AwarenessRadius),
		interactRadius:  float64(spec.InteractRadius),
		visionRadius:    float64(vision),
		spookRadius:     float64(spec.SpookRadius),
		calmHoldFrames:  calm,
	}
	if npc.interactRadius <= 0 {
		npc.interactRadius = npc.visionRadius
	}
	if input.CommandsReader != nil {
		cmds := input.CommandsReader()
		npc.callHeld = cmds.Call
		npc.shoutHeld = cmds.Shout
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

// restoreWolf applies the saved capture or food progress, so leaving the map and
// coming back does not make the wolf wild again.
func restoreWolf(wolf *animals.Animal, store animals.Store) {
	rule, ok := wolf.Rule().(interface{ Restore(progress int) })
	if !ok || store == nil {
		return
	}
	if store.AnimalCaptured(wolf.ID()) {
		rule.Restore(wolf.Progress().Required)
		wolf.Capture()
		return
	}
	if ps, ok := store.(progressStore); ok {
		rule.Restore(ps.AnimalProgress(wolf.ID()))
	}
}

// Animal returns the animal model owned by this actor.
func (w *WildWolfNPC) Animal() *animals.Animal {
	if w == nil {
		return nil
	}
	return w.animal
}

// Interaction returns the capture handler for this actor.
func (w *WildWolfNPC) Interaction() *animals.Interaction {
	if w == nil {
		return nil
	}
	return w.interaction
}

// CallPrompt returns an empty prompt; wolves do not use call steps.
func (w *WildWolfNPC) CallPrompt(body.Collidable) string { return "" }

// Hint returns a threat hint while the wolf is hostile near Noah.
func (w *WildWolfNPC) Hint(player body.Collidable) string {
	if w == nil || w.animal == nil || player == nil {
		return ""
	}
	if w.animal.Lifecycle() != animals.LifecycleWild ||
		w.animal.Progress().Complete || w.calmRemaining > 0 || w.eating {
		return ""
	}
	if w.gapDistance(player) > w.interactRadius {
		return ""
	}
	return "Throw food to tame the wolf!"
}

// OnFoodLanded reacts to a food landing. Food inside the vision radius makes
// the wolf walk to it, eat, and count one food step. Food outside is ignored.
func (w *WildWolfNPC) OnFoodLanded(x, y int) {
	if w == nil || w.animal == nil || w.animal.Lifecycle() != animals.LifecycleWild {
		return
	}
	if w.animal.Progress().Complete {
		return
	}
	dx, dy := w.foodLandingGap(x, y)
	if math.Hypot(dx, dy) > w.visionRadius {
		return
	}
	w.eating = true
	w.ateAtFood = false
	w.foodX, w.foodY = x, y
	w.eatFrames = 0
	w.approachFrames = WolfApproachMaxFrames
	w.calmRemaining = 0
}

// SetOnApproach installs an unused approach callback for the animal NPC
// contract.
func (w *WildWolfNPC) SetOnApproach(fn func()) {
	if w == nil {
		return
	}
	w.onApproach = fn
}

// SetOnCapture installs the callback run once when capture succeeds.
func (w *WildWolfNPC) SetOnCapture(fn func()) {
	if w == nil {
		return
	}
	w.onCapture = fn
}

// SetOnActivated is a no-op for wolves, which have no activation use.
func (w *WildWolfNPC) SetOnActivated(func()) {}

// SetOnFrame installs a per-update callback for the shared status overlay.
func (w *WildWolfNPC) SetOnFrame(fn func(body.Collidable)) {
	if w == nil {
		return
	}
	w.onFrame = fn
}

func (w *WildWolfNPC) halt() {
	w.SetVelocity(0, 0)
	w.SetAcceleration(0, 0)
}

func (w *WildWolfNPC) gapDistance(player body.Collidable) float64 {
	dx, dy := footGap(w, player)
	return math.Hypot(dx, dy)
}

// foodLandingGap returns the vector from the wolf's foot to the food point.
func (w *WildWolfNPC) foodLandingGap(x, y int) (float64, float64) {
	_, footY := footAnchor(w)
	return float64(x) - float64(footAnchorX(w)), float64(y) - float64(footY)
}

func footAnchorX(b body.Collidable) int {
	x, _ := footAnchor(b)
	return x
}

// Update runs the calm, food, hostile, knockback, and capture rules.
func (w *WildWolfNPC) Update(space body.BodiesSpace) error {
	var player body.Collidable
	if w.player != nil {
		player, _ = w.player()
	}
	cmds := input.PlayerCommands{}
	if input.CommandsReader != nil {
		cmds = input.CommandsReader()
	}
	callEdge := cmds.Call && !w.callHeld
	w.callHeld = cmds.Call
	w.shoutHeld = cmds.Shout

	w.advanceRoot(player, space)
	if w.attackCooldown > 0 {
		w.attackCooldown--
	}

	wild := w.animal != nil && w.animal.Lifecycle() == animals.LifecycleWild
	if wild && player != nil && !w.Immobile() {
		if callEdge && w.gapDistance(player) <= w.interactRadius {
			w.calmRemaining = w.calmHoldFrames
			w.eating = false
		}
		if w.calmRemaining > 0 {
			w.calmRemaining--
		}
		if w.animal.Progress().Complete {
			w.eating = false
			w.hostileMovement(player, space, false)
		} else if w.eating {
			w.advanceEating(space)
		} else {
			hostile := w.calmRemaining == 0 && w.gapDistance(player) <= w.interactRadius
			w.hostileMovement(player, space, hostile)
			if hostile && w.gapDistance(player) <= WolfAttackRangePx && w.attackCooldown == 0 {
				w.startKnockback(player)
				w.attackCooldown = WolfAttackCooldownFrames
			}
		}
	}

	if w.interaction != nil && player != nil && !w.Immobile() {
		res := w.interaction.HandleInput(player, cmds)
		if res.Captured && w.onCapture != nil {
			w.onCapture()
		}
	}

	if w.onFrame != nil {
		w.onFrame(player)
	}
	w.halt()
	return w.IsoCharacter.Update(space)
}

func (w *WildWolfNPC) hostileMovement(player body.Collidable, space body.BodiesSpace, hostile bool) {
	if !hostile {
		return
	}
	gap := w.gapDistance(player)
	if gap <= WolfAttackRangePx {
		return
	}
	dx, dy := footGap(w, player)
	dist := math.Hypot(dx, dy)
	if dist <= 0 {
		return
	}
	// Do not chase beyond the vision radius.
	if w.visionRadius > 0 && gap > w.visionRadius {
		return
	}
	w.stepBy(dx/dist*WolfChaseSpeed, dy/dist*WolfChaseSpeed, space)
}

func (w *WildWolfNPC) advanceEating(space body.BodiesSpace) {
	if !w.ateAtFood {
		dx, dy := w.foodLandingGap(w.foodX, w.foodY)
		dist := math.Hypot(dx, dy)
		if dist <= WolfFoodReachPx {
			w.ateAtFood = true
			w.eatFrames = WolfEatFrames
			return
		}
		w.approachFrames--
		if w.approachFrames <= 0 {
			// The food is unreachable: give up without counting a step.
			w.eating = false
			return
		}
		step := math.Min(WolfApproachSpeed, dist)
		w.stepBy(dx/dist*step, dy/dist*step, space)
		return
	}
	w.eatFrames--
	if w.eatFrames > 0 {
		return
	}
	w.eating = false
	w.ateAtFood = false
	if w.animal == nil || w.animal.Lifecycle() != animals.LifecycleWild {
		return
	}
	w.animal.ApplyTamingEvent(animals.Event{
		AnimalID: w.animal.ID(),
		Kind:     animals.TriggerStep,
		Step:     "food",
	})
	if ps, ok := w.store.(progressStore); ok {
		ps.SetAnimalProgress(w.animal.ID(), w.animal.Progress().Progress)
	}
	if w.animal.Progress().Complete {
		w.animal.SetMood(animals.MoodDocile)
	}
}

func (w *WildWolfNPC) stepBy(dx, dy float64, space body.BodiesSpace) {
	x, y := w.GetPositionMin()
	nx := x + int(math.Round(dx))
	ny := y + int(math.Round(dy))
	nx2, ny2 := moveAnimalPosition(space, w, nx, ny)
	stepAnimal(w, nx2, ny2)
}

func (w *WildWolfNPC) startKnockback(player body.Collidable) {
	if player == nil {
		return
	}
	dx, dy := footGap(w, player)
	dist := math.Hypot(dx, dy)
	ux, uy := 1.0, 0.0
	if dist > 0 {
		ux, uy = dx/dist, dy/dist
	}
	w.rootFrames = CowKnockbackFrames
	w.rootDX = ux * CowKnockbackStepPx
	w.rootDY = uy * CowKnockbackStepPx
	w.freezePlayer(player, true)
}

func (w *WildWolfNPC) freezePlayer(player body.Collidable, frozen bool) {
	freezeable, ok := player.(interface{ GetCharacter() *actors.Character })
	if !ok {
		return
	}
	if character := freezeable.GetCharacter(); character != nil {
		character.SetFreeze(frozen)
	}
}

func (w *WildWolfNPC) advanceRoot(player body.Collidable, space body.BodiesSpace) {
	if w.rootFrames <= 0 || player == nil {
		return
	}
	x, y := player.GetPositionMin()
	nx := x + int(math.Round(w.rootDX))
	ny := y + int(math.Round(w.rootDY))
	nx, ny = knockBackPosition(space, player, nx, ny)
	player.SetPosition(nx, ny)
	if refresher, ok := player.(interface{ RefreshCollisions() }); ok {
		refresher.RefreshCollisions()
	}
	w.rootFrames--
	if w.rootFrames == 0 {
		w.freezePlayer(player, false)
	}
}
