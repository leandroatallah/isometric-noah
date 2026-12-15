// Package gameisometricphase wires the kit isometric phase scene with the
// game-specific player and NPC factories.
package gameisometricphase

import (
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	enginescene "github.com/boilerplate/ebiten-template/internal/engine/scene"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

// IsoConfig is the demo projection for the Kenney isometric farm map. The map
// uses 256×128 Tiled tiles; Scale 0.25 renders one tile as 64×32 pixels so the
// world fits the 320×224 screen while keeping the Noah player readable.
//
//nolint:gochecknoglobals // demo projection constant consumed by factory closures
var IsoConfig = isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}

// NewIsometricPhaseScene constructs the kit isometric scene wired with the
// game-specific player factory.
func NewIsometricPhaseScene(ctx *app.AppContext) *isometricphasescene.IsoPhaseScene {
	s, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx:           ctx,
		PlayerFactory: newIsoPlayer,
		IsoConfig:     IsoConfig,
		InitActors: func(ts *enginescene.TilemapScene) {
			if err := enginescene.InitNPCs(ts, npcs.NewNpcFactory(gamenpcs.InitIsometricNpcMap(ctx, IsoConfig))); err != nil {
				log.Fatal(err)
			}
			// Items come from the Tiled "Items" layer. The map's trees and
			// rocks spawn here and share one material counter.
			if err := enginescene.InitItems(ts, items.NewItemFactory(gameitems.InitItemMap(ctx))); err != nil {
				log.Fatal(err)
			}
		},
		RebootSceneType: scenestypes.ScenePhaseReboot,
		MenuSceneType:   scenestypes.SceneMenu,
	})
	if err != nil {
		log.Fatal(err)
	}
	return s
}
