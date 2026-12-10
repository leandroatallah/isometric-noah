package kitskills

import (
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/skill"
	"github.com/hajimehoshi/ebiten/v2"
)

// IsoMovementSkill drives a body using WASD input mapped to isometric world axes.
//
// In a classic diamond-grid isometric view the screen axes are rotated 45°
// relative to the world grid. The mapping is:
//
//	W (Up)    → world NE → OnMoveLeft  + OnMoveUp    (wx--, wy--)
//	S (Down)  → world SW → OnMoveRight + OnMoveDown  (wx++, wy++)
//	A (Left)  → world NW → OnMoveLeft  + OnMoveDown  (wx--, wy++)
//	D (Right) → world SE → OnMoveRight + OnMoveUp    (wx++, wy--)
//
// Diagonal combinations (e.g. W+D) produce the correct resultant direction
// because the opposing OnMoveLeft/OnMoveRight calls to the body cancel out in
// the movement model's acceleration step.
//
// Physics are delegated entirely to the BeatEmUpMovementModel; this skill only
// sets body acceleration axes.
type IsoMovementSkill struct {
	skill.SkillBase
	activationKey ebiten.Key
}

// NewIsoMovementSkill returns an IsoMovementSkill in the Ready state.
func NewIsoMovementSkill() *IsoMovementSkill {
	s := &IsoMovementSkill{}
	s.SetState(skill.StateReady)
	return s
}

// Update delegates to SkillBase (no special per-frame state transition needed).
func (s *IsoMovementSkill) Update(b body.MovableCollidable, model physicsmovement.MovementModel) {
	s.SkillBase.Update(b, model)
}

// ActivationKey returns the activation key. Movement is driven by the
// directional command set rather than a single key, so this is only used for
// debug logging. It must exist for the skill to satisfy skill.ActiveSkill,
// which is required for Character.Update to dispatch HandleInput.
func (s *IsoMovementSkill) ActivationKey() ebiten.Key {
	return s.activationKey
}

// HandleInput reads WASD from the input system and maps each key to the
// appropriate pair of world-axis acceleration calls on the body.
func (s *IsoMovementSkill) HandleInput(b body.MovableCollidable, model physicsmovement.MovementModel, _ body.BodiesSpace) {
	if blocker, ok := model.(physicsmovement.InputBlocker); ok && blocker.IsInputBlocked() {
		return
	}

	if b.Immobile() {
		b.SetVelocity(0, 0)
		b.SetAcceleration(0, 0)
		return
	}

	cmds := input.CommandsReader()
	speed := b.Speed()

	// W (Up command) = move NE on screen = world wx--, wy--
	if cmds.Up {
		b.OnMoveLeft(speed)
		b.OnMoveUp(speed)
	}

	// S (Down command) = move SW on screen = world wx++, wy++
	if cmds.Down {
		b.OnMoveRight(speed)
		b.OnMoveDown(speed)
	}

	// A (Left command) = move NW on screen = world wx--, wy++
	if cmds.Left {
		b.OnMoveLeft(speed)
		b.OnMoveDown(speed)
	}

	// D (Right command) = move SE on screen = world wx++, wy--
	if cmds.Right {
		b.OnMoveRight(speed)
		b.OnMoveUp(speed)
	}
}
