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
	player.RefreshCollisions()

	return player, nil
}
