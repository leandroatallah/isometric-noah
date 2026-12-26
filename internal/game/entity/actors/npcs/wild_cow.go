package gamenpcs

import (
	"image"
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	kitstates "github.com/boilerplate/ebiten-template/internal/kit/states"
)

const (
	// CowKnockbackFrames is how many frames the player is pushed away and
	// rooted after a failed taming attempt.
	CowKnockbackFrames = 12
	// CowKnockbackStepPx is the world-pixel push per frame during knockback.
	CowKnockbackStepPx = 2
	// GoatChargeFrames is how long the goat charges Noah before knocking him
	// back and resetting.
	GoatChargeFrames = 18
	// GoatChargeSpeed is the goat's charge pace in world pixels per frame.
	GoatChargeSpeed = 6.0
	// GoatChargeHitPx is the gap at which the charge connects.
	GoatChargeHitPx = 16.0
	// CowCallRootFrames is how long the player is rooted after a calm call.
	CowCallRootFrames = 60
	// CowRetreatDistance is the default distance, in world pixels, a call/mood
	// animal walks away after a calm call. species.json sets it per species.
	CowRetreatDistance = 320
	// CowRetreatFrames is how long a full retreat takes. Every species uses the
	// same time, so an animal that goes farther also moves faster.
	CowRetreatFrames = 80
	// cowRetreatProbePx is the step used to look for a free retreat path.
	cowRetreatProbePx = 16
	// wildCowWanderRadius is how far the calm wild cow wanders from its home
	// spot, in world pixels.
	wildCowWanderRadius = 48.0
	// wildCowWanderSpeed is the calm cow's wander pace in world pixels per frame.
	wildCowWanderSpeed = 1.0
	// wildCowFleeSpeed is the hostile cow's run-away pace in world pixels per
	// frame.
	wildCowFleeSpeed = 4.0

	wildCowWanderStopPx    = 4.0
	wildCowWanderMaxFrames = 120
	cowCallPromptText      = "Call cow"
	cowHintText            = "Back away from the cow!"
)

type cowMode int

const (
	cowModeNormal cowMode = iota
	cowModeRetreat
	cowModeCharge
)

// stepRule is the optional rule extension used to restore saved progress and
// pick the next authored step.
type stepRule interface {
	NextStep() (string, bool)
	Restore(progress int)
}

// progressStore is the optional session extension that persists taming
// progress per animal ID.
type progressStore interface {
	AnimalProgress(id string) int
	SetAnimalProgress(id string, progress int) bool
	ClearAnimalProgress(id string)
}

// WildCowConfig is the authored configuration for a map-spawned tameable cow.
type WildCowConfig struct {
	ID              string
	Location        string
	Name            string
	Behaviour       animals.Behaviour
	Use             animals.UseKind
	Rule            animals.TamingRule
	InteractRadius  int
	AwarenessRadius int
	SpookRadius     int
	ResetX, ResetY  int
	X, Y            int
	// Kind is the species kind: cow, horse, or goat. Empty defaults to cow.
	Kind string
	// FailureReaction selects knockback (cow, horse) or charge_knockback
	// (goat).
	FailureReaction animals.FailureReaction
	// RetreatDistance is how far the animal walks away after a calm call, in
	// world pixels. Zero uses CowRetreatDistance.
	RetreatDistance int
	// Roam limits where the animal walks, so it cannot leave its region. An
	// empty rectangle means no limit besides the map edges.
	Roam image.Rectangle
	// Wolf tuning fields; ignored by call/mood species.
	FoodSteps      int
	VisionRadius   int
	CalmHoldFrames int
}

