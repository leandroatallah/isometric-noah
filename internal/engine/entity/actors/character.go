package actors

import (
	"image"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	contractscombat "github.com/boilerplate/ebiten-template/internal/engine/contracts/combat"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/context"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/debug"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/movement"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/engine/render/sprites"
	"github.com/boilerplate/ebiten-template/internal/engine/skill"
	"github.com/hajimehoshi/ebiten/v2"
)

// Character is the central entity type that combines physics, animation, and the
// actor state machine. It embeds movable/collidable/alive body components and
// delegates per-frame state transitions to handleState.
type Character struct {
	context.ContextProvider

	sprites.SpriteEntity

	*bodyphysics.MovableBody    // primary physics body; owns position and velocity
	*bodyphysics.CollidableBody // collision shape management
	*bodyphysics.AliveBody      // health and invulnerability tracking
	*space.StateCollisionManager[ActorStateEnum]

	Touchable body.Touchable // optional touch-interaction handler

	count                int                           // frame counter, incremented each Update
	state                ActorState                    // current animation/logic state
	movementState        movement.MovementState        // optional scripted movement (e.g. patrol)
	movementModel        physicsmovement.MovementModel // platform physics model
	movementBlockers     int                           // reference-counted movement lock
	invulnerabilityTimer int                           // frames remaining of post-hurt invulnerability

	direction         animation.Direction8                          // current 8-way facing
	hasDirection      bool                                          // true once a facing has been resolved
	directionResolver func(*Character) (animation.Direction8, bool) // optional per-frame facing source
	imageOptions      *ebiten.DrawImageOptions

	faction contractscombat.Faction // faction for damage resolution; default FactionNeutral

	skills            []skill.Skill      // active gameplay skills (jump, dash, …)
	stateContributors []StateContributor // optional per-frame state overrides

	// perActorInstances holds stateful ActorState instances that must be reused
	// across frames (e.g. states that carry per-actor fields like a weapon ref or
	// frame counter). NewState returns the registered instance instead of calling
	// the global stateless factory. Register via SetStateInstance.
	perActorInstances map[ActorStateEnum]ActorState

	// renderOffsets holds per-state pixel-space draw-time nudges. Applied as the
	// final translation in UpdateImageOptions; no effect on physics or collision.
	renderOffsets map[ActorStateEnum]image.Point

	// StateTransitionHandler, when non-nil, is called before the default handleState
	// logic. Return true to suppress the default transitions.
	StateTransitionHandler func(*Character) bool
	// MovementTransitionHandler, when non-nil, drives genre-specific movement
	// state transitions (Walking, Idle, Jumping, Falling, …). Registered by kit
	// genre layers (platformer, beatemup). Called after contributors.
	MovementTransitionHandler func(*Character)
	// OnStateChange is called after every successful state change with the old and new state.
	OnStateChange func(oldState, newState ActorStateEnum)
	bodyphysics.Ownership
}

// SetStateTransitionHandler sets a function that can override the default state transition logic.
func (c *Character) SetStateTransitionHandler(handler func(*Character) bool) {
	c.StateTransitionHandler = handler
}

// SetMovementTransitionHandler sets the genre-specific movement state handler.
func (c *Character) SetMovementTransitionHandler(h func(*Character)) {
	c.MovementTransitionHandler = h
}

func NewCharacter(ctx any, s sprites.SpriteMap, bodyRect *bodyphysics.Rect) *Character { // Modified signature
	spriteEntity := sprites.NewSpriteEntity(s)
	b := bodyphysics.NewBody(bodyRect)
	movable := bodyphysics.NewMovableBody(b)
	collidable := bodyphysics.NewCollidableBody(b)
	alive := bodyphysics.NewAliveBody(b)
	c := &Character{
		MovableBody:    movable,
		CollidableBody: collidable,
		AliveBody:      alive,

		SpriteEntity: spriteEntity,
		imageOptions: &ebiten.DrawImageOptions{},
	}
	// Set the owner for all body components to this Character
	// Body.Owner -> MovableBody (chosen as the primary physical representation)
	b.SetOwner(movable)
	movable.SetOwner(c)
	collidable.SetOwner(c)
	alive.SetOwner(c)

	c.StateCollisionManager = space.NewStateCollisionManager[ActorStateEnum](c)
	c.ContextProvider = &contextHolder{ctx: ctx}

	state, err := c.NewState(Idle)
	if err != nil {
		log.Fatal(err)
	}
	c.SetState(state)
	c.SetAppContext(ctx)
	return c
}

