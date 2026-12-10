package isometric

import (
	"io/fs"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/render/sprites"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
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
	cfg isometric.IsoConfig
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
	c.SetFaceDirection(spriteData.FacingDirection)
	c.SetFrameRate(spriteData.FrameRate)
	c.SetOwner(ic)
	c.AddSkill(kitskills.NewIsoMovementSkill())

	return ic, nil
}

// ScreenPosition returns the screen-space pixel position for this actor by
// projecting its ground-plane world position and altitude through the stored
// IsoConfig. Use this in the scene's draw loop to place the sprite on screen.
//
// GetPosition16 is used instead of GetPositionMin because the latter already
// subtracts altitude (it reports the visually raised rectangle); projecting
// that value would apply the altitude twice.
func (c *IsoCharacter) ScreenPosition() (sx, sy int) {
	x16, y16 := c.GetPosition16()
	return c.cfg.WorldToScreen(fp16.From16(x16), fp16.From16(y16), c.Altitude())
}
