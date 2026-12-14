package gameisometricphase

import (
	"github.com/boilerplate/ebiten-template/internal/engine/app"
	gameplayer "github.com/boilerplate/ebiten-template/internal/game/entity/actors/player"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

// demoPlayerSprite is the Noah sprite definition built by the player package.
const demoPlayerSprite = gameplayer.NoahSpritePath

// demoPlayerSpeed is the tuned pace on the horizontal screen axis, in pixels
// per frame. Vertical movement is scaled from it by demoVerticalSpeedFactor so
// the isometric perspective still reads without the harsh 2:1 slowdown:
// 1.45 horizontal → ~1.16 vertical, with diagonals on the tile lines between.
const demoPlayerSpeed = gameplayer.NoahScreenSpeed

// demoVerticalSpeedFactor keeps vertical movement a little slower than
// horizontal. 1 would make both equal; TileH/TileW (0.5 for this map) would be
// physically constant ground speed.
const demoVerticalSpeedFactor = gameplayer.NoahVerticalSpeedFactor

// newIsoPlayer builds the game-layer Noah actor for the isometric scene.
func newIsoPlayer(ctx *app.AppContext) (isometricphasescene.Player, error) {
	player, err := gameplayer.NewNoahPlayer(ctx, IsoConfig)
	if err != nil {
		return nil, err
	}
	return player, nil
}
