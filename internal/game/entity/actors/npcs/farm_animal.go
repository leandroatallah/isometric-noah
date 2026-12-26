package gamenpcs

import (
	"fmt"
	"hash/fnv"
	"image"
	"math"
	"math/rand"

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
	// FarmInteractRadius is the world-pixel interaction radius around a farm
	// roster animal.
	FarmInteractRadius = 96

	// FarmWanderRadius is how far a farm roster animal may wander from its
	// spawn foot anchor, in world pixels.
	FarmWanderRadius = 96.0

	// FarmWanderScreenSpeed is the animal's pace on the horizontal screen axis
	// while wandering, in pixels per frame.
	FarmWanderScreenSpeed = 0.9

	// FarmIdleMinFrames and FarmIdleMaxFrames bound the rest between walks.
	FarmIdleMinFrames = 60
	FarmIdleMaxFrames = 180

	// FarmWalkMinFrames and FarmWalkMaxFrames bound one walk.
	FarmWalkMinFrames = 45
	FarmWalkMaxFrames = 120

	farmStatusLabel   = "At farm"
	farmFootTolerance = 1.0
)

// FarmAnimalConfig describes one owned animal in the hub farm roster.
type FarmAnimalConfig struct {
	ID       string
	Name     string
	Kind     string // "dog", "cow", "horse", "goat", or "wolf"
	Use      animals.UseKind
	Location string
	X, Y     int
}

// FarmAnimalNPC is a captured, wandering owned animal on the farm. It exposes
// its captured animal model and activation interaction so the scene can reuse
// the same prompts, status overlay, and activation flow as map animals.
type FarmAnimalNPC struct {
	*isoactor.IsoCharacter
	cfg         isometrickit.IsoConfig
	animal      *animals.Animal
	interaction *animals.Interaction
	player      func() (body.Collidable, bool)
	onActivate  func()
	onFrame     func(body.Collidable)
	activated   bool
	rnd         *rand.Rand
	home        image.Point
	target      image.Point
	radius      float64
	speed       float64
	moving      bool
	timer       int
}

