package gamenpcs

import (
	"image"
	"math"
	"math/rand"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

const (
	// VillagerSpritePath is the shared placeholder human sprite definition.
	VillagerSpritePath = "assets/entities/npcs/villager.json"

	// VillagerWanderSpeed is the villager's pace on the horizontal screen
	// axis, in pixels per frame. It is slower than Noah so the NPC reads as a
	// casual walker.
	VillagerWanderSpeed = 0.7

	// VillagerWanderRadius is how far the villager may walk from its spawn
	// point, in world pixels, before it turns back.
	VillagerWanderRadius = 128.0

	// VillagerIdleMinFrames and VillagerIdleMaxFrames bound the rest between
	// walks.
	VillagerIdleMinFrames = 60
	VillagerIdleMaxFrames = 180

	// VillagerWalkMinFrames and VillagerWalkMaxFrames bound one walk.
	VillagerWalkMinFrames = 45
	VillagerWalkMaxFrames = 120

	// VillagerInteractRange is the world-pixel margin around the villager's
	// collision rectangle for the touch-range talk interaction.
	VillagerInteractRange = 32

	// VillagerInteractPriority defers to interactables with the default
	// priority 0, such as exits and harvest nodes.
	VillagerInteractPriority = 1

	// VillagerPrompt is the talk prompt shown while the villager is in range.
	VillagerPrompt = "Talk"
)

// VillagerConfig describes one generic human NPC spawn.
type VillagerConfig struct {
	ID     string
	X, Y   int
	Lines  []string
	OnTalk func(id string)
	Seed   int64
}

// VillagerNPC is a generic human NPC: it wanders near its spawn point without
// blocking movement and talks through the existing dialogue manager. It reads
// no input and repeats the same data lines on every talk.
type VillagerNPC struct {
	*isoactor.IsoCharacter
	cfg        isometrickit.IsoConfig
	ctx        *app.AppContext
	lines      []string
	onTalk     func(string)
	speed      float64
	radius     float64
	rnd        *rand.Rand
	home       image.Point
	moving     bool
	timer      int
	vx16, vy16 int
}

// NewVillagerNPC builds one generic human NPC from a spawn point.
func NewVillagerNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spec VillagerConfig,
) (*VillagerNPC, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[actors.StatData](ctx.Assets, VillagerSpritePath)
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

	if err := builder.ConfigureCharacter(character, spriteData, statData, stateMap, spec.ID); err != nil {
		return nil, err
	}

	// The villager ignores WASD, so it drops the player movement skill.
	// Steering sets a world velocity through the movement model.
	character.ClearSkills()
	if err := character.SetMaxSpeed(0); err != nil {
		return nil, err
	}
	character.SetPosition(spec.X, spec.Y)
	character.SetID(spec.ID)
	// A villager never blocks Noah or other actors.
	character.SetIsObstructive(false)
	character.RefreshCollisions()

	seed := spec.Seed
	if seed == 0 {
		seed = int64(spec.X)*1571 + int64(spec.Y)
	}
	shape := character.GetShape()
	npc := &VillagerNPC{
		IsoCharacter: character,
		cfg:          cfg,
		ctx:          ctx,
		lines:        append([]string{}, spec.Lines...),
		onTalk:       spec.OnTalk,
		speed:        VillagerWanderSpeed,
		radius:       VillagerWanderRadius,
		rnd:          rand.New(rand.NewSource(seed)),
		home:         image.Point{X: spec.X + shape.Width()/2, Y: spec.Y + shape.Height()},
	}
	npc.timer = npc.idleFrames()

	return npc, nil
}

// Update wanders, then advances the character.
func (v *VillagerNPC) Update(space body.BodiesSpace) error {
	v.wander()
	return v.IsoCharacter.Update(space)
}

// SetRandomSeed replaces the random source, so tests can pin a walk sequence.
func (v *VillagerNPC) SetRandomSeed(seed int64) {
	v.rnd = rand.New(rand.NewSource(seed))
}

// SetWanderRadius sets how far the villager may walk from its spawn point.
// Values that are not positive restore VillagerWanderRadius.
func (v *VillagerNPC) SetWanderRadius(worldPx float64) {
	if worldPx <= 0 {
		worldPx = VillagerWanderRadius
	}
	v.radius = worldPx
}

// WanderRadius returns the wander radius in world pixels.
func (v *VillagerNPC) WanderRadius() float64 {
	return v.radius
}

// WanderSpeed returns the villager's screen-space pace in pixels per frame.
func (v *VillagerNPC) WanderSpeed() float64 {
	return v.speed
}

// Moving reports whether the villager is walking now.
func (v *VillagerNPC) Moving() bool {
	return v.moving
}

// Lines returns the dialogue lines this villager repeats on every talk.
func (v *VillagerNPC) Lines() []string {
	return append([]string{}, v.lines...)
}