// Forwarding methods for Body to avoid ambiguous selector
// Always route via the MovableBody component
func (c *Character) ID() string {
	return c.MovableBody.ID()
}
func (c *Character) SetID(id string) {
	c.MovableBody.SetID(id)
}
func (c *Character) Position() image.Rectangle {
	return c.MovableBody.Position()
}
func (c *Character) SetPosition(x, y int) {
	c.CollidableBody.SetPosition(x, y)
}
func (c *Character) SetPosition16(x16, y16 int) {
	c.CollidableBody.SetPosition16(x16, y16)
}
func (c *Character) SetSize(width, height int) {
	c.MovableBody.SetSize(width, height)
}
func (c *Character) Scale() float64 {
	return c.MovableBody.Scale()
}
func (c *Character) SetScale(scale float64) {
	c.MovableBody.SetScale(scale)
}
func (c *Character) GetPosition16() (int, int) {
	return c.MovableBody.GetPosition16()
}
func (c *Character) GetPositionMin() (int, int) {
	return c.MovableBody.GetPositionMin()
}
func (c *Character) GetShape() body.Shape {
	return c.MovableBody.GetShape()
}

// Builder methods
func (c *Character) State() ActorStateEnum {
	return c.state.State()
}

func (c *Character) IsAnimationFinished() bool {
	if c.state == nil {
		return true
	}
	return c.state.IsAnimationFinished()
}

func (c *Character) AddCollisionRect(state ActorStateEnum, rect body.Collidable) {
	c.StateCollisionManager.AddCollisionRect(state, rect)
}

func (c *Character) GetCharacter() *Character {
	return c
}

// SetStateInstance registers a pre-built ActorState for a specific enum on this
// character. Subsequent calls to NewState or SetNewState with the same enum will
// return this instance instead of calling the global factory constructor.
func (c *Character) SetStateInstance(enum ActorStateEnum, instance ActorState) {
	if c.perActorInstances == nil {
		c.perActorInstances = make(map[ActorStateEnum]ActorState)
	}
	c.perActorInstances[enum] = instance
}

// StateInstance returns the per-actor instance registered for the given enum,
// or nil if none has been registered.
func (c *Character) StateInstance(enum ActorStateEnum) ActorState {
	if c.perActorInstances == nil {
		return nil
	}
	return c.perActorInstances[enum]
}

func (c *Character) NewState(state ActorStateEnum) (ActorState, error) {
	if inst, ok := c.perActorInstances[state]; ok {
		return inst, nil
	}
	return NewState(c.AppContext(), c, state)
}

func (c *Character) SetNewState(state ActorStateEnum) error {
	if c.state != nil && c.state.State() == state {
		return nil
	}
	s, err := c.NewState(state)
	if err != nil {
		return err
	}
	c.applyState(s)
	return nil
}

func (c *Character) SetNewStateFatal(state ActorStateEnum) {
	if c.state != nil && c.state.State() == state {
		return
	}
	s, err := c.NewState(state)
	if err != nil {
		log.Fatalf("Failed to create new state %v: %v", s, err)
	}
	c.applyState(s)
}

// SetState set a new Character state and update current collision shapes.
func (c *Character) SetState(state ActorState) {
	if c.state == nil || c.state.State() != state.State() {
		c.applyState(state)
	}
}

// applyState performs the unconditional state transition: calls OnFinish on the
// previous state, installs the new state, calls OnStart, and refreshes collisions.
func (c *Character) applyState(state ActorState) {
	var oldState ActorStateEnum
	if c.state != nil {
		c.state.OnFinish()
		oldState = c.state.State()
	} else {
		oldState = -1 // Unknown/First state
	}

	c.state = state
	c.state.OnStart(c.count)
	c.RefreshCollisions()

	if c.OnStateChange != nil {
		c.OnStateChange(oldState, c.state.State())
	}
}

