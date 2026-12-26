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
	// CowWanderSpeed is the cow's pace on the horizontal screen axis, in pixels
	// per frame. It is slower than the dog so the animal reads as grazing.
	CowWanderSpeed = 0.9

	// CowWanderRadius is how far the cow may walk from its spawn point, in world
	// pixels, before it turns back. It keeps the animal in its pasture.
	CowWanderRadius = 320

	// CowIdleMinFrames and CowIdleMaxFrames bound the rest between walks.
	CowIdleMinFrames = 60
	CowIdleMaxFrames = 180

	// CowWalkMinFrames and CowWalkMaxFrames bound one walk.
	CowWalkMinFrames = 45
	CowWalkMaxFrames = 120
)

// CowNPC is a farm animal that walks around its spawn point at random. It reads
// no input and follows nobody: each walk picks a random screen direction, and
// the shared movement transition turns the steering into the Idle and Walking
// states, so the 8-way facing comes from the same velocity as the walk cycle.
type CowNPC struct {
	*isoactor.IsoCharacter
	cfg        isometrickit.IsoConfig
	speed      float64
	radius     float64
	rnd        *rand.Rand
	home       image.Point
	moving     bool
	timer      int
	vx16, vy16 int
}

// newCowCharacter builds the shared cow isometric character. It ignores WASD
// and steering sets its velocity directly.
func newCowCharacter(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	x, y int,
	id string,
) (*isoactor.IsoCharacter, error) {
	return newAnimalCharacter(ctx, cfg, cowSprite, x, y, id)
}

// newAnimalCharacter builds a call/mood animal character from its sprite path.
// It ignores WASD and steering sets its velocity directly.
func newAnimalCharacter(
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

	cow, err := isoactor.NewIsoCharacter(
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

	if err := builder.ConfigureCharacter(cow, spriteData, statData, stateMap, id); err != nil {
		return nil, err
	}

	// The cow ignores WASD, so it drops the player movement skill. The movement
	// model stays: steering sets a world velocity through it.
	cow.ClearSkills()
	// Steering sets velocity directly, like IsoMovementSkill, so the model must
	// not clip it to the cow's world-space MaxSpeed stat.
	if err := cow.SetMaxSpeed(0); err != nil {
		return nil, err
	}
	cow.SetPosition(x, y)
	cow.SetID(id)
	cow.RefreshCollisions()
	return cow, nil
}

// NewCowNPC builds the farm cow from the Tiled spawn point.
func NewCowNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	x, y int,
	id string,
) (*CowNPC, error) {
	cow, err := newCowCharacter(ctx, cfg, x, y, id)
	if err != nil {
		return nil, err
	}

	shape := cow.GetShape()
	npc := &CowNPC{
		IsoCharacter: cow,
		cfg:          cfg,
		speed:        CowWanderSpeed,
		radius:       CowWanderRadius,
		// Seed from the spawn point so a demo run repeats the same walk.
		rnd:  rand.New(rand.NewSource(int64(x)*1571 + int64(y))),
		home: image.Point{X: x + shape.Width()/2, Y: y + shape.Height()},
	}
	npc.timer = npc.idleFrames()

	return npc, nil
}

// Update wanders, then advances the character.
func (n *CowNPC) Update(space body.BodiesSpace) error {
	prevX, prevY := n.GetPositionMin()
	n.wander()
	if err := n.IsoCharacter.Update(space); err != nil {
		return err
	}
	curX, curY := n.GetPositionMin()
	if !canAnimalOccupy(space, n, curX, curY) {
		n.SetPosition(prevX, prevY)
		n.RefreshCollisions()
		n.rest()
	}
	return nil
}

// SetRandomSeed replaces the random source, so tests can pin a walk sequence.
func (n *CowNPC) SetRandomSeed(seed int64) {
	n.rnd = rand.New(rand.NewSource(seed))
}

// SetWanderRadius sets how far the cow may walk from its spawn point. Values
// that are not positive restore CowWanderRadius.
func (n *CowNPC) SetWanderRadius(worldPx float64) {
	if worldPx <= 0 {
		worldPx = CowWanderRadius
	}
	n.radius = worldPx
}

// WanderRadius returns the pasture radius in world pixels.
func (n *CowNPC) WanderRadius() float64 {
	return n.radius
}

// WanderSpeed returns the cow's screen-space pace in pixels per frame.
func (n *CowNPC) WanderSpeed() float64 {
	return n.speed
}

// Moving reports whether the cow is walking now. It is false while the cow rests.
func (n *CowNPC) Moving() bool {
	return n.moving
}

// wander runs the idle and walk timers. Each walk sets one world velocity, and
// each rest clears it, so the character shows Walking or Idle from the motion.
func (n *CowNPC) wander() {
	if n.Immobile() {
		n.rest()
		return
	}

	n.timer--
	if n.timer > 0 {
		if n.moving {
			n.SetVelocity(n.vx16, n.vy16)
			return
		}
		n.halt()
		return
	}

	if n.moving {
		n.rest()
		return
	}
	n.beginWalk()
}

// rest stops the cow and starts the next idle period.
func (n *CowNPC) rest() {
	n.moving = false
	n.timer = n.idleFrames()
	n.halt()
}

// beginWalk picks a direction and starts the next walk.
func (n *CowNPC) beginWalk() {
	sx, sy := n.pickDirection()
	n.vx16, n.vy16 = screenVelocityToWorld(n.cfg, sx*n.speed, sy*n.speed)
	n.moving = true
	n.timer = n.walkFrames()
	n.SetVelocity(n.vx16, n.vy16)
}

// pickDirection returns a unit screen direction. The cow heads back to its
// spawn point once it is past the pasture radius; otherwise the direction is
// random, so it wanders instead of pacing one line.
func (n *CowNPC) pickDirection() (sx, sy float64) {
	dx, dy := n.gapHome()
	if math.Hypot(dx, dy) > n.radius {
		sx, sy = n.cfg.ScreenVectorFromWorld(dx, dy)
	} else {
		sx, sy = n.randomScreenDirection()
	}

	mag := math.Hypot(sx, sy)
	if mag == 0 {
		return 1, 0
	}
	return sx / mag, sy / mag
}

// randomScreenDirection returns one of the eight screen facings.
func (n *CowNPC) randomScreenDirection() (sx, sy float64) {
	const diag = 0.7071067811865476
	directions := [8][2]float64{
		{1, 0}, {diag, diag}, {0, 1}, {-diag, diag},
		{-1, 0}, {-diag, -diag}, {0, -1}, {diag, -diag},
	}
	d := directions[n.rnd.Intn(len(directions))]
	return d[0], d[1]
}

// gapHome returns the world-space vector from the cow's foot anchor to the
// anchor of its spawn point.
func (n *CowNPC) gapHome() (dx, dy float64) {
	x, y := footAnchor(n)
	return float64(n.home.X - x), float64(n.home.Y - y)
}

// idleFrames returns a random rest length inside the idle bounds.
func (n *CowNPC) idleFrames() int {
	return CowIdleMinFrames + n.rnd.Intn(CowIdleMaxFrames-CowIdleMinFrames)
}

// walkFrames returns a random walk length inside the walk bounds.
func (n *CowNPC) walkFrames() int {
	return CowWalkMinFrames + n.rnd.Intn(CowWalkMaxFrames-CowWalkMinFrames)
}

// halt clears the body motion so the character falls back to Idle.
func (n *CowNPC) halt() {
	n.SetVelocity(0, 0)
	n.SetAcceleration(0, 0)
}
