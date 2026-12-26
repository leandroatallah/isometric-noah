package isometric

import (
	"io/fs"
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/render/sprites"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	"github.com/boilerplate/ebiten-template/internal/kit/actors/beatemup"
	"github.com/boilerplate/ebiten-template/internal/kit/isometric"
	kitskills "github.com/boilerplate/ebiten-template/internal/kit/skills"
)

// IsoCharacter is the isometric character archetype. It wraps the engine's
// actors.Character with:
//   - BeatEmUpMovementModel for physics (8-direction XY movement, altitude axis)
//   - IsoMovementSkill for WASD → iso-axis input mapping
//   - ScreenPosition() for projecting world position to screen via IsoConfig
type IsoCharacter struct {
	*actors.Character
	cfg       isometric.IsoConfig
	moveSkill *kitskills.IsoMovementSkill
}

// NewIsoCharacter constructs an IsoCharacter. It follows the same pattern as
// NewBeatEmUpCharacter: load sprites, create character, apply render offsets,
// set movement model, register skill.
func NewIsoCharacter(
	ctx *app.AppContext,
	fsys fs.FS,
	stateMap map[string]animation.SpriteState,
	spriteData schemas.SpriteData,
	bodyRect *bodyphysics.Rect,
	blocker physicsmovement.PlayerMovementBlocker,
	cfg isometric.IsoConfig,
) (*IsoCharacter, error) {
	s, err := sprites.GetSpritesFromAssets(fsys, spriteData.Assets, stateMap)
	if err != nil {
		return nil, err
	}

	c := actors.NewCharacter(ctx, s, bodyRect)
	builder.ApplyRenderOffsets(c, spriteData, stateMap)

	ic := &IsoCharacter{
		Character: c,
		cfg:       cfg,
	}

	c.SetMovementModel(physicsmovement.NewBeatEmUpMovementModel(blocker))
	c.SetMovementTransitionHandler(beatemup.MovementTransitions)
	c.SetFaceDirection(spriteData.FacingDirection)
	c.SetFrameRate(spriteData.FrameRate)
	c.SetOwner(ic)
	moveSkill := kitskills.NewIsoMovementSkill()
	moveSkill.SetProjection(cfg.TileW, cfg.TileH, cfg.ScaleOr1())
	ic.moveSkill = moveSkill
	c.SetDirectionResolver(isoDirectionResolver(cfg, moveSkill))
	c.AddSkill(moveSkill)

	return ic, nil
}

// isoDirectionResolver maps the character's movement to one of the eight
// screen facings. World velocity is projected to screen space first, so the
// sprite the player sees matches the way the sprite moves on the diamond grid.
// While movement is rooted, movement input still drives facing so the actor can
// turn in place. Acceleration is the fallback for the frames before physics
// sets a velocity.
func isoDirectionResolver(cfg isometric.IsoConfig, moveSkill *kitskills.IsoMovementSkill) func(*actors.Character) (animation.Direction8, bool) {
	return func(c *actors.Character) (animation.Direction8, bool) {
		vx, vy := c.Velocity()
		if vx == 0 && vy == 0 {
			if moveSkill != nil && moveSkill.IsRooted() {
				if dir, ok := moveSkill.InputFacing(); ok {
					return dir, true
				}
			}
			vx, vy = c.Acceleration()
		}
		if vx == 0 && vy == 0 {
			return animation.DirectionE, false
		}
		sx, sy := cfg.ScreenVectorFromWorld(float64(vx), float64(vy))
		return animation.Direction8FromScreenVector(sx, sy)
	}
}

// FaceWorldVector turns the character toward a world-space vector. Actors that
// move by position use it, because their velocity stays zero. A zero vector
// keeps the current facing.
func (c *IsoCharacter) FaceWorldVector(dx, dy float64) {
	sx, sy := c.cfg.ScreenVectorFromWorld(dx, dy)
	if dir, ok := animation.Direction8FromScreenVector(sx, sy); ok {
		c.SetDirection(dir)
	}
}

// SetMovementRootedSource installs a predicate that suppresses translation
// while still letting movement input rotate the character's facing.
func (c *IsoCharacter) SetMovementRootedSource(source func() bool) {
	if c.moveSkill != nil {
		c.moveSkill.SetRootedSource(source)
	}
}

// SetScreenSpeed overrides the iso movement speed with a fractional value in
// horizontal-axis screen pixels per frame. The skill scales vertical motion from
// it; non-positive values fall back to the body's Speed.
func (c *IsoCharacter) SetScreenSpeed(pxPerFrame float64) {
	if c.moveSkill != nil {
		c.moveSkill.SetScreenSpeed(pxPerFrame)
	}
}

// ScreenSpeed returns the horizontal-axis screen speed override in pixels per
// frame. Zero means the body's Speed is used.
func (c *IsoCharacter) ScreenSpeed() float64 {
	if c == nil || c.moveSkill == nil {
		return 0
	}
	return c.moveSkill.ScreenSpeed()
}

// SetVerticalSpeedFactor scales vertical movement relative to horizontal. 1 is
// equal screen speed; the default is the map's TileH/TileW foreshortening.
func (c *IsoCharacter) SetVerticalSpeedFactor(factor float64) {
	if c.moveSkill != nil {
		c.moveSkill.SetVerticalSpeedFactor(factor)
	}
}

// ScreenPosition returns the projected screen position of this actor's foot
// anchor (the body's bottom-center), matching where drawProjected places the
// sprite. The scene renders with ScreenPositionF so scrolling is smooth at
// fractional speeds; this rounded value remains for integer-only callers.
//
// GetPosition16 is used instead of GetPositionMin because the latter already
// subtracts altitude (it reports the visually raised rectangle); projecting
// that value would apply the altitude twice.
func (c *IsoCharacter) ScreenPosition() (sx, sy int) {
	fx, fy := c.ScreenPositionF()
	return int(math.Round(fx)), int(math.Round(fy))
}

// ScreenPositionF is the sub-pixel variant of ScreenPosition used by the camera,
// so diagonal movement does not quantize to uneven integer scroll steps.
func (c *IsoCharacter) ScreenPositionF() (sx, sy float64) {
	x16, y16 := c.GetPosition16()
	unit := float64(fp16.To16(1))
	shape := c.GetShape()
	return c.cfg.WorldToScreenF(
		float64(x16)/unit+float64(shape.Width())/2,
		float64(y16)/unit+float64(shape.Height()),
		float64(c.Altitude()),
	)
}
