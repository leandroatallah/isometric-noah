// Package gameisometricphase wires the kit isometric phase scene with the
// game-specific player factory. The demo reuses the cody sprite sheet; proper
// isometric art comes later.
package gameisometricphase

import (
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

// IsoConfig is the demo projection. OriginX shifts the diamond so the whole
// map sits in positive screen space (6×6 map, 32×16 world tile pitch).
//
//nolint:gochecknoglobals // demo projection constant consumed by factory closures
var IsoConfig = isometrickit.IsoConfig{TileW: 32, TileH: 16, OriginX: 160}

// NewIsometricPhaseScene constructs the kit isometric scene wired with the
// game-specific player factory.
func NewIsometricPhaseScene(ctx *app.AppContext) *isometricphasescene.IsoPhaseScene {
	s, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx:             ctx,
		PlayerFactory:   newIsoPlayer,
		IsoConfig:       IsoConfig,
		RebootSceneType: scenestypes.ScenePhaseReboot,
		MenuSceneType:   scenestypes.SceneMenu,
	})
	if err != nil {
		log.Fatal(err)
	}
	return s
}
