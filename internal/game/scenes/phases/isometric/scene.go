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
	gamehud "github.com/boilerplate/ebiten-template/internal/game/ui/hud"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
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
	materials := gameitems.NewMaterials()
	resourceHUD := gamehud.NewResourcesHUD(materials, ctx.Font)

	var isoScene *isometricphasescene.IsoPhaseScene
	interactionHUD := gamehud.NewInteractionPromptHUD(func() (string, bool) {
		if isoScene == nil {
			return "", false
		}
		target := isoScene.InteractTarget()
		if target == nil {
			return "", false
		}
		if provider, ok := target.(interface{ InteractionPrompt() string }); ok {
			if label := provider.InteractionPrompt(); label != "" {
				return label, true
			}
		}
		return "Interact", true
	}, ctx.Font)
	throwChargeHUD := gamehud.NewThrowChargeHUD(func() (float64, float64, float64, bool) {
		if isoScene == nil {
			return 0, 0, 0, false
		}
		player := isoScene.Player()
		if player == nil {
			return 0, 0, 0, false
		}
		charger, ok := player.(interface {
			ScreenPositionF() (float64, float64)
			IsChargingThrow() bool
			ThrowChargeRatio() float64
		})
		if !ok || !charger.IsChargingThrow() {
			return 0, 0, 0, false
		}
		sx, sy := charger.ScreenPositionF()
		if cam := isoScene.Camera(); cam != nil {
			sx, sy = cam.Kamera().ApplyCameraTransformToPoint(sx, sy)
		}
		return sx, sy, charger.ThrowChargeRatio(), true
	})

	s, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx:           ctx,
		PlayerFactory: newIsoPlayer,
		IsoConfig:     IsoConfig,
		InitActors: func(ts *enginescene.TilemapScene) {
			if err := enginescene.InitNPCs(ts, npcs.NewNpcFactory(gamenpcs.InitIsometricNpcMap(ctx, IsoConfig))); err != nil {
				log.Fatal(err)
			}
			// Items come from the Tiled "Items" layer. The map's trees and
			// rocks spawn here and share one material counter, which the HUD
			// reads every frame.
			if err := enginescene.InitItems(ts, items.NewItemFactory(gameitems.InitItemMapWithMaterials(ctx, materials))); err != nil {
				log.Fatal(err)
			}
		},
		DrawOverlay: func(screen *ebiten.Image) {
			resourceHUD.Draw(screen)
			interactionHUD.Draw(screen)
			throwChargeHUD.Draw(screen)
		},
		RebootSceneType: scenestypes.ScenePhaseReboot,
		MenuSceneType:   scenestypes.SceneMenu,
	})
	if err != nil {
		log.Fatal(err)
	}
	isoScene = s
	return s
}
