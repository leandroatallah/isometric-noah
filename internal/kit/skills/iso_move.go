package kitskills

import (
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/skill"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	"github.com/hajimehoshi/ebiten/v2"
)

// IsoMovementSkill drives a body across the map's ground plane: WASD selects a
// ground direction that projects to the matching screen direction (Up = up on
// screen, Right = right, ...). Speed is specified as a pace on the screen's
// horizontal axis; the vertical axis is scaled by verticalSpeedFactor.
//
// The factor controls how much isometric foreshortening the movement honors:
//   - 1: equal screen speed in every direction (no horizontal/vertical
//     difference);
//   - TileH/TileW: physically constant ground speed, i.e. the projection's 2:1
//     foreshortening, so up/down runs at half the horizontal pace;
//   - anything in between: a softer, natural-feeling dip in vertical speed.
//
// SetProjection defaults the factor to TileH/TileW; the demo overrides it.
// The factor only warps the speed metric, never the direction.
//
// Screen directions are the diagonals of the tile grid, so the key mapping is
// simple: Up = (-col,-row), Right = (+col,-row), Down = (+col,+row), Left =
// (-col,+row). Summing a diagonal key pair cancels one axis and lands exactly on
// a tile line, which is why diagonal input walks parallel to the diamond edges.
//
// The skill sets velocity directly (like DashSkill) rather than acceleration.
// The movement model applies acceleration every frame and caps velocity at a
// single scalar world speed, which would make speed vary by direction on an
// anisotropic projection. Set the body's MaxSpeed to 0 (uncapped) so the model
// does not clip these direction-dependent world vectors. Pixel-step
// accumulation and collision resolution still run in the movement model.
type IsoMovementSkill struct {
	skill.SkillBase
	activationKey     ebiten.Key
	tileW             int
	tileH             int
	scale             float64
	screenSpeed       float64 // optional override in horizontal-axis screen px/frame; 0 = body Speed
	verticalFactor    float64 // vertical speed as a fraction of horizontal; 1 = equal screen speed
	verticalFactorSet bool
	rootedSource      func() bool
	inputFacing       animation.Direction8
	hasInputFacing    bool
}

// NewIsoMovementSkill returns an IsoMovementSkill in the Ready state configured
// for square tiles at native scale with equal screen speed in every direction.
// Call SetProjection for an isometric map.
func NewIsoMovementSkill() *IsoMovementSkill {
	s := &IsoMovementSkill{tileW: 1, tileH: 1, scale: 1, verticalFactor: 1}
	s.SetState(skill.StateReady)
	return s
}

// SetScreenSpeed overrides the body's Speed with the desired pace on the
// horizontal screen axis, in pixels per frame. Vertical and diagonal motion are
// scaled from it by verticalSpeedFactor and the projection. Non-positive values
// restore the body Speed.
func (s *IsoMovementSkill) SetScreenSpeed(pxPerFrame float64) {
	if pxPerFrame <= 0 {
		s.screenSpeed = 0
		return
	}
	s.screenSpeed = pxPerFrame
}

// ScreenSpeed returns the current horizontal-axis screen speed override in
// pixels per frame. Zero means the body Speed is used.
func (s *IsoMovementSkill) ScreenSpeed() float64 {
	if s == nil {
		return 0
	}
	return s.screenSpeed
}

// SetVerticalSpeedFactor scales vertical movement relative to horizontal. 1
// makes every screen direction equally fast; TileH/TileW (the default for an
// isometric projection) gives physically constant ground speed. Values <= 0
// reset the factor to 1.
func (s *IsoMovementSkill) SetVerticalSpeedFactor(factor float64) {
	if factor <= 0 {
		factor = 1
	}
	s.verticalFactor = factor
	s.verticalFactorSet = true
}

// SetProjection configures the map geometry used to project directions and
// build world velocities. Isometric tiles are usually wider than tall (2:1);
// scale is the screen zoom applied to the projected world. It also selects the
// default vertical speed factor (TileH/TileW, capped at 1) unless one was set
// explicitly. Invalid values fall back to 1.
func (s *IsoMovementSkill) SetProjection(tileW, tileH int, scale float64) {
	if tileW <= 0 {
		tileW = 1
	}
	if tileH <= 0 {
		tileH = 1
	}
	s.tileW = tileW
	s.tileH = tileH
	if scale <= 0 {
		s.scale = 1
	} else {
		s.scale = scale
	}
	if !s.verticalFactorSet {
		s.verticalFactor = 1
		if tileH < tileW {
			s.verticalFactor = float64(tileH) / float64(tileW)
		}
	}
}