// SetOnTalk installs the callback run after a talk starts. The scene uses it to
// record the talk in the session.
func (v *VillagerNPC) SetOnTalk(fn func(id string)) {
	v.onTalk = fn
}

// CanInteract reports whether the player is in touch range of the villager.
func (v *VillagerNPC) CanInteract(player body.Collidable) bool {
	if v == nil || player == nil {
		return false
	}
	nodeRects := villagerRects(v)
	playerRects := villagerRects(player)
	for _, nr := range nodeRects {
		expanded := nr.Inset(-VillagerInteractRange)
		for _, pr := range playerRects {
			if expanded.Overlaps(pr) {
				return true
			}
		}
	}
	return false
}

// Interact opens the villager's dialogue in the bottom box and records the
// talk in the session through the OnTalk callback. It changes no gameplay
// state.
func (v *VillagerNPC) Interact(player body.Collidable) {
	if !v.CanInteract(player) {
		return
	}
	if v.ctx != nil && v.ctx.DialogueManager != nil && len(v.lines) > 0 {
		v.ctx.DialogueManager.ShowMessages(v.lines, "bottom", 0)
	}
	if v.onTalk != nil {
		v.onTalk(v.ID())
	}
}

// InteractionPrompt returns the talk label shown while the villager is in
// range. The HUD adds the `[E]` key prefix.
func (v *VillagerNPC) InteractionPrompt() string {
	return VillagerPrompt
}

// InteractionPriority returns the villager's interaction priority. Higher
// numbers lose to interactables with the default priority 0, so exits win when
// both are in range.
func (v *VillagerNPC) InteractionPriority() int {
	return VillagerInteractPriority
}

// wander runs the idle and walk timers. Each walk sets one world velocity, and
// each rest clears it, so the character shows Walking or Idle from the motion.
func (v *VillagerNPC) wander() {
	if v.Immobile() {
		v.rest()
		return
	}

	v.timer--
	if v.timer > 0 {
		if v.moving {
			v.SetVelocity(v.vx16, v.vy16)
			return
		}
		v.halt()
		return
	}

	if v.moving {
		v.rest()
		return
	}
	v.beginWalk()
}

// rest stops the villager and starts the next idle period.
func (v *VillagerNPC) rest() {
	v.moving = false
	v.timer = v.idleFrames()
	v.halt()
}

// beginWalk picks a direction and starts the next walk.
func (v *VillagerNPC) beginWalk() {
	sx, sy := v.pickDirection()
	v.vx16, v.vy16 = screenVelocityToWorld(v.cfg, sx*v.speed, sy*v.speed)
	v.moving = true
	v.timer = v.walkFrames()
	v.SetVelocity(v.vx16, v.vy16)
}

// pickDirection returns a unit screen direction. The villager heads back to
// its spawn point once it is past the wander radius; otherwise the direction
// is random.
func (v *VillagerNPC) pickDirection() (sx, sy float64) {
	dx, dy := v.gapHome()
	if math.Hypot(dx, dy) > v.radius {
		sx, sy = v.cfg.ScreenVectorFromWorld(dx, dy)
	} else {
		sx, sy = v.randomScreenDirection()
	}

	mag := math.Hypot(sx, sy)
	if mag == 0 {
		return 1, 0
	}
	return sx / mag, sy / mag
}

// randomScreenDirection returns one of the eight screen facings.
func (v *VillagerNPC) randomScreenDirection() (sx, sy float64) {
	const diag = 0.7071067811865476
	directions := [8][2]float64{
		{1, 0}, {diag, diag}, {0, 1}, {-diag, diag},
		{-1, 0}, {-diag, -diag}, {0, -1}, {diag, -diag},
	}
	d := directions[v.rnd.Intn(len(directions))]
	return d[0], d[1]
}

// gapHome returns the world-space vector from the villager foot anchor to the
// anchor of its spawn point.
func (v *VillagerNPC) gapHome() (dx, dy float64) {
	x, y := footAnchor(v)
	return float64(v.home.X - x), float64(v.home.Y - y)
}

// idleFrames returns a random rest length inside the idle bounds.
func (v *VillagerNPC) idleFrames() int {
	return VillagerIdleMinFrames + v.rnd.Intn(VillagerIdleMaxFrames-VillagerIdleMinFrames)
}

// walkFrames returns a random walk length inside the walk bounds.
func (v *VillagerNPC) walkFrames() int {
	return VillagerWalkMinFrames + v.rnd.Intn(VillagerWalkMaxFrames-VillagerWalkMinFrames)
}

// halt clears the body motion so the character falls back to Idle.
func (v *VillagerNPC) halt() {
	v.SetVelocity(0, 0)
	v.SetAcceleration(0, 0)
}

func villagerRects(b body.Collidable) []image.Rectangle {
	rects := b.CollisionPosition()
	if len(rects) > 0 {
		return rects
	}
	return []image.Rectangle{b.Position()}
}
