package gameisometricphase

import (
	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

const demoPlayerSprite = "assets/entities/player/cody.json"

// demoPlayerSpeed is the tuned pace on the horizontal screen axis, in pixels
// per frame. Vertical movement is scaled from it by demoVerticalSpeedFactor so
// the isometric perspective still reads without the harsh 2:1 slowdown:
// 1.45 horizontal → ~1.16 vertical, with diagonals on the tile lines between.
const demoPlayerSpeed = 1.45

// demoVerticalSpeedFactor keeps vertical movement a little slower than
// horizontal. 1 would make both equal; TileH/TileW (0.5 for this map) would be
// physically constant ground speed.
const demoVerticalSpeedFactor = 0.8

// newIsoPlayer builds the minimal isometric player: cody's sprite sheet driven
// by IsoMovementSkill on the beat-em-up movement model. Combat wiring is
// intentionally omitted for the demo integration.
func newIsoPlayer(ctx *app.AppContext) (isometricphasescene.Player, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[actors.StatData](ctx.Assets, demoPlayerSprite)
	if err != nil {
		return nil, err
	}
	stateMap, err := builder.BuildStateMap(spriteData)
	if err != nil {
		return nil, err
	}

	player, err := isoactor.NewIsoCharacter(
		ctx,
		ctx.Assets,
		stateMap,
		spriteData,
		builder.BodyRectFromSpriteData(spriteData),
		nil,
		IsoConfig,
	)
	if err != nil {
		return nil, err
	}

	if err := builder.ConfigureCharacter(player, spriteData, statData, stateMap, "player"); err != nil {
		return nil, err
	}
	// Fractional screen speed keeps the iso feel tunable independently of the
	// shared cody stats used by the other genres.
	player.SetScreenSpeed(demoPlayerSpeed)
	player.SetVerticalSpeedFactor(demoVerticalSpeedFactor)
	// IsoMovementSkill sets velocity directly. MaxSpeed 0 disables the model's
	// scalar world-space cap, which would otherwise clip the longer world
	// vectors needed to move straight up/down on screen.
	if err := player.SetMaxSpeed(0); err != nil {
		return nil, err
	}
	player.RefreshCollisions()

	return player, nil
}