// SetRootedSource installs a predicate that suppresses translation while it
// returns true. Movement input still updates InputFacing as long as the source
// remains rooted, so actors can turn in place (for example while charging a
// throw).
func (s *IsoMovementSkill) SetRootedSource(source func() bool) {
	s.rootedSource = source
}

// IsRooted reports whether the movement skill is currently suppressing
// translation.
func (s *IsoMovementSkill) IsRooted() bool {
	return s.rootedSource != nil && s.rootedSource()
}

// InputFacing returns the last 8-way facing derived from movement input.
func (s *IsoMovementSkill) InputFacing() (animation.Direction8, bool) {
	return s.inputFacing, s.hasInputFacing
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

// HandleInput reads WASD and sets a body velocity in the selected ground
// direction. The override (or the body Speed) is a horizontal-axis screen pace
// in pixels per frame; verticalFactor scales the vertical axis from there.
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

	// Accumulate the ground direction. Each WASD key is a diagonal of the tile
	// grid; opposite keys cancel and diagonal pairs reduce to a tile axis.
	var dirX, dirY float64
	if cmds.Up {
		dirX--
		dirY--
	}
	if cmds.Down {
		dirX++
		dirY++
	}
	if cmds.Left {
		dirX--
		dirY++
	}
	if cmds.Right {
		dirX++
		dirY--
	}
	if dirX == 0 && dirY == 0 {
		// No (or cancelling) input: decelerate quickly. The movement model's
		// friction alone would take seconds to bleed off an iso world velocity.
		if s.IsRooted() {
			b.SetVelocity(0, 0)
			b.SetAcceleration(0, 0)
			return
		}
		vx16, vy16 := b.Velocity()
		b.SetVelocity(decelerate(vx16), decelerate(vy16))
		return
	}

	speed := float64(b.Speed())
	if s.screenSpeed > 0 {
		speed = s.screenSpeed
	}

	// Project the tile-space direction to a unit screen direction. The
	// direction is exact; only the speed magnitude is adjusted below.
	scale := s.scaleOr1()
	tileW := float64(s.tileWidthOr1())
	tileH := float64(s.tileHeightOr1())
	norm := math.Hypot(dirX, dirY)
	dcol, drow := dirX/norm, dirY/norm
	sx := (dcol - drow) * tileW / 2 * scale
	sy := (dcol + drow) * tileH / 2 * scale
	mag := math.Hypot(sx, sy)
	ux, uy := sx/mag, sy/mag

	if facing, ok := animation.Direction8FromScreenVector(sx, sy); ok {
		s.inputFacing = facing
		s.hasInputFacing = true
	}
	if s.IsRooted() {
		b.SetVelocity(0, 0)
		b.SetAcceleration(0, 0)
		return
	}

	// verticalFactor warps the speed metric, not the direction: solve
	// sqrt((λ·ux)² + (λ·uy/factor)²) = speed so vertical motion runs at
	// factor× the horizontal pace. factor 1 is equal screen speed;
	// TileH/TileW is physically constant ground speed.
	factor := s.verticalFactor
	if factor <= 0 {
		factor = 1
	}
	lambda := speed / math.Hypot(ux, uy/factor)

	wx16, wy16 := s.worldFromScreen(lambda*ux, lambda*uy)
	b.SetVelocity(wx16, wy16)
}

func (s *IsoMovementSkill) scaleOr1() float64 {
	if s.scale <= 0 {
		return 1
	}
	return s.scale
}

func (s *IsoMovementSkill) tileWidthOr1() int {
	if s.tileW <= 0 {
		return 1
	}
	return s.tileW
}

func (s *IsoMovementSkill) tileHeightOr1() int {
	if s.tileH <= 0 {
		return 1
	}
	return s.tileH
}

// decelerate scales a 1/16-px velocity toward zero by the iso stop factor.
func decelerate(v16 int) int {
	const stopFactor = 0.7
	next := int(math.Round(float64(v16) * stopFactor))
	if next > -2 && next < 2 {
		// Sub-1/8-px residue would otherwise round back to itself forever.
		return 0
	}
	return next
}

// worldFromScreen inverts the isometric projection, converting a screen-space
// displacement per frame into a world-space velocity in 1/16 px units.
func (s *IsoMovementSkill) worldFromScreen(screenX, screenY float64) (int, int) {
	scale := s.scaleOr1()
	aspect := float64(s.tileWidthOr1()) / float64(s.tileHeightOr1())
	wx := (screenX + aspect*screenY) / scale
	wy := (screenY - screenX/aspect) / scale
	unit := float64(fp16.To16(1))
	return int(math.Round(wx * unit)), int(math.Round(wy * unit))
}