func (c *Character) SetMovementState(
	state movement.MovementStateEnum,
	target body.MovableCollidable,
	options ...movement.MovementStateOption,
) {
	movementState, err := movement.NewMovementState(c, state, target, options...)
	if err != nil {
		log.Fatal(err)
	}

	c.movementState = movementState
	c.movementState.OnStart()
}
func (c *Character) SwitchMovementState(state movement.MovementStateEnum) {
	target := c.MovementState().Target()
	movementState, err := movement.NewMovementState(c, state, target)
	if err != nil {
		log.Fatal(err)
	}
	c.movementState = movementState
}

func (c *Character) MovementState() movement.MovementState {
	return c.movementState
}

func (c *Character) Update(space body.BodiesSpace) error {
	if c.CollidableBody != nil && c.ID() == "player" {
		c.SetIgnoreCollisions(config.Get().IgnoreCollisions)
	}
	if c.Freeze() {
		return nil
	}
	c.count++

	for _, s := range c.skills {
		if activeSkill, ok := s.(skill.ActiveSkill); ok {
			wasActive := activeSkill.IsActive()
			activeSkill.HandleInput(c, c.movementModel, space)
			if !wasActive && activeSkill.IsActive() {
				debug.Log("skill_activated", "skill=%T player=%s key=%v", activeSkill, c.ID(), activeSkill.ActivationKey())
			}
		}
		s.Update(c, c.movementModel)
	}

	// Handle movement by Movement State - must happen BEFORE UpdateMovement
	if c.movementState != nil {
		c.movementState.Move(space)
	}

	// Update physics and apply movement
	c.UpdateMovement(space)

	// Resolve the facing after movement so the sprite matches this frame's motion.
	c.updateDirection()

	c.handleState()

	if debug.Enabled("player_state") {
		if c.ID() == "player" {
			debug.Watch("player_state", c.ID(), c.state.State())
		}
	}

	return nil
}

func (c *Character) UpdateMovement(space body.BodiesSpace) {
	if c.movementModel != nil {
		c.movementModel.Update(c, space)
	}
}

func (c *Character) UpdateImageOptions() {
	if c.imageOptions == nil {
		return
	}
	c.imageOptions.GeoM.Reset()

	sprite, mirrored, directional := c.SpriteForState(c.state.State())
	if sprite == nil || sprite.Image == nil {
		sprite, mirrored, directional = c.SpriteForState(Idle)
	}
	if sprite == nil || sprite.Image == nil {
		sprite, mirrored, directional = c.GetFirstSprite(), false, false
	}

	if sprite == nil || sprite.Image == nil {
		return
	}

	frameWidth := float64(sprite.Image.Bounds().Dy())
	frameHeight := frameWidth
	pos := c.Position()
	bodyWidth := float64(pos.Dx())
	bodyHeight := float64(pos.Dy())
	scale := c.Scale()

	fDirection := c.FaceDirection()

	if directional {
		// The sheet already shows the facing, so flip only a borrowed mirror sheet.
		fDirection = animation.FaceDirectionRight
		if mirrored {
			fDirection = animation.FaceDirectionLeft
		}
	} else if mirrored {
		// A base sheet used as the west-facing fallback (e.g. a sprite with
		// no authored east sheet, whose base art faces east) must flip.
		fDirection = animation.FaceDirectionLeft
	} else if accX, _ := c.Acceleration(); accX > 0 {
		fDirection = animation.FaceDirectionRight
	} else if accX < 0 {
		fDirection = animation.FaceDirectionLeft
	}

	c.SetFaceDirection(fDirection)

	// 1. Handle horizontal flip (before scale).
	if fDirection == animation.FaceDirectionLeft {
		c.imageOptions.GeoM.Scale(-1, 1)
		c.imageOptions.GeoM.Translate(frameWidth, 0)
	}

	// 2. Align the sprite frame's bottom-center to the physical body's bottom-center.
	// We calculate the raw offset needed to center the unscaled frame over the scaled body.
	rawOffsetX := (frameWidth - bodyWidth/scale) / 2
	rawOffsetY := (frameHeight - bodyHeight/scale)
	c.imageOptions.GeoM.Translate(-rawOffsetX, -rawOffsetY)

	// 3. Apply the character's visual scale.
	if scale != 0 && scale != 1.0 {
		c.imageOptions.GeoM.Scale(scale, scale)
	}

	// 4. Translate the whole assembly to the body's world position.
	x, y := c.GetPositionMin()
	c.imageOptions.GeoM.Translate(float64(x), float64(y))

	// 5. Per-state render offset (screen-space, post-flip, post-anchor).
	// When facing left, X is auto-mirrored to match the mirrored sprite content.
	if c.renderOffsets != nil {
		if p, ok := c.renderOffsets[c.state.State()]; ok {
			x := p.X
			if fDirection == animation.FaceDirectionLeft {
				x = -x
			}
			c.imageOptions.GeoM.Translate(float64(x), float64(p.Y))
		}
	}
}

