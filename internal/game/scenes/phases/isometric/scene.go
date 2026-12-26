// Package gameisometricphase wires the kit isometric phase scene with the
// game-specific player and NPC factories.
package gameisometricphase

import (
	"image/color"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	enginescene "github.com/boilerplate/ebiten-template/internal/engine/scene"
	gameark "github.com/boilerplate/ebiten-template/internal/game/ark"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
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

// NewIsometricPhaseScene constructs the isometric scene wired with the
// game-specific player factory and a fresh session.
func NewIsometricPhaseScene(ctx *app.AppContext) *Scene {
	return NewIsometricPhaseSceneWithSession(ctx, world.NewSession())
}

// NewIsometricPhaseSceneWithSession constructs an isometric phase scene that
// shares session state (materials, companion slot, pending spawn) across
// location swaps.
func NewIsometricPhaseSceneWithSession(
	ctx *app.AppContext,
	session *world.Session,
) *Scene {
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
	throwItemHUD := gamehud.NewThrowItemHUD(
		func() string { return string(session.SelectedThrowItem()) },
		session.Food,
		ctx.Font,
	)

	runtime := newAnimalRuntime(ctx, session, IsoConfig)
	var scene *Scene
	var isoScene *isometricphasescene.IsoPhaseScene
	resourceHealthHUD := gamehud.NewResourceHealthHUD(func() []gamehud.ResourceHealthBar {
		if isoScene == nil {
			return nil
		}
		return resourceHealthBars(isoScene)
	})
	// One bottom-center slot shows only the highest-priority active prompt.
	promptHUD := gamehud.NewPriorityPromptHUD([]gamehud.PromptCandidate{
		{
			Priority:  gamehud.PromptPriorityInteraction,
			ActionKey: "E",
			Source: func() (string, bool) {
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
			},
		},
		{
			Priority: gamehud.PromptPriorityHint,
			Keyless:  true,
			Source: func() (string, bool) {
				if scene == nil || scene.runtime == nil {
					return "", false
				}
				return scene.runtime.hint()
			},
		},
		{
			Priority:  gamehud.PromptPriorityCapture,
			ActionKey: "E",
			Source: func() (string, bool) {
				if scene == nil || scene.runtime == nil {
					return "", false
				}
				return scene.runtime.capturePrompt()
			},
		},
		{
			Priority:  gamehud.PromptPriorityCompanion,
			ActionKey: "C",
			Source: func() (string, bool) {
				if scene == nil || scene.runtime == nil {
					return "", false
				}
				return scene.runtime.companionPrompt()
			},
		},
		{
			Priority:  gamehud.PromptPriorityCall,
			ActionKey: "F",
			Source: func() (string, bool) {
				if scene == nil || scene.runtime == nil {
					return "", false
				}
				return scene.runtime.callPrompt()
			},
		},
	}, ctx.Font)
	animalStatusHUD := gamehud.NewAnimalStatusHUD(func() []gamehud.AnimalStatusLabel {
		if scene == nil || scene.runtime == nil {
			return nil
		}
		return scene.runtime.statusLabels()
	}, ctx.Font)
	tutorialHUD := gamehud.NewTutorialHUD(func() []gamehud.TutorialTask {
		if scene == nil || scene.runtime == nil {
			return nil
		}
		return scene.runtime.tutorialTasks()
	}, func() (string, bool) {
		if scene == nil || scene.runtime == nil {
			return "", false
		}
		return scene.runtime.tutorialBanner()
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

	kitScene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(playerCtx *app.AppContext) (isometricphasescene.Player, error) {
			return newIsoPlayerWithSession(playerCtx, session, runtime)
		},
		IsoConfig:      IsoConfig,
		SpawnPointName: session.TakePendingSpawn,
		SpawnPosition:  session.TakePendingStart,
		InitActors: func(ts *enginescene.TilemapScene) {
			syncSessionLocation(ctx, session)
			syncStartArea(ts, session, isoScene)
			router := world.NewRouter(ctx.Assets, ctx.PhaseManager, ctx.SceneManager, session)
			initSceneActors(ctx, ts, session, router, scene)
		},
		DrawOverlay: func(screen *ebiten.Image) {
			resourceHUD.Draw(screen)
			throwItemHUD.Draw(screen)
			arkHUD.Draw(screen)
			resourceHealthHUD.Draw(screen)
			promptHUD.Draw(screen)
			throwChargeHUD.Draw(screen)
			animalStatusHUD.Draw(screen)
			tutorialHUD.Draw(screen)
		},
		RebootSceneType: scenestypes.ScenePhaseReboot,
		MenuSceneType:   scenestypes.SceneMenu,
	})
	if err != nil {
		log.Fatal(err)
	}
	isoScene = kitScene
	runtime.iso = kitScene
	scene = &Scene{IsoPhaseScene: kitScene, runtime: runtime}
	if input.CommandsReader != nil {
		scene.throwCycleHeld = input.CommandsReader().ThrowItemCycle
	}
	return scene
}

// Update advances the kit scene, then ticks game-layer tutorial feedback.
func (s *Scene) Update() error {
	if s == nil || s.IsoPhaseScene == nil {
		return nil
	}
	s.runtime.selectActivationTarget()
	if err := s.IsoPhaseScene.Update(); err != nil {
		return err
	}
	s.syncCombinedArea()
	if s.runtime != nil {
		cmds := input.PlayerCommands{}
		if input.CommandsReader != nil {
			cmds = input.CommandsReader()
		}
		halted := s.GameplayHalted()
		if cmds.ThrowItemCycle && !s.throwCycleHeld && !halted && s.runtime.session != nil {
			s.runtime.session.CycleThrowItem()
		}
		s.throwCycleHeld = cmds.ThrowItemCycle
		s.runtime.update(halted)
	}
	return nil
}

// syncCombinedArea follows the combined map's camera area and applies the same
// location changes a phase swap performs on separate area maps. Entering the
// farm area clears the active selection, homes captured animals, and restores
// the wandering farm roster without destroying the scene.
func (s *Scene) syncCombinedArea() {
	if s == nil || s.IsoPhaseScene == nil || s.runtime == nil || s.runtime.session == nil {
		return
	}
	loc, ok := world.LocationForCameraArea(s.CurrentCameraAreaID())
	if !ok {
		return
	}
	r := s.runtime
	if r.areaLocation == loc {
		return
	}
	r.areaLocation = loc
	oldLoc := r.session.CurrentLocation()
	if oldLoc == loc {
		return
	}
	r.session.SetCurrentLocation(loc)
	if loc == world.LocationHub && oldLoc != world.LocationHub {
		newlyHomed := r.session.HomeAtFarm()
		r.enterFarm(s.TilemapScene(), s.IsoPhaseScene, newlyHomed)
	}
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

// syncStartArea corrects the session location when Noah starts outside the farm
// area of the combined map, so a forest start does not count as a farm arrival.
func syncStartArea(ts *enginescene.TilemapScene, session *world.Session, iso *isometricphasescene.IsoPhaseScene) {
	if iso == nil || iso.Player() == nil {
		return
	}
	x, y := iso.Player().GetPositionMin()
	shape := iso.Player().GetShape()
	session.SetCurrentLocation(world.LocationAt(
		ts.Tilemap(), x+shape.Width()/2, y+shape.Height()/2, session.CurrentLocation(),
	))
}

func initSceneActors(
	ctx *app.AppContext,
	ts *enginescene.TilemapScene,
	session *world.Session,
	router *world.Router,
	scene *Scene,
) {
	// Returning to the farm hub clears the active selection and homes every
	// captured animal before the scene spawns the hub roster.
	var newlyHomed []world.AnimalRecord
	if session != nil && session.CurrentLocation() == world.LocationHub {
		newlyHomed = session.HomeAtFarm()
	}
	// NPCs come from the Tiled NPCs layer (the cow in the hub).
	if err := enginescene.InitNPCs(ts, npcs.NewNpcFactory(gamenpcs.InitIsometricNpcMap(ctx, IsoConfig))); err != nil {
		log.Fatal(err)
	}
	// Items come from the Tiled Items layer. Point nodes and area items share
	// the session materials counter the HUD reads every frame.
	itemMap := gameitems.InitItemMapWithSession(ctx, session.Materials, session)
	if tm := ts.Tilemap(); tm != nil {
		barriers, err := gameitems.ParseBarriers(tm.GetItemsPositionID())
		if err != nil {
			log.Fatal(err)
		}
		itemMap[gameitems.BarrierType] = gameitems.NewBarrierFactory(ctx, barriers, session, func(role animals.Role) bool {
			return scene != nil && scene.runtime.companionHasRole(role)
		})
	}
	itemFactory := items.NewItemAreaFactory(
		itemMap,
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
			if session != nil &&
				spec.TargetLocation == string(world.LocationHub) &&
				session.CurrentLocation() == world.LocationForest {
				exit := world.NewGatedExit(spec, IsoConfig, router.Travel, func() bool {
					return !session.CowReturnRequiresMount()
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

	var isoScene *isometricphasescene.IsoPhaseScene
	if scene != nil {
		isoScene = scene.IsoPhaseScene
	}
	if scene != nil && scene.runtime != nil {
		scene.runtime.initAnimals(ts, isoScene)
		scene.runtime.spawnFarmRoster(ts, isoScene, newlyHomed)
	}
	spawnVillagers(ctx, ts, session)
	var runtime *animalRuntime
	if scene != nil {
		runtime = scene.runtime
	}
	syncMountedPlayer(session, isoScene, runtime)
	spawnCompanion(ctx, ts, session, isoScene)
}

// syncMountedPlayer applies the session's active mount selection to the
// scene player. Called on every scene start so the mounted composite and
// speed match the active animal after scene and location swaps.
func syncMountedPlayer(session *world.Session, isoScene *isometricphasescene.IsoPhaseScene, runtime *animalRuntime) {
	mounted := false
	mountKind := ""
	mountSpeed := 0.0
	if session != nil {
		if record, ok := session.AnimalRecord(session.ActiveAnimalID()); ok &&
			record.Active && record.Use == animals.UseMount {
			mounted = true
			if species, ok := animals.SpeciesForAnimalID(record.ID); ok {
				mountKind = string(species)
				if runtime != nil {
					if entry, found := runtime.species.ByID(species); found {
						mountSpeed = entry.MountSpeed
					}
				}
			}
		}
	}
	if isoScene == nil || isoScene.Player() == nil {
		return
	}
	if mounted {
		if setter, ok := any(isoScene.Player()).(interface{ SetMountKind(string, float64) }); ok {
			setter.SetMountKind(mountKind, mountSpeed)
			return
		}
		if setter, ok := any(isoScene.Player()).(interface{ SetMounted(bool) }); ok {
			setter.SetMounted(true)
		}
		return
	}
	if setter, ok := any(isoScene.Player()).(interface{ SetMounted(bool) }); ok {
		setter.SetMounted(false)
	}
}

func spawnCompanion(
	ctx *app.AppContext,
	ts *enginescene.TilemapScene,
	session *world.Session,
	isoScene *isometricphasescene.IsoPhaseScene,
) {
	if ctx == nil || ts == nil || ts.PhysicsSpace() == nil || session == nil {
		return
	}
	slot := session.Companion()
	id := ""
	switch slot.Kind {
	case world.CompanionDog:
		id = slot.AnimalID
		if id == "" {
			id = world.DogCompanionID
		}
	case world.CompanionAnimal:
		id = slot.AnimalID
	}
	if id == "" {
		return
	}
	species, ok := animals.SpeciesForAnimalID(id)
	if !ok || (species != animals.SpeciesDog && species != animals.SpeciesGoat) {
		return
	}
	if ctx.ActorManager != nil {
		if _, exists := ctx.ActorManager.Find(id); exists {
			return
		}
	}
	nearX, nearY := 0, 0
	if isoScene != nil && isoScene.Player() != nil {
		nearX, nearY = isoScene.Player().GetPositionMin()
	}
	companion, err := gamenpcs.NewAnimalCompanion(ctx, IsoConfig, species, nearX, nearY, id)
	if err != nil {
		log.Fatalf("create companion %s: %v", species, err)
	}
	ts.PhysicsSpace().AddBody(companion)
	if ctx.ActorManager != nil {
		ctx.ActorManager.Register(companion)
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