// WildCowNPC is a map animal cow with a mood, a call taming rule, failure
// reset, and explicit capture. A calm call roots the player briefly, while the
// cow walks away. It stays where it stops, so the player must approach again.
// Only a failed attempt sends it back to its reset point.
type WildCowNPC struct {
	*isoactor.IsoCharacter

	kind            string
	name            string
	failureReaction animals.FailureReaction
	animal          *animals.Animal
	interaction     *animals.Interaction
	store           animals.Store
	player          func() (body.Collidable, bool)
	awarenessRadius float64
	interactRadius  float64
	spookRadius     float64
	resetX, resetY  int
	homeX, homeY    int // wander center: the reset point or the last retreat spot
	roam            image.Rectangle
	retreatDistance float64
	callHeld        bool
	shoutHeld       bool
	approach        bool
	mode            cowMode
	retreatFrames   int
	retreatX        int
	retreatY        int
	chargeFrames    int
	chargeDX        float64
	chargeDY        float64
	wasInSpook      bool
	wanderTargetX   int
	wanderTargetY   int
	wanderFrames    int
	rng             uint32
	rootFrames      int
	rootDX          float64
	rootDY          float64
	onApproach      func()
	onCapture       func()
	onActivate      func()
	onFrame         func(body.Collidable)
	activated       bool
}

// WildCallMoodNPC is the shared call/mood wild animal type for cow, horse, and
// goat.
type WildCallMoodNPC = WildCowNPC

// WildHorseNPC is the wild horse actor built on the shared call/mood actor.
type WildHorseNPC struct{ *WildCowNPC }

// WildGoatNPC is the wild goat actor built on the shared call/mood actor.
type WildGoatNPC struct{ *WildCowNPC }

// NewWildHorseNPC builds a wild horse using the shared call/mood rule. A
// horse behaves like the cow but walks farther away after a calm call, and it
// moves at mount speed when ridden.
func NewWildHorseNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spec WildCowConfig,
	store animals.Store,
) (*WildHorseNPC, error) {
	spec.Kind = string(animals.SpeciesHorse)
	if spec.Name == "" {
		spec.Name = "horse"
	}
	inner, err := NewWildCowNPC(ctx, cfg, spec, store)
	if err != nil {
		return nil, err
	}
	return &WildHorseNPC{WildCowNPC: inner}, nil
}

// NewWildGoatNPC builds a wild goat using the shared call/mood rule. The goat
// charges and knocks back Noah on a failed attempt.
func NewWildGoatNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spec WildCowConfig,
	store animals.Store,
) (*WildGoatNPC, error) {
	spec.Kind = string(animals.SpeciesGoat)
	if spec.Name == "" {
		spec.Name = "goat"
	}
	inner, err := NewWildCowNPC(ctx, cfg, spec, store)
	if err != nil {
		return nil, err
	}
	return &WildGoatNPC{WildCowNPC: inner}, nil
}