func (c *Character) handleState() {
	if c.state == nil {
		return
	}
	c.tickInvulnerability()
	if c.handleTerminalStates() {
		return
	}
	if c.StateTransitionHandler != nil && c.StateTransitionHandler(c) {
		return
	}
	if c.Health() <= 0 && c.state.State() != Dying {
		c.SetNewStateFatal(Dying)
		return
	}
	if c.state.State() == Hurted && c.state.IsAnimationFinished() {
		c.SetNewStateFatal(Idle)
		return
	}
	if c.pollStateContributors() {
		return
	}
	if c.MovementTransitionHandler != nil {
		c.MovementTransitionHandler(c)
	}
}

func (c *Character) tickInvulnerability() {
	if c.invulnerabilityTimer > 0 {
		c.invulnerabilityTimer--
		if c.invulnerabilityTimer == 0 {
			c.SetInvulnerability(false)
		}
	}
}

// handleTerminalStates drives Dying→Dead and short-circuits on Exiting/Dying/Dead.
func (c *Character) handleTerminalStates() bool {
	state := c.state.State()
	if state == Dying && c.IsAnimationFinished() {
		c.SetNewStateFatal(Dead)
		return true
	}
	return state == Exiting || state == Dying || state == Dead
}

// pollStateContributors polls registered StateContributors.
// Skips when Hurted so the animation completes before anything overrides it.
func (c *Character) pollStateContributors() bool {
	if c.state.State() == Hurted {
		return false
	}
	for _, sc := range c.stateContributors {
		if target, ok := sc.ContributeState(c.state.State()); ok {
			if c.state.State() == target {
				return true
			}
			s, err := c.NewState(target)
			if err != nil {
				log.Fatal(err)
			}
			c.SetState(s)
			return true
		}
	}
	return false
}

func (c *Character) Hurt(damage int) {
	if c.Invulnerable() {
		return
	}

	c.LoseHealth(damage)

	// Switch to Hurt state
	state, err := c.NewState(Hurted)
	if err != nil {
		log.Fatal(err)
	}
	c.SetState(state)
	c.SetInvulnerability(true)
	c.invulnerabilityTimer = 120 // 2 seconds at 60fps
}

// TakeDamage implements contracts/combat.Damageable by delegating to Hurt.
// This preserves existing invulnerability and state-transition logic.
func (c *Character) TakeDamage(amount int) {
	c.Hurt(amount)
}

// Faction returns the character's current faction.
func (c *Character) Faction() contractscombat.Faction {
	return c.faction
}

// SetFaction sets the character's faction.
func (c *Character) SetFaction(f contractscombat.Faction) {
	c.faction = f
}

func (c *Character) SetTouchable(t body.Touchable) {
	c.Touchable = t
}

func (c *Character) Image() *ebiten.Image {
	sprite, _, _ := c.SpriteForState(c.state.State())
	if sprite == nil || sprite.Image == nil {
		// Try to fallback to idle sprite
		sprite, _, _ = c.SpriteForState(Idle)
	}
	if sprite == nil || sprite.Image == nil {
		sprite = c.GetFirstSprite()
	}

	if sprite == nil || sprite.Image == nil {
		return nil
	}

	frameHeight := sprite.Image.Bounds().Dy()
	frameWidth := frameHeight // Assume square frames as per project standard

	// AnimatedSpriteImage only cares about rect dimensions for sub-image extraction.
	frameRect := image.Rect(0, 0, frameWidth, frameHeight)
	stateDurationCount := c.state.GetAnimationCount(c.count)

	return c.AnimatedSpriteImage(sprite, frameRect, stateDurationCount, c.FrameRate())
}