// NewFarmAnimalNPC builds one owned farm animal from a roster record and spawn
// position. Unknown kinds return an error.
func NewFarmAnimalNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spec FarmAnimalConfig,
	store animals.Store,
) (*FarmAnimalNPC, error) {
	var spritePath string
	switch spec.Kind {
	case "dog":
		spritePath = dogSprite
	case "cow":
		spritePath = cowSprite
	case "horse":
		spritePath = horseSprite
	case "goat":
		spritePath = goatSprite
	case "wolf":
		spritePath = wolfSprite
	default:
		return nil, fmt.Errorf("unknown farm animal kind %q", spec.Kind)
	}

	farm, err := newFarmCharacter(ctx, cfg, spritePath, spec.X, spec.Y, spec.ID)
	if err != nil {
		return nil, err
	}

	name := spec.Name
	if name == "" {
		name = spec.Kind
	}
	animal := animals.NewAnimal(animals.Config{
		ID:        spec.ID,
		Location:  spec.Location,
		Name:      name,
		Behaviour: animals.BehaviourDocile,
		Mood:      animals.MoodDocile,
		Use:       spec.Use,
		Rule:      animals.NewAutomaticRule(),
	})
	animal.SetStatusLabel(func(*animals.Animal) string { return farmStatusLabel })
	animal.Capture()

	interaction := animals.NewInteraction(animal, farm, cfg, store)
	interaction.SetRangePx(FarmInteractRadius)
	if input.CommandsReader != nil {
		interaction.SyncInputState(input.CommandsReader())
	} else {
		interaction.SyncInputState(input.PlayerCommands{})
	}

	footX, footY := footAnchor(farm)
	npc := &FarmAnimalNPC{
		IsoCharacter: farm,
		cfg:          cfg,
		animal:       animal,
		interaction:  interaction,
		rnd:          rand.New(rand.NewSource(farmAnimalSeed(spec.ID, spec.X, spec.Y))),
		home:         image.Point{X: footX, Y: footY},
		target:       image.Point{X: footX, Y: footY},
		radius:       FarmWanderRadius,
		speed:        FarmWanderScreenSpeed / cfg.ScaleOr1(),
	}
	npc.timer = npc.idleFrames()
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

// newFarmCharacter loads a farm animal character with no player movement skill.
func newFarmCharacter(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spritePath string,
	x, y int,
	id string,
) (*isoactor.IsoCharacter, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[actors.StatData](ctx.Assets, spritePath)
	if err != nil {
		return nil, err
	}
	stateMap, err := builder.BuildStateMap(spriteData)
	if err != nil {
		return nil, err
	}
	character, err := isoactor.NewIsoCharacter(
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
	if err := builder.ConfigureCharacter(character, spriteData, statData, stateMap, id); err != nil {
		return nil, err
	}
	character.ClearSkills()
	if err := character.SetMaxSpeed(0); err != nil {
		return nil, err
	}
	character.SetPosition(x, y)
	character.SetID(id)
	character.RefreshCollisions()
	return character, nil
}

func farmAnimalSeed(id string, x, y int) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	return int64(h.Sum64()) ^ int64(x)*1571 ^ int64(y)*7919
}

// Animal returns the captured animal model owned by this actor.
func (f *FarmAnimalNPC) Animal() *animals.Animal {
	if f == nil {
		return nil
	}
	return f.animal
}

// Interaction returns the activation handler for this actor.
func (f *FarmAnimalNPC) Interaction() *animals.Interaction {
	if f == nil {
		return nil
	}
	return f.interaction
}

// SetOnActivated installs the callback run once when activation succeeds.
func (f *FarmAnimalNPC) SetOnActivated(fn func()) {
	if f == nil {
		return
	}
	f.onActivate = fn
}

// SetOnFrame installs a per-update callback used by the scene to refresh the
// shared status overlay.
func (f *FarmAnimalNPC) SetOnFrame(fn func(body.Collidable)) {
	if f == nil {
		return
	}
	f.onFrame = fn
}

// SetOnApproach is a no-op: farm animals are already captured.
func (f *FarmAnimalNPC) SetOnApproach(_ func()) {}

// SetOnCapture is a no-op: farm animals are already captured.
func (f *FarmAnimalNPC) SetOnCapture(_ func()) {}

// CallPrompt returns "" because farm animals have no vocal taming action.
func (f *FarmAnimalNPC) CallPrompt(_ body.Collidable) string { return "" }

// Hint returns "" because farm animals have no hostile hint.
func (f *FarmAnimalNPC) Hint(_ body.Collidable) string { return "" }

// WanderRadius returns the farm wander radius in world pixels.
func (f *FarmAnimalNPC) WanderRadius() float64 {
	if f == nil {
		return 0
	}
	return f.radius
}

// Moving reports whether the animal is walking now.
func (f *FarmAnimalNPC) Moving() bool {
	if f == nil {
		return false
	}
	return f.moving
}

// Activated reports whether activation already fired.
func (f *FarmAnimalNPC) Activated() bool {
	if f == nil {
		return false
	}
	return f.activated
}

// Update wanders, handles activation input, refreshes the overlay, then
// advances the character.
func (f *FarmAnimalNPC) Update(space body.BodiesSpace) error {
	if f == nil || f.IsoCharacter == nil {
		return nil
	}
	prevX, prevY := f.GetPositionMin()
	f.wander(space)

	var player body.Collidable
	if f.player != nil {
		player, _ = f.player()
	}
	cmds := input.PlayerCommands{}
	if input.CommandsReader != nil {
		cmds = input.CommandsReader()
	}
	if player != nil && !f.Immobile() && f.interaction != nil {
		res := f.interaction.HandleInput(player, cmds)
		if res.Activated && !f.activated {
			f.activated = true
			f.moving = false
			f.halt()
			if f.onActivate != nil {
				f.onActivate()
			}
			return nil
		}
	}

	if f.onFrame != nil {
		f.onFrame(player)
	}
	if err := f.IsoCharacter.Update(space); err != nil {
		return err
	}
	curX, curY := f.GetPositionMin()
	if !canAnimalOccupy(space, f, curX, curY) {
		f.SetPosition(prevX, prevY)
		f.RefreshCollisions()
		f.rest()
		return nil
	}
	f.clampInSpace(space)
	return nil
}

func (f *FarmAnimalNPC) wander(space body.BodiesSpace) {
	if f.activated || f.Immobile() {
		f.rest()
		return
	}
	f.timer--
	if f.moving {
		if f.timer <= 0 {
			f.rest()
			return
		}
		f.steerToTarget()
		return
	}
	if f.timer > 0 {
		f.halt()
		return
	}
	f.beginWalk(space)
}

func (f *FarmAnimalNPC) beginWalk(space body.BodiesSpace) {
	cx, cy := footAnchor(f)
	tx, ty := f.home.X, f.home.Y
	shape := f.GetShape()
	for range 8 {
		angle := f.rnd.Float64() * 2 * math.Pi
		dist := f.rnd.Float64() * f.radius
		nx := f.home.X + int(math.Round(math.Cos(angle)*dist))
		ny := f.home.Y + int(math.Round(math.Sin(angle)*dist))
		if nx == cx && ny == cy {
			continue
		}
		if !canAnimalOccupy(space, f, nx-shape.Width()/2, ny-shape.Height()) {
			continue
		}
		tx, ty = nx, ny
		break
	}
	f.target = image.Point{X: tx, Y: ty}
	f.moving = true
	f.timer = f.walkFrames()
	f.steerToTarget()
}

func (f *FarmAnimalNPC) steerToTarget() {
	cx, cy := footAnchor(f)
	dx := float64(f.target.X - cx)
	dy := float64(f.target.Y - cy)
	dist := math.Hypot(dx, dy)
	if dist <= farmFootTolerance {
		f.rest()
		return
	}
	step := math.Min(f.speed, dist)
	ux, uy := dx/dist, dy/dist
	f.SetVelocity(
		int(math.Round(ux*step*16)),
		int(math.Round(uy*step*16)),
	)
}

func (f *FarmAnimalNPC) rest() {
	f.moving = false
	f.timer = f.idleFrames()
	f.halt()
}

func (f *FarmAnimalNPC) halt() {
	f.SetVelocity(0, 0)
	f.SetAcceleration(0, 0)
}

func (f *FarmAnimalNPC) clampInSpace(space body.BodiesSpace) {
	x, y := f.GetPositionMin()
	nx, ny := clampBodyPosition(space, f, x, y)
	if nx != x || ny != y {
		f.SetPosition(nx, ny)
		f.RefreshCollisions()
	}
}

func (f *FarmAnimalNPC) idleFrames() int {
	return FarmIdleMinFrames + f.rnd.Intn(FarmIdleMaxFrames-FarmIdleMinFrames)
}

func (f *FarmAnimalNPC) walkFrames() int {
	return FarmWalkMinFrames + f.rnd.Intn(FarmWalkMaxFrames-FarmWalkMinFrames)
}