// NewWildCowNPC builds a tameable cow from a Tiled marker spec. Captured
// session records restore a calm captured cow; partial progress restores the
// rule without restarting the wild loop.
func NewWildCowNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spec WildCowConfig,
	store animals.Store,
) (*WildCowNPC, error) {
	kind := spec.Kind
	if kind == "" {
		kind = "cow"
	}
	spritePath := cowSprite
	switch kind {
	case "horse":
		spritePath = horseSprite
	case "goat":
		spritePath = goatSprite
	}
	cow, err := newAnimalCharacter(ctx, cfg, spritePath, spec.X, spec.Y, spec.ID)
	if err != nil {
		return nil, err
	}

	name := spec.Name
	if name == "" {
		name = kind
	}
	failureReaction := spec.FailureReaction
	if failureReaction == "" {
		if kind == "goat" {
			failureReaction = animals.FailureChargeKnockback
		} else {
			failureReaction = animals.FailureKnockback
		}
	}
	animal := animals.NewAnimal(animals.Config{
		ID:        spec.ID,
		Location:  spec.Location,
		Name:      name,
		Behaviour: spec.Behaviour,
		Mood:      animals.MoodDocile,
		Use:       spec.Use,
		Rule:      spec.Rule,
	})

	resetX, resetY := spec.ResetX, spec.ResetY
	if resetX == 0 && resetY == 0 {
		resetX, resetY = spec.X, spec.Y
	}

	retreatDistance := spec.RetreatDistance
	if retreatDistance <= 0 {
		retreatDistance = CowRetreatDistance
	}

	if store != nil {
		if store.AnimalCaptured(spec.ID) {
			if sr, ok := spec.Rule.(stepRule); ok {
				if cfgRule := animal.Rule(); cfgRule != nil {
					sr.Restore(cfgRule.Report().Required)
				}
			}
			animal.Capture()
		} else if ps, ok := store.(progressStore); ok {
			if progress := ps.AnimalProgress(spec.ID); progress > 0 {
				if sr, ok := spec.Rule.(stepRule); ok {
					sr.Restore(progress)
				}
			}
		}
	}

	animal.SetStatusLabel(cowStatusLabel)
	// Cow capture uses body overlap (touch); only call/shout use the wider
	// interaction radius. A zero margin requires the bodies to overlap.
	interaction := animals.NewInteraction(animal, cow, cfg, store)
	interaction.SetMargin(0)
	seed := uint32(spec.X*31+spec.Y*17+len(spec.ID)*7) | 1
	npc := &WildCowNPC{
		IsoCharacter:    cow,
		kind:            kind,
		name:            name,
		failureReaction: failureReaction,
		animal:          animal,
		interaction:     interaction,
		store:           store,
		awarenessRadius: float64(spec.AwarenessRadius),
		interactRadius:  float64(spec.InteractRadius),
		spookRadius:     float64(spec.SpookRadius),
		resetX:          resetX,
		resetY:          resetY,
		homeX:           resetX,
		homeY:           resetY,
		roam:            spec.Roam,
		retreatDistance: float64(retreatDistance),
		rng:             seed,
	}
	if input.CommandsReader != nil {
		cmds := input.CommandsReader()
		npc.callHeld = cmds.Call
		npc.shoutHeld = cmds.Shout
		interaction.SyncInputState(cmds)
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

func cowStatusLabel(a *animals.Animal) string {
	if a.Lifecycle() == animals.LifecycleCaptured {
		return "Captured"
	}
	if a.Progress().Complete {
		return "Tame"
	}
	switch a.Mood() {
	case animals.MoodStressed:
		return "Stressed"
	case animals.MoodHostile:
		return "Hostile"
	default:
		return "Calm"
	}
}

// Animal returns the animal model owned by this actor.
func (c *WildCowNPC) Animal() *animals.Animal {
	if c == nil {
		return nil
	}
	return c.animal
}

// Interaction returns the explicit capture/activation handler for this actor.
func (c *WildCowNPC) Interaction() *animals.Interaction {
	if c == nil {
		return nil
	}
	return c.interaction
}

// SetOnApproach installs the callback run once when the player first enters
// the cow's awareness radius.
func (c *WildCowNPC) SetOnApproach(fn func()) {
	if c == nil {
		return
	}
	c.onApproach = fn
}

// SetOnCapture installs the callback run once when capture succeeds.
func (c *WildCowNPC) SetOnCapture(fn func()) {
	if c == nil {
		return
	}
	c.onCapture = fn
}

// SetOnActivated installs the callback run once when mount activation succeeds.
func (c *WildCowNPC) SetOnActivated(fn func()) {
	if c == nil {
		return
	}
	c.onActivate = fn
}

// SetOnFrame installs a per-update callback used by the scene to refresh the
// shared status overlay.
func (c *WildCowNPC) SetOnFrame(fn func(body.Collidable)) {
	if c == nil {
		return
	}
	c.onFrame = fn
}

// ResetPoint returns the world top-left position the cow resets to.
func (c *WildCowNPC) ResetPoint() (x, y int) {
	if c == nil {
		return 0, 0
	}
	return c.resetX, c.resetY
}

// CallPrompt returns the call hint while the wild cow is stressed, in call
// range, and still needs calls.
func (c *WildCowNPC) CallPrompt(player body.Collidable) string {
	if !c.canCall(player) {
		return ""
	}
	return "Call " + c.name
}

// Hint returns the back-away hint while the wild cow is hostile and the
// player is still inside its awareness radius.
func (c *WildCowNPC) Hint(player body.Collidable) string {
	if c == nil || c.animal == nil || player == nil {
		return ""
	}
	if c.animal.Lifecycle() != animals.LifecycleWild || c.animal.Mood() != animals.MoodHostile {
		return ""
	}
	if c.gapDistance(player) > c.awarenessRadius {
		return ""
	}
	return "Back away from the " + c.name + "!"
}

func (c *WildCowNPC) canCall(player body.Collidable) bool {
	if c == nil || c.animal == nil || player == nil {
		return false
	}
	if c.mode != cowModeNormal {
		return false
	}
	if c.animal.Lifecycle() != animals.LifecycleWild || c.animal.Mood() != animals.MoodStressed {
		return false
	}
	if c.animal.Progress().Complete {
		return false
	}
	distance := c.gapDistance(player)
	return distance <= c.interactRadius && distance > c.spookRadius
}

func (c *WildCowNPC) gapDistance(player body.Collidable) float64 {
	dx, dy := footGap(c, player)
	return math.Hypot(dx, dy)
}

// Update runs the mood, call/shout, failure, knockback, call-root, retreat,
// and capture rules, then advances the character.
func (c *WildCowNPC) Update(space body.BodiesSpace) error {
	var player body.Collidable
	if c.player != nil {
		player, _ = c.player()
	}
	cmds := input.PlayerCommands{}
	if input.CommandsReader != nil {
		cmds = input.CommandsReader()
	}
	callEdge := cmds.Call && !c.callHeld
	shoutEdge := cmds.Shout && !c.shoutHeld
	c.callHeld = cmds.Call
	c.shoutHeld = cmds.Shout

	c.advanceRoot(player, space)

	wild := c.animal != nil && c.animal.Lifecycle() == animals.LifecycleWild
	if wild && player != nil && !c.Immobile() {
		if c.mode == cowModeCharge {
			c.advanceCharge(player, space)
		} else if c.mode != cowModeNormal {
			c.advanceRetreat(player, space)
		} else {
			c.updateNormal(player, space, cmds, callEdge, shoutEdge)
		}
	} else if !wild && player != nil && !c.Immobile() && c.interaction != nil {
		res := c.interaction.HandleInput(player, cmds)
		if res.Activated && !c.activated {
			c.activated = true
			c.halt()
			if c.onActivate != nil {
				c.onActivate()
			}
			return nil
		}
	}

	if c.onFrame != nil {
		c.onFrame(player)
	}
	c.halt()
	return c.IsoCharacter.Update(space)
}

func (c *WildCowNPC) updateNormal(
	player body.Collidable,
	space body.BodiesSpace,
	cmds input.PlayerCommands,
	callEdge, shoutEdge bool,
) {
	distance := c.gapDistance(player)
	awareness := distance <= c.awarenessRadius
	spook := distance <= c.spookRadius

	if awareness && !c.approach {
		c.approach = true
		if c.onApproach != nil {
			c.onApproach()
		}
	}

	complete := c.animal.Progress().Complete
	spookEntered := spook && !c.wasInSpook
	fail := !complete && ((awareness && (spookEntered || playerDashing(player))) ||
		(shoutEdge && distance <= c.interactRadius))
	if fail && c.animal.Mood() != animals.MoodHostile {
		c.failAttempt(player, space)
	} else {
		switch c.animal.Mood() {
		case animals.MoodDocile:
			if awareness && !complete {
				c.animal.SetMood(animals.MoodStressed)
			}
		case animals.MoodStressed:
			if !awareness || complete {
				c.animal.SetMood(animals.MoodDocile)
			} else if callEdge {
				c.call(player, space)
			}
		case animals.MoodHostile:
			if !awareness {
				c.animal.SetMood(animals.MoodDocile)
			}
		}
		c.advanceMoodMovement(player, space)
	}
	c.wasInSpook = spook

	if c.interaction != nil {
		res := c.interaction.HandleInput(player, cmds)
		if res.Captured && c.onCapture != nil {
			c.onCapture()
		}
	}
}

func (c *WildCowNPC) call(player body.Collidable, space body.BodiesSpace) {
	if c.animal == nil || c.animal.Lifecycle() != animals.LifecycleWild {
		return
	}
	if c.animal.Progress().Complete {
		return
	}
	rule, ok := c.animal.Rule().(stepRule)
	if !ok {
		return
	}
	step, ok := rule.NextStep()
	if !ok {
		return
	}
	c.animal.ApplyTamingEvent(animals.Event{
		AnimalID: c.animal.ID(),
		Kind:     animals.TriggerStep,
		Step:     step,
	})
	if ps, ok := c.store.(progressStore); ok {
		ps.SetAnimalProgress(c.animal.ID(), c.animal.Progress().Progress)
	}
	c.animal.SetMood(animals.MoodDocile)
	c.wasInSpook = false
	if c.animal.Progress().Complete {
		return
	}

	// Root the player briefly so the cow can walk away.
	c.startRoot(player, CowCallRootFrames, 0, 0)

	c.retreatX, c.retreatY = c.pickRetreatTarget(player, space)
	c.retreatFrames = 2 * CowRetreatFrames // time limit; a free path takes half
	c.mode = cowModeRetreat
}

// pickRetreatTarget returns the spot a calm call sends the animal to. It
// prefers straight away from the player and turns aside when something is in
// the way. When every direction is blocked it takes the longest free one.
func (c *WildCowNPC) pickRetreatTarget(player body.Collidable, space body.BodiesSpace) (int, int) {
	away := 0.0
	if player != nil {
		dx, dy := footGap(player, c)
		if dx != 0 || dy != 0 {
			away = math.Atan2(dy, dx)
		}
	}
	x, y := c.GetPositionMin()
	bestX, bestY, best := x, y, 0.0
	for _, turn := range []float64{0, 30, -30, 60, -60, 90, -90} {
		sin, cos := math.Sincos(away + turn*math.Pi/180)
		for walked := 0.0; walked < c.retreatDistance; {
			walked = math.Min(walked+cowRetreatProbePx, c.retreatDistance)
			nx := x + int(math.Round(cos*walked))
			ny := y + int(math.Round(sin*walked))
			if lx, ly := c.limitToRoam(space, nx, ny); lx != nx || ly != ny || !canAnimalOccupy(space, c, nx, ny) {
				break
			}
			if walked > best {
				bestX, bestY, best = nx, ny, walked
			}
		}
		if best >= c.retreatDistance {
			break
		}
	}
	return bestX, bestY
}

// limitToRoam keeps a target position inside the map and the roam area.
func (c *WildCowNPC) limitToRoam(space body.BodiesSpace, x, y int) (int, int) {
	x, y = clampBodyPosition(space, c, x, y)
	if c.roam.Empty() {
		return x, y
	}
	shape := c.GetShape()
	x = max(c.roam.Min.X, min(x, c.roam.Max.X-shape.Width()))
	y = max(c.roam.Min.Y, min(y, c.roam.Max.Y-shape.Height()))
	return x, y
}

// walkTo moves the animal one step inside its roam area, around obstacles, and
// reports whether it moved.
func (c *WildCowNPC) walkTo(space body.BodiesSpace, x, y int) bool {
	x, y = c.limitToRoam(space, x, y)
	x, y = moveAnimalPosition(space, c, x, y)
	return stepAnimal(c, x, y)
}

// advanceMoodMovement moves the cow by mood. It never moves toward the player:
// calm cows wander near their home spot, stressed cows stay still, and
// hostile cows run directly away from the player. Tame and captured cows stay
// still.
func (c *WildCowNPC) advanceMoodMovement(player body.Collidable, space body.BodiesSpace) {
	if c.animal == nil || c.animal.Progress().Complete {
		return
	}
	switch c.animal.Mood() {
	case animals.MoodDocile:
		if c.gapDistance(player) > c.awarenessRadius {
			c.advanceWander(player, space)
		}
	case animals.MoodHostile:
		c.advanceFlee(player, space)
	}
}

func (c *WildCowNPC) advanceWander(player body.Collidable, space body.BodiesSpace) {
	x, y := c.GetPositionMin()
	targetDist := math.Hypot(float64(c.wanderTargetX-x), float64(c.wanderTargetY-y))
	if c.wanderFrames <= 0 || targetDist <= wildCowWanderStopPx {
		c.pickWanderTarget()
		targetDist = math.Hypot(float64(c.wanderTargetX-x), float64(c.wanderTargetY-y))
	}
	if targetDist <= wildCowWanderStopPx {
		return
	}
	dx := float64(c.wanderTargetX - x)
	dy := float64(c.wanderTargetY - y)
	step := math.Min(wildCowWanderSpeed, targetDist)
	nx := x + int(math.Round(dx/targetDist*step))
	ny := y + int(math.Round(dy/targetDist*step))
	if player != nil && c.stepMovesTowardPlayer(nx, ny, player) {
		c.wanderFrames = 0
		return
	}
	if !c.walkTo(space, nx, ny) {
		c.wanderFrames = 0
	}
	c.wanderFrames--
}

func (c *WildCowNPC) pickWanderTarget() {
	c.rng = c.rng*1664525 + 1013904223
	offsetX := int(c.rng>>16)%(int(wildCowWanderRadius)*2+1) - int(wildCowWanderRadius)
	c.rng = c.rng*1664525 + 1013904223
	offsetY := int(c.rng>>16)%(int(wildCowWanderRadius)*2+1) - int(wildCowWanderRadius)
	c.wanderTargetX = c.homeX + offsetX
	c.wanderTargetY = c.homeY + offsetY
	c.wanderFrames = wildCowWanderMaxFrames
}

func (c *WildCowNPC) stepMovesTowardPlayer(nx, ny int, player body.Collidable) bool {
	cx, cy := bodyFoot(c)
	px, py := bodyFoot(player)
	before := math.Hypot(float64(px-cx), float64(py-cy))
	shape := c.GetShape()
	ax := nx + shape.Width()/2
	ay := ny + shape.Height()
	after := math.Hypot(float64(px-ax), float64(py-ay))
	return after < before
}

func (c *WildCowNPC) advanceFlee(player body.Collidable, space body.BodiesSpace) {
	ux, uy := 1.0, 0.0
	if player != nil {
		dx, dy := footGap(player, c)
		if d := math.Hypot(dx, dy); d > 0 {
			ux, uy = dx/d, dy/d
		}
	}
	x, y := c.GetPositionMin()
	nx := x + int(math.Round(ux*wildCowFleeSpeed))
	ny := y + int(math.Round(uy*wildCowFleeSpeed))
	c.walkTo(space, nx, ny)
}

// advanceRetreat walks the animal to its retreat spot. It stops early when
// something new blocks the way.
func (c *WildCowNPC) advanceRetreat(player body.Collidable, space body.BodiesSpace) {
	x, y := c.GetPositionMin()
	dx, dy := float64(c.retreatX-x), float64(c.retreatY-y)
	dist := math.Hypot(dx, dy)
	c.retreatFrames--
	if dist == 0 || c.retreatFrames <= 0 {
		c.finishRetreat(player)
		return
	}
	step := math.Min(c.retreatDistance/CowRetreatFrames, dist)
	if !c.walkTo(space, x+int(math.Round(dx/dist*step)), y+int(math.Round(dy/dist*step))) {
		c.finishRetreat(player)
	}
}

// finishRetreat makes the current spot the animal's new home. A player who
// followed it into the spook radius does not count as a new scare.
func (c *WildCowNPC) finishRetreat(player body.Collidable) {
	c.homeX, c.homeY = c.GetPositionMin()
	c.wanderFrames = 0
	c.mode = cowModeNormal
	if player != nil {
		c.wasInSpook = c.gapDistance(player) <= c.spookRadius
	}
}

// returnToReset puts the animal back on its reset point after a failure.
func (c *WildCowNPC) returnToReset() {
	c.homeX, c.homeY = c.resetX, c.resetY
	c.wanderFrames = 0
	c.SetPosition(c.resetX, c.resetY)
	c.RefreshCollisions()
}

func clampBodyPosition(space body.BodiesSpace, b body.Collidable, x, y int) (int, int) {
	if space == nil {
		return x, y
	}
	provider := space.GetTilemapDimensionsProvider()
	if provider == nil {
		return x, y
	}
	// Isometric camera bounds are projected screen-space coordinates, not
	// world-space limits. Clamp wandering animals to the tilemap's world
	// dimensions instead so they stay near their map spawn markers.
	width, height := provider.GetTilemapWidth(), provider.GetTilemapHeight()
	if width <= 0 || height <= 0 {
		return x, y
	}
	shape := b.GetShape()
	maxX := width - shape.Width()
	maxY := height - shape.Height()
	if x < 0 {
		x = 0
	}
	if x > maxX {
		x = maxX
	}
	if y < 0 {
		y = 0
	}
	if y > maxY {
		y = maxY
	}
	return x, y
}

func (c *WildCowNPC) failAttempt(player body.Collidable, space body.BodiesSpace) {
	if c.animal == nil {
		return
	}
	c.animal.ApplyTamingEvent(animals.Event{
		AnimalID: c.animal.ID(),
		Kind:     animals.TriggerFailure,
	})
	if ps, ok := c.store.(progressStore); ok {
		ps.ClearAnimalProgress(c.animal.ID())
	}
	c.animal.SetMood(animals.MoodHostile)
	c.mode = cowModeNormal
	c.retreatFrames = 0
	c.halt()
	c.wasInSpook = false
	if c.failureReaction == animals.FailureChargeKnockback && player != nil {
		c.mode = cowModeCharge
		c.chargeFrames = GoatChargeFrames
		dx, dy := footGap(c, player)
		if dist := math.Hypot(dx, dy); dist > 0 {
			c.chargeDX, c.chargeDY = dx/dist, dy/dist
		} else {
			c.chargeDX, c.chargeDY = 1, 0
		}
		return
	}
	// Push Noah away from where the animal stood, before it moves.
	c.startKnockback(player, space)
	c.returnToReset()
}

// advanceCharge moves the goat toward Noah during a failed-attempt charge,
// then knocks him back and resets the goat to its spawn point.
func (c *WildCowNPC) advanceCharge(player body.Collidable, space body.BodiesSpace) {
	if player == nil {
		c.mode = cowModeNormal
		return
	}
	x, y := c.GetPositionMin()
	nx := x + int(math.Round(c.chargeDX*GoatChargeSpeed))
	ny := y + int(math.Round(c.chargeDY*GoatChargeSpeed))
	nx, ny = clampBodyPosition(space, c, nx, ny)
	stepAnimal(c, nx, ny)
	c.chargeFrames--
	if c.chargeFrames > 0 && c.gapDistance(player) > GoatChargeHitPx {
		return
	}
	c.startKnockback(player, space)
	c.returnToReset()
	c.halt()
	c.mode = cowModeNormal
	c.wasInSpook = false
}

func (c *WildCowNPC) startKnockback(player body.Collidable, _ body.BodiesSpace) {
	if player == nil {
		return
	}
	dx, dy := footGap(c, player)
	distance := math.Hypot(dx, dy)
	ux, uy := 1.0, 0.0
	if distance > 0 {
		ux, uy = dx/distance, dy/distance
	}
	c.startRoot(player, CowKnockbackFrames, ux*CowKnockbackStepPx, uy*CowKnockbackStepPx)
}

func (c *WildCowNPC) startRoot(player body.Collidable, frames int, dx, dy float64) {
	if player == nil {
		return
	}
	c.rootFrames = frames
	c.rootDX = dx
	c.rootDY = dy
	if freezeable, ok := player.(interface{ GetCharacter() *actors.Character }); ok {
		if character := freezeable.GetCharacter(); character != nil {
			character.SetFreeze(true)
		}
	}
}

func (c *WildCowNPC) advanceRoot(player body.Collidable, space body.BodiesSpace) {
	if c.rootFrames <= 0 || player == nil {
		return
	}
	if c.rootDX != 0 || c.rootDY != 0 {
		x, y := player.GetPositionMin()
		nx := x + int(math.Round(c.rootDX))
		ny := y + int(math.Round(c.rootDY))
		nx, ny = knockBackPosition(space, player, nx, ny)
		player.SetPosition(nx, ny)
		if refresher, ok := player.(interface{ RefreshCollisions() }); ok {
			refresher.RefreshCollisions()
		}
	}
	c.rootFrames--
	if c.rootFrames == 0 {
		if freezeable, ok := player.(interface{ GetCharacter() *actors.Character }); ok {
			if character := freezeable.GetCharacter(); character != nil {
				character.SetFreeze(false)
			}
		}
	}
}

func playerDashing(player body.Collidable) bool {
	stateful, ok := player.(interface{ State() actors.ActorStateEnum })
	if !ok {
		return false
	}
	return stateful.State() == kitstates.StateDashing
}

func (c *WildCowNPC) halt() {
	c.SetVelocity(0, 0)
	c.SetAcceleration(0, 0)
}