func (c *Character) ImageOptions() *ebiten.DrawImageOptions {
	return c.imageOptions
}

// SetDirectionResolver installs a per-frame source for the 8-way facing. The
// resolver returns false to keep the previous facing, e.g. while standing
// still or when the actor is not moving.
func (c *Character) SetDirectionResolver(resolve func(*Character) (animation.Direction8, bool)) {
	c.directionResolver = resolve
}

// SetDirection fixes the 8-way facing and marks it resolved.
func (c *Character) SetDirection(d animation.Direction8) {
	c.direction = d
	c.hasDirection = true
}

// Direction returns the current 8-way facing. ok is false until a facing has
// been resolved, in which case the character keeps its single-sheet drawing.
func (c *Character) Direction() (animation.Direction8, bool) {
	return c.direction, c.hasDirection
}

// updateDirection polls the direction resolver, if any.
func (c *Character) updateDirection() {
	if c.directionResolver == nil {
		return
	}
	if d, ok := c.directionResolver(c); ok {
		c.SetDirection(d)
	}
}

// SpriteForState returns the sheet to draw for state at the current facing and
// whether it must be drawn mirrored. directional is true when a per-facing
// sheet was used; false means the character draws its one sheet and the
// acceleration flip applies.
func (c *Character) SpriteForState(state ActorStateEnum) (sprite *sprites.Sprite, mirrored, directional bool) {
	base := c.GetSpriteByState(state)
	if base == nil {
		return nil, false, false
	}
	if !c.hasDirection {
		return base, false, false
	}
	return base.Directional(c.direction)
}

// BlockMovement increases the count of systems blocking movement.
func (p *Character) BlockMovement() {
	p.movementBlockers++
}

// UnblockMovement decreases the count.
func (p *Character) UnblockMovement() {
	p.movementBlockers--
	if p.movementBlockers < 0 {
		p.movementBlockers = 0
	}
}

// IsPlayerMovementBlocked checks if any system is currently blocking movement.
func (p *Character) IsMovementBlocked() bool {
	return p.movementBlockers > 0
}

// Movement Model methods
func (c *Character) SetMovementModel(model physicsmovement.MovementModel) {
	c.movementModel = model
}

func (c *Character) MovementModel() physicsmovement.MovementModel {
	return c.movementModel
}

func (c *Character) AddSkill(s skill.Skill) {
	debug.Log("skill_added", "skill=%T player=%s", s, c.ID())
	c.skills = append(c.skills, s)
}

func (c *Character) Skills() []skill.Skill {
	return c.skills
}

func (c *Character) AddStateContributor(sc StateContributor) {
	c.stateContributors = append(c.stateContributors, sc)
}

func (c *Character) RemoveSkill(s skill.Skill) {
	for i, skill := range c.skills {
		if skill == s {
			c.skills = append(c.skills[:i], c.skills[i+1:]...)
			return
		}
	}
}

func (c *Character) ClearSkills() {
	c.skills = nil
}

func (c *Character) Altitude() int       { return c.MovableBody.Altitude() }
func (c *Character) Altitude16() int     { return c.MovableBody.Altitude16() }
func (c *Character) SetAltitude(a int)   { c.MovableBody.SetAltitude(a) }
func (c *Character) SetAltitude16(a int) { c.MovableBody.SetAltitude16(a) }

// SetRenderOffset registers a per-state pixel-space draw-time offset.
// X is auto-mirrored (negated) when the character faces left so the nudge
// follows the mirrored sprite content. Y is facing-independent.
func (c *Character) SetRenderOffset(state ActorStateEnum, dx, dy int) {
	if c.renderOffsets == nil {
		c.renderOffsets = make(map[ActorStateEnum]image.Point)
	}
	c.renderOffsets[state] = image.Pt(dx, dy)
}

// RenderOffset returns the resolved offset for the given state at the current facing.
// X is negated when facing left. Returns (image.Point{}, false) when no offset is registered.
func (c *Character) RenderOffset(state ActorStateEnum) (image.Point, bool) {
	if c.renderOffsets == nil {
		return image.Point{}, false
	}
	p, ok := c.renderOffsets[state]
	if !ok {
		return image.Point{}, false
	}
	if c.FaceDirection() == animation.FaceDirectionLeft {
		p.X = -p.X
	}
	return p, true
}
