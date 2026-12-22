// Package gameisometricphase wires the kit isometric phase scene with the
// game-specific player and NPC factories.
package gameisometricphase

import (
	"image/color"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	enginescene "github.com/boilerplate/ebiten-template/internal/engine/scene"
	gameark "github.com/boilerplate/ebiten-template/internal/game/ark"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	gamehud "github.com/boilerplate/ebiten-template/internal/game/ui/hud"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

// IsoConfig is the demo projection for the Kenney isometric farm map. The map
// uses 256×128 Tiled tiles; Scale 0.25 renders one tile as 64×32 pixels so the
// world fits the 480×270 screen while keeping the Noah player readable.
//
//nolint:gochecknoglobals // demo projection constant consumed by factory closures
var IsoConfig = isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}

// NewIsometricPhaseScene constructs the kit isometric scene wired with the
// game-specific player factory and a fresh session.
func NewIsometricPhaseScene(ctx *app.AppContext) *isometricphasescene.IsoPhaseScene {
	return NewIsometricPhaseSceneWithSession(ctx, world.NewSession())
}

// NewIsometricPhaseSceneWithSession constructs an isometric phase scene that
// shares session state (materials, companion slot, pending spawn) across
// location swaps.
func NewIsometricPhaseSceneWithSession(
	ctx *app.AppContext,
	session *world.Session,
) *isometricphasescene.IsoPhaseScene {
	if session == nil {
		session = world.NewSession()
	}
	if session.Materials == nil {
		session.Materials = gameitems.NewMaterials()
	}
	if session.Ark == nil {
		session.Ark = gameark.NewProgress(gameark.DefaultRequirement())
	}
	session.Ark.SyncLimits(session.Materials)
	materials := session.Materials
	resourceHUD := gamehud.NewResourcesHUD(materials, ctx.Font)
	arkHUD := gamehud.NewArkHUD(session.Ark, ctx.Font)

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
		Ctx:            ctx,
		PlayerFactory:  newIsoPlayer,
		IsoConfig:      IsoConfig,
		SpawnPointName: session.TakePendingSpawn,
		InitActors: func(ts *enginescene.TilemapScene) {
			syncSessionLocation(ctx, session)
			router := world.NewRouter(ctx.Assets, ctx.PhaseManager, ctx.SceneManager, session)
			initSceneActors(ctx, ts, session, router, isoScene)
		},
		DrawOverlay: func(screen *ebiten.Image) {
			resourceHUD.Draw(screen)
			arkHUD.Draw(screen)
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

func syncSessionLocation(ctx *app.AppContext, session *world.Session) {
	if ctx == nil || ctx.PhaseManager == nil {
		return
	}
	phase, err := ctx.PhaseManager.GetCurrentPhase()
	if err != nil {
		return
	}
	if loc, ok := world.LocationForPhaseID(phase.ID); ok {
		session.SetCurrentLocation(loc)
	}
}

func initSceneActors(
	ctx *app.AppContext,
	ts *enginescene.TilemapScene,
	session *world.Session,
	router *world.Router,
	isoScene *isometricphasescene.IsoPhaseScene,
) {
	// NPCs come from the Tiled NPCs layer (the cow in the hub). The dog is
	// spawned from the session companion slot instead of the map.
	if err := enginescene.InitNPCs(ts, npcs.NewNpcFactory(gamenpcs.InitIsometricNpcMap(ctx, IsoConfig))); err != nil {
		log.Fatal(err)
	}
	// Items come from the Tiled Items layer. Point nodes and area items share
	// the session materials counter the HUD reads every frame.
	itemFactory := items.NewItemAreaFactory(
		gameitems.InitItemMapWithMaterials(ctx, session.Materials),
		gameitems.InitItemAreaMapWithMaterials(ctx, session.Materials),
	)
	if err := enginescene.InitItems(ts, itemFactory); err != nil {
		log.Fatal(err)
	}

	tm := ts.Tilemap()
	if tm != nil {
		for _, spec := range tm.GetExits() {
			if spec.RequiresArkComplete {
				exit := world.NewGatedExit(spec, IsoConfig, router.Travel, func() bool {
					progress := session.ArkProgress()
					return progress != nil && progress.Complete()
				})
				ts.PhysicsSpace().AddBody(exit)
				continue
			}
			exit := world.NewExit(spec, IsoConfig, router.Travel)
			ts.PhysicsSpace().AddBody(exit)
		}
		for _, lm := range tm.GetLandmarks() {
			if lm.Type == "house" || lm.ID == "house" {
				ts.PhysicsSpace().AddBody(newLandmarkBody(lm))
			}
			if lm.Type == "ark" {
				site := gameark.NewSite(lm, IsoConfig, session.Ark, session.Materials, ctx.Assets)
				site.SetOnComplete(func() {
					if err := router.CompleteArkConstruction(); err != nil {
						log.Printf("ark construction transition failed: %v", err)
					}
				})
				ts.PhysicsSpace().AddBody(site)
			}
		}
	}

	spawnCompanion(ctx, ts, session, isoScene)
}

func spawnCompanion(
	ctx *app.AppContext,
	ts *enginescene.TilemapScene,
	session *world.Session,
	isoScene *isometricphasescene.IsoPhaseScene,
) {
	if session.Companion().Kind != world.CompanionDog {
		return
	}
	nearX, nearY := 0, 0
	if isoScene != nil && isoScene.Player() != nil {
		nearX, nearY = isoScene.Player().GetPositionMin()
	}
	dog, err := gamenpcs.NewDogNPC(ctx, IsoConfig, nearX, nearY, world.DogCompanionID)
	if err != nil {
		log.Fatalf("create companion dog: %v", err)
	}
	ts.PhysicsSpace().AddBody(dog)
	if ctx.ActorManager != nil {
		ctx.ActorManager.Register(dog)
	}
}

// landmarkBody is a non-obstructive placeholder for a Tiled Landmarks object.
// It draws a simple colored silhouette and is not interactable.
type landmarkBody struct {
	*bodyphysics.CollidableBody
	image        *ebiten.Image
	imageOptions *ebiten.DrawImageOptions
	imageW       int
	imageH       int
}

const (
	landmarkPlaceholderW = 32
	landmarkPlaceholderH = 48
)

func newLandmarkBody(lm tilemap.LandmarkPoint) *landmarkBody {
	w, h := lm.Width, lm.Height
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	id := lm.ID
	if id == "" {
		id = lm.Type
	}
	if id == "" {
		id = "landmark"
	}
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetID(id)
	b.SetPosition(lm.X, lm.Y)
	img := ebiten.NewImage(landmarkPlaceholderW, landmarkPlaceholderH)
	img.Fill(color.RGBA{R: 0x8b, G: 0x5a, B: 0x2b, A: 0xff})
	return &landmarkBody{
		CollidableBody: b,
		image:          img,
		imageOptions:   &ebiten.DrawImageOptions{},
		imageW:         landmarkPlaceholderW,
		imageH:         landmarkPlaceholderH,
	}
}

func (l *landmarkBody) Image() *ebiten.Image {
	return l.image
}

func (l *landmarkBody) ImageOptions() *ebiten.DrawImageOptions {
	return l.imageOptions
}

func (l *landmarkBody) UpdateImageOptions() {
	if l.imageOptions == nil {
		l.imageOptions = &ebiten.DrawImageOptions{}
	}
	l.imageOptions.GeoM.Reset()
	x, y := l.GetPositionMin()
	shape := l.GetShape()
	// drawProjected anchors the image's bottom-center at the body's projected
	// foot; offset the smaller placeholder silhouette so it sits over it.
	tx := x + shape.Width()/2 - l.imageW/2
	ty := y + shape.Height() - l.imageH
	l.imageOptions.GeoM.Translate(float64(tx), float64(ty))
}
