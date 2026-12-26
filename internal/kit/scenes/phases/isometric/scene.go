package isometricphasescene

import (
	"image"
	"image/color"
	"log"
	"math"
	"sort"
	"time"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	sequencestypes "github.com/boilerplate/ebiten-template/internal/engine/contracts/sequences"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/tilemaplayer"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	actorevents "github.com/boilerplate/ebiten-template/internal/engine/entity/actors/events"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	enginecamera "github.com/boilerplate/ebiten-template/internal/engine/render/camera"
	"github.com/boilerplate/ebiten-template/internal/engine/render/draworder"
	"github.com/boilerplate/ebiten-template/internal/engine/render/screenutil"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/pause"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/transition"
	"github.com/boilerplate/ebiten-template/internal/engine/sequences"
	"github.com/boilerplate/ebiten-template/internal/engine/ui/menu"
	"github.com/boilerplate/ebiten-template/internal/engine/utils"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/timing"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/boilerplate/ebiten-template/internal/kit/render/shadow"
	"github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/pausemenu"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// removableDrawable is a non-actor entity that can be collected (items).
// items.Item satisfies it.
type removableDrawable interface {
	IsRemoved() bool
}

// projectedProjectileDrawer is implemented by projectile managers that can
// render through the isometric projection. The scene falls back to the flat
// camera-offset draw for managers that only implement the contract.
type projectedProjectileDrawer interface {
	DrawProjected(screen *ebiten.Image, cfg isometrickit.IsoConfig, camX, camY float64)
}

// cameraArea pairs a Tiled camera-area world rect with its projected
// screen-space bounding box used for camera clamping.
type cameraArea struct {
	id     string
	world  image.Rectangle
	bounds image.Rectangle
}

const (
	// cameraDeadZoneRadius is the fraction of half the shorter viewport side
	// that the player may move from the screen center before the camera follows.
	// The dead zone is a circle around the center, so the player stays away
	// from every screen edge.
	cameraDeadZoneRadius = 0.40
	// cameraAreaSmoothFrames is the number of update frames used to pan the
	// camera between two camera areas at 60 TPS (~0.3 s).
	cameraAreaSmoothFrames = 18
	// cameraLookAheadDistance is how far the camera leads the player ahead
	// of the walking direction, in screen pixels.
	cameraLookAheadDistance = 16.0
	// cameraLookAheadWalkDistance is how far the player must walk in one
	// direction before the look-ahead starts.
	cameraLookAheadWalkDistance = 16.0
	// cameraLookAheadMinFrames is the minimum number of moving frames before
	// the look-ahead starts, so a single teleport does not trigger it.
	cameraLookAheadMinFrames = 4
	// cameraLookAheadSmooth is the per-frame easing factor for the look-ahead.
	cameraLookAheadSmooth = 0.08
)

// statefulBody is an internal interface for bodies that expose an actor state.
// Used by the minimal Update path so mock types in tests are still matched.
type statefulBody interface {
	body.Collidable
	State() actors.ActorStateEnum
	Update(body.BodiesSpace) error
}

// dialogueFreezable is the movement surface the scene locks while dialogue is
// active. Actors stay updated so animations and rendering continue, but they
// cannot translate or accept movement input.
type dialogueFreezable interface {
	Immobile() bool
	SetImmobile(bool)
	SetVelocity(vx16, vy16 int)
	SetAcceleration(accX, accY int)
}

// IsoPhaseScene is the kit-level isometric phase scene. It owns the full
// phase lifecycle (tilemap, pause menu, sequences, goals, death handling) and
// replaces the draw pipeline with diamond-grid projection and ordering.
//
// It deliberately does not embed another genre's scene: isometric is its own
// game type and evolves independently from platformer and beat-em-up.
type IsoPhaseScene struct {
	camera       *enginecamera.Controller
	space        body.BodiesSpace
	hasPlayer    bool
	cameraMode   scene.CameraMode
	screenWidth  float64
	screenHeight float64

	cfg isometrickit.IsoConfig

	// Player — holds the minimal interface; production code uses IsoCharacter.
	player Player

	// OnDeathStarted is called after the death sequence activates. Game layers
	// set this to spawn VFX and enable navigation triggers.
	OnDeathStarted func()

	// OnActorDeath is invoked when a non-player actor enters the Dead state,
	// just before the kit removes its body from the space. Game layers set this
	// to spawn per-actor VFX (e.g. enemy death explosion). nil = silent removal.
	OnActorDeath func(actors.ActorEntity)

	// Death state tracking.
	deathActive bool

	// Hook for overriding SetNewStateFatal calls (used in tests for assertion).
	setNewStateFatalHook func(actors.ActorStateEnum)

	// Debug hook invoked at the end of Draw.
	debugDrawHook func(*ebiten.Image)

	// overlayDrawHook renders game HUD/overlay content above the scene.
	overlayDrawHook func(*ebiten.Image)

	// interactHeld tracks the interact key for edge detection.
	interactHeld bool
	// interactTarget is the nearest eligible interactable for the current frame.
	interactTarget Interactable

	// dialogueWasSpeaking remembers the previous frame's dialogue state so the
	// closing frame also stays frozen (no movement, no pause on confirm).
	dialogueWasSpeaking  bool
	dialogueSpeaker      dialogueFreezable
	dialogueFrozenBodies []dialogueFreezable

	// gameplayHalted reports that the last update held gameplay for pause,
	// sequence debug pause, or dialogue.
	gameplayHalted bool

	// flashCount tracks screen-flash frames.
	flashCount int

	// Full-loop fields (nil when created via NewForTest)
	tilemapScene                     *scene.TilemapScene
	appCtx                           *app.AppContext
	goal                             phases.Goal
	sequencePlayer                   sequencestypes.Player
	allowPause                       bool
	pauseScreen                      *pause.PauseScreen
	pauseMenu                        *menu.Menu
	pauseContainer                   *ebiten.Image
	pauseContainerW, pauseContainerH int
	// pauseOpts caches the collaborators for the shared pause options so
	// refreshPauseMenuLabels can re-render labels without rebuilding.
	pauseOpts         pausemenu.Options
	completionTrigger utils.DelayTrigger
	deathTrigger      utils.DelayTrigger
	rebootScene       navigation.SceneType
	menuScene         navigation.SceneType
	playerFactory     func(*app.AppContext) (Player, error)
	initActors        func(*scene.TilemapScene)
	spawnPointName    func() string
	spawnPosition     func() (x, y int, ok bool)
	count             int
	cameraAreas       []cameraArea
	cameraAreaIndex   int
	cameraPanActive   bool
	cameraPanFrame    int
	cameraPanFromX    float64
	cameraPanFromY    float64
	cameraPanFollowX  float64
	cameraPanFollowY  float64
	cameraPanToBounds image.Rectangle

	cameraLookActive       bool
	cameraLookDirX         float64
	cameraLookDirY         float64
	cameraLookWalkDist     float64
	cameraLookWalkFrames   int
	cameraLookOffsetX      float64
	cameraLookOffsetY      float64
	cameraLastPlayerX      float64
	cameraLastPlayerY      float64
	cameraHasLastPlayerPos bool
}

// newScene creates a new IsoPhaseScene with the given camera and space.
func newScene(
	cam *enginecamera.Controller,
	space body.BodiesSpace,
	sw, sh float64,
) *IsoPhaseScene {
	return &IsoPhaseScene{
		camera:          cam,
		space:           space,
		screenWidth:     sw,
		screenHeight:    sh,
		cameraAreaIndex: -1,
	}
}

// IsoConfig returns the projection configuration used by this scene.
func (s *IsoPhaseScene) IsoConfig() isometrickit.IsoConfig {
	return s.cfg
}

// Camera returns the scene's camera controller (nil before OnStart when no
// camera was supplied at construction).
func (s *IsoPhaseScene) Camera() *enginecamera.Controller {
	return s.camera
}

// CurrentCameraAreaID returns the authored ID of the camera area currently
// containing the player, or "" when the map has no active camera area.
func (s *IsoPhaseScene) CurrentCameraAreaID() string {
	if s == nil || s.cameraAreaIndex < 0 || s.cameraAreaIndex >= len(s.cameraAreas) {
		return ""
	}
	return s.cameraAreas[s.cameraAreaIndex].id
}

// Player returns the active player actor, or nil before one is constructed.
// HUD layers use it for player-relative overlays such as the throw charge bar.
func (s *IsoPhaseScene) Player() Player {
	return s.player
}

// TilemapScene returns the embedded tilemap scene (nil before full OnStart).
func (s *IsoPhaseScene) TilemapScene() *scene.TilemapScene {
	return s.tilemapScene
}

// SetAppContext implements navigation.Scene. The kit scene context is set at
// construction time via NewWithOptions; this method satisfies the interface.
func (s *IsoPhaseScene) SetAppContext(_ any) {}

// OnStart initialises the scene for the current phase, then switches the camera
// to follow the player's projected screen position.
func (s *IsoPhaseScene) OnStart() {
	// Arriving with E held from the previous scene must not immediately trigger
	// an interactable on the first update.
	s.interactHeld = input.CommandsReader().Interact
	s.interactTarget = nil
	s.dialogueWasSpeaking = false
	s.gameplayHalted = false
	s.dialogueSpeaker = nil
	s.dialogueFrozenBodies = nil

	if s.appCtx != nil {
		s.fullOnStart()
		s.installTilemapProjection()
		s.initCameraAreas()
		s.lockCameraToProjectedPlayer()
		return
	}

	// minimal path (NewForTest)
	s.installTilemapProjection()
	if s.camera == nil {
		return
	}
	if s.hasPlayer {
		s.cameraMode = scene.CameraModeFollow
		s.camera.SetFollowing(false)
		s.camera.SetBounds(nil)
		// Iso rendering uses integer projected coordinates. Smoothing
		// interpolates the camera center to fractional pixels, which makes the
		// pre-rendered tilemap shimmer and the sprite jitter.
		s.camera.DisableSmoothing()
		s.centerCameraOnProjectedPlayer()
	} else {
		s.cameraMode = scene.CameraModeFixed
		s.camera.SetFollowing(false)
	}
}

// lockCameraToProjectedPlayer clears world-space bounds and locks the camera to
// the player's projected screen position.
func (s *IsoPhaseScene) lockCameraToProjectedPlayer() {
	cam := s.Camera()
	if cam == nil {
		return
	}
	cam.SetFollowing(false)
	cam.SetBounds(nil)
	cam.DisableSmoothing()
	s.centerCameraOnProjectedPlayer()
}

func (s *IsoPhaseScene) fullOnStart() {
	ts := scene.NewTilemapScene(s.appCtx)
	ts.OnStart()
	s.tilemapScene = ts
	s.camera = ts.Camera()
	s.space = s.appCtx.Space
	s.count = 0

	spawnName := ""
	if s.spawnPointName != nil {
		spawnName = s.spawnPointName()
	}
	spawnX, spawnY, spawnOK := ts.SpawnPosition(spawnName)
	if s.spawnPosition != nil {
		if x, y, ok := s.spawnPosition(); ok {
			spawnX, spawnY, spawnOK = x, y, true
		}
	}
	s.hasPlayer = spawnOK

	if s.hasPlayer {
		if s.player == nil {
			p, err := s.playerFactory(s.appCtx)
			if err != nil {
				log.Fatal(err)
			}
			s.player = p
		}
		p := s.player
		// Position before registration and InitActors so companion spawns and
		// other actors can anchor near the player's world position.
		height := p.GetShape().Height()
		p.SetPosition(spawnX, spawnY-height)
		if ae, ok := any(p).(actors.ActorEntity); ok {
			s.appCtx.ActorManager.Register(ae)
			s.appCtx.ActorManager.RegisterPrimary(ae)
		}
		s.space.AddBody(p)
		s.OnDeathStarted = func() {
			if s.appCtx.VFX != nil {
				deathX, deathY := s.player.GetPositionMin()
				deathW, deathH := s.player.GetShape().Width(), s.player.GetShape().Height()
				s.appCtx.VFX.SpawnDeathExplosion(
					float64(deathX)+float64(deathW)/2,
					float64(deathY)+float64(deathH)/2,
					50,
				)
			}
			s.deathTrigger.Enable(timing.FromDuration(time.Second))
		}
		if phase, err := s.appCtx.PhaseManager.GetCurrentPhase(); err == nil && phase.BlockPlayerMovement {
			if pl, ok := s.appCtx.ActorManager.GetPlayer(); ok {
				pl.BlockMovement()
			}
		}
	}

	if s.initActors != nil {
		s.initActors(ts)
	}

	ts.Tilemap().CreateCollisionBodies(s.space, func(id string) body.Touchable {
		return bodyphysics.NewTouchTrigger(func() {
			s.endpointTrigger(id)
		}, s.player)
	})

	if s.hasPlayer {
		ts.SetCameraConfig(scene.CameraConfig{Mode: scene.CameraModeFollow})
		s.camera.SetFollowing(true)
		s.camera.SetVerticalOnlyUpward(false)
		s.camera.SetFollowTarget(s.player)
	} else {
		ts.SetCameraConfig(scene.CameraConfig{Mode: scene.CameraModeFixed})
		if x, y, found := ts.Tilemap().GetCameraStartPosition(); found {
			s.camera.SetPositionTopLeft(float64(x), float64(y))
		} else {
			s.camera.SetPositionTopLeft(0, 0)
		}
	}

	s.buildPauseScreen()
	s.buildSequencePlayer()
	s.initGoal()
	s.subscribeEvents()
}

func (s *IsoPhaseScene) buildPauseScreen() {
	s.pauseScreen = pause.NewPauseScreen(ebiten.KeyEnter, 250*time.Millisecond)
	s.pauseScreen.DisableInputFor(time.Second)
	s.pauseMenu = menu.NewMenu()
	s.pauseMenu.SetFontSize(8)
	s.applyPauseOptions()
	s.pauseMenu.SetOnNavigate(func() {
		s.appCtx.AudioManager.PlaySound("assets/audio/Menu_Click.ogg")
	})
	s.pauseMenu.SetOnSelect(func() {
		s.appCtx.AudioManager.PlaySound("assets/audio/Menu_Select2.ogg")
	})
	s.pauseScreen.SetMenu(s.pauseMenu)
	s.pauseScreen.SetFont(s.appCtx.Font)
	s.refreshPauseMenuLabels()
	s.pauseScreen.SetOnStart(func(p *pause.PauseScreen) {
		p.SetMenu(s.pauseMenu)
		if s.appCtx.AudioManager != nil {
			s.appCtx.AudioManager.PauseCurrentMusic()
		}
	})
	s.pauseScreen.SetOnFinish(func(_ *pause.PauseScreen) {
		if s.appCtx.AudioManager != nil {
			s.appCtx.AudioManager.ResumeCurrentMusic()
		}
	})
}

func (s *IsoPhaseScene) buildSequencePlayer() {
	phase, err := s.appCtx.PhaseManager.GetCurrentPhase()
	if err == nil && phase.SequencePath != "" {
		s.sequencePlayer = sequences.NewSequencePlayer(s.appCtx)
		s.allowPause = phase.GoalType != phases.SequenceGoalType
		s.sequencePlayer.PlaySequence(phase.SequencePath)
		if s.sequencePlayer != nil {
			s.appCtx.SequenceSkipper = &app.PlayerSkipper{Player: s.sequencePlayer}
		}
	} else {
		s.allowPause = true
	}
}

// SequencePlayer exposes the scene's sequence player (nil when the phase
// carries no sequence).
func (s *IsoPhaseScene) SequencePlayer() sequencestypes.Player {
	return s.sequencePlayer
}

func (s *IsoPhaseScene) initGoal() {
	phase, _ := s.appCtx.PhaseManager.GetCurrentPhase()
	switch phase.GoalType {
	case phases.ReactEndpointType:
		goal := &phases.ReachEndpointGoal{}
		goal.OnCompletion_ = func() {
			s.freezeAllActors()
			if s.appCtx.AudioManager != nil {
				s.appCtx.AudioManager.FadeOutCurrentTrack(time.Second)
			}
			s.completionTrigger.Enable(timing.FromDuration(time.Second))
		}
		s.goal = goal
	case phases.SequenceGoalType:
		s.goal = &phases.SequenceGoal{
			Player: s.sequencePlayer,
			OnCompleteFunc: func() {
				s.completionTrigger.Enable(timing.FromDuration(time.Second))
			},
		}
	default:
		s.goal = &phases.NoGoal{}
	}
}

func (s *IsoPhaseScene) freezeAllActors() {
	if s.appCtx == nil || s.appCtx.ActorManager == nil {
		return
	}
	s.appCtx.ActorManager.ForEach(func(actor actors.ActorEntity) {
		actor.SetImmobile(true)
		actor.SetFreeze(true)
	})
}

// refreshPauseMenuLabels re-renders the pause menu labels from the current
// config/i18n state (e.g. after an in-pause language switch).
func (s *IsoPhaseScene) refreshPauseMenuLabels() {
	if s.pauseMenu == nil {
		return
	}
	pausemenu.Apply(s.pauseMenu, s.pauseOpts, func() { s.pauseScreen.Toggle() })
}

// applyPauseOptions attaches the shared pause options (language, fullscreen,
// volume, main menu) to the pause menu via the kit pausemenu helper.
func (s *IsoPhaseScene) applyPauseOptions() {
	s.pauseOpts = pausemenu.Options{
		I18n:  s.appCtx.I18n,
		Audio: s.appCtx.AudioManager,
		GoToMainMenu: func() {
			s.pauseScreen.Toggle()
			s.freezeAllActors()
			if s.appCtx.AudioManager != nil {
				s.appCtx.AudioManager.PauseCurrentMusic()
			}
			s.appCtx.SceneManager.NavigateTo(
				s.menuScene,
				transition.NewFader(0, 2*time.Second),
				true,
			)
		},
	}
	pausemenu.Apply(s.pauseMenu, s.pauseOpts, func() { s.pauseScreen.Toggle() })
}

func (s *IsoPhaseScene) subscribeEvents() {
	em := s.appCtx.EventManager
	em.Subscribe(actorevents.ActorJumpedType, func(e event.Event) {
		if s.appCtx.VFX == nil {
			return
		}
		if evt, ok := e.(*actorevents.ActorJumpedEvent); ok {
			s.appCtx.VFX.SpawnJumpPuff(evt.X, evt.Y+1.0, 1)
			s.appCtx.AudioManager.PlaySoundAtVolume("assets/audio/Menu_Select.ogg", 0.3)
		}
	})
	em.Subscribe(actorevents.ActorLandedType, func(e event.Event) {
		if s.appCtx.VFX == nil {
			return
		}
		if evt, ok := e.(*actorevents.ActorLandedEvent); ok {
			s.appCtx.VFX.SpawnLandingPuff(evt.X, evt.Y+1.0, 1)
		}
	})
}

func (s *IsoPhaseScene) canPause() bool {
	return s.allowPause && (s.sequencePlayer == nil || !s.sequencePlayer.IsPlaying())
}

func (s *IsoPhaseScene) endpointTrigger(id string) {
	if !s.hasPlayer {
		return
	}
	if s.deathActive {
		return
	}
	switch id {
	case "SPIKE":
		s.startDeathSequence()
	case "CUTSCENE":
		// reserved
	default:
		if g, ok := s.goal.(*phases.ReachEndpointGoal); ok {
			g.Reach()
		}
	}
}

// OnFinish is called when the scene is about to be replaced.
func (s *IsoPhaseScene) OnFinish() {
	if s.appCtx == nil {
		return
	}
	app.ClearSequenceSkipper(s.appCtx)
	if s.tilemapScene != nil {
		s.tilemapScene.OnFinish()
	}
	if s.appCtx.ProjectileManager != nil {
		s.appCtx.ProjectileManager.Clear()
	}
	if s.hasPlayer {
		if p, ok := s.appCtx.ActorManager.GetPlayer(); ok {
			p.UnblockMovement()
		}
		if ae, ok := any(s.player).(actors.ActorEntity); ok {
			s.appCtx.ActorManager.Unregister(ae)
		}
	}
}

// Update advances the scene by one frame.
func (s *IsoPhaseScene) Update() error {
	// full mode
	if s.tilemapScene != nil && s.tilemapScene.Tilemap() != nil {
		return s.fullUpdate()
	}
	// minimal mode
	if s.space == nil {
		return nil
	}
	for _, i := range s.space.Bodies() {
		switch b := i.(type) {
		case statefulBody:
			if b.State() == actors.Dead {
				if s.OnActorDeath != nil {
					if ae, ok := b.(actors.ActorEntity); ok {
						s.OnActorDeath(ae)
					}
				}
				s.space.RemoveBody(i)
				continue
			}
			if err := b.Update(s.space); err != nil {
				return err
			}
		case body.Obstacle:
			continue
		}
	}
	s.handleInteraction()
	s.space.ProcessRemovals()
	return nil
}

func (s *IsoPhaseScene) dialogueSpeaking() bool {
	return s.appCtx != nil && s.appCtx.DialogueManager != nil && s.appCtx.DialogueManager.IsSpeaking()
}

// setDialogueMovementFrozen locks movement on actors without stopping their
// updates, so animations and rendering keep running during dialogue. When an
// interactable speaker started the dialogue, only that speaker and the player
// freeze; otherwise every freezable body freezes, as before.
func (s *IsoPhaseScene) setDialogueMovementFrozen(frozen bool) {
	if !frozen {
		for _, b := range s.dialogueFrozenBodies {
			if b != nil {
				b.SetImmobile(false)
			}
		}
		s.dialogueFrozenBodies = nil
		return
	}
	if s.space == nil {
		return
	}
	if s.dialogueSpeaker != nil {
		s.freezeDialogueBody(s.dialogueSpeaker)
		if p, ok := s.player.(dialogueFreezable); ok && p != s.dialogueSpeaker {
			s.freezeDialogueBody(p)
		}
		return
	}
	for _, raw := range s.space.Bodies() {
		b, ok := raw.(dialogueFreezable)
		if !ok {
			continue
		}
		s.freezeDialogueBody(b)
	}
}

// freezeDialogueBody immobiles b once and records it for release when the
// dialogue ends.
func (s *IsoPhaseScene) freezeDialogueBody(b dialogueFreezable) {
	if b == nil || b.Immobile() || s.hasDialogueFrozenBody(b) {
		return
	}
	b.SetImmobile(true)
	b.SetVelocity(0, 0)
	b.SetAcceleration(0, 0)
	s.dialogueFrozenBodies = append(s.dialogueFrozenBodies, b)
}

func (s *IsoPhaseScene) hasDialogueFrozenBody(target dialogueFreezable) bool {
	for _, b := range s.dialogueFrozenBodies {
		if b == target {
			return true
		}
	}
	return false
}

// GameplayHalted reports whether the last Update held gameplay for the pause
// screen, a sequence debug pause, or dialogue. Projectiles do not advance on
// those frames, so game-layer timers tied to them must hold too.
func (s *IsoPhaseScene) GameplayHalted() bool { return s.gameplayHalted }

func (s *IsoPhaseScene) fullUpdate() error {
	speaking := s.dialogueSpeaking()
	frozen := speaking || s.dialogueWasSpeaking
	s.dialogueWasSpeaking = speaking
	s.setDialogueMovementFrozen(frozen)
	s.gameplayHalted = frozen
	if !frozen {
		s.dialogueSpeaker = nil
	}

	if s.pauseScreen != nil && s.canPause() && !frozen {
		s.pauseScreen.Update()
		if s.pauseScreen.IsPaused() {
			s.gameplayHalted = true
			return nil
		}
	}
	if s.sequencePlayer != nil {
		s.sequencePlayer.Update()
		if s.sequencePlayer.IsDebugPaused() {
			s.gameplayHalted = true
			return nil
		}
	}
	if s.appCtx.VFX != nil {
		s.appCtx.VFX.Update()
	}
	if s.hasPlayer && s.player != nil && !s.deathActive &&
		(s.player.State() == actors.Dying || s.player.State() == actors.Dead) {
		s.startDeathSequence()
	}
	s.completionTrigger.Update()
	s.deathTrigger.Update()
	if s.deathTrigger.Trigger() {
		s.appCtx.SceneManager.NavigateTo(
			s.rebootScene,
			transition.NewFader(0, config.Get().FadeVisibleDuration),
			false,
		)
	}
	if s.goal != nil && s.goal.IsCompleted() && !s.completionTrigger.IsEnabled() {
		s.goal.OnCompletion()
	}
	if config.Get().CamDebug {
		s.camera.CamDebug()
	}
	if s.completionTrigger.Trigger() {
		s.appCtx.CompleteCurrentPhase(transition.NewFader(0, config.Get().FadeVisibleDuration), true)
	}
	s.BeforeCameraUpdate()
	s.camera.Update()
	if err := s.tilemapScene.BaseScene.Update(); err != nil {
		return err
	}
	s.count++
	space := s.space
	for _, i := range space.Bodies() {
		switch b := i.(type) {
		case isoactor.IsoActorEntity:
			if b.State() == actors.Dead {
				if s.OnActorDeath != nil {
					s.OnActorDeath(b)
				}
				space.RemoveBody(i)
				continue
			}
			if err := b.Update(space); err != nil {
				return err
			}
		case items.Item:
			if b.IsRemoved() {
				space.RemoveBody(i)
				continue
			}
			if err := b.Update(space); err != nil {
				return err
			}
		case body.Obstacle:
			continue
		}
	}
	if !frozen && s.appCtx.ProjectileManager != nil {
		s.appCtx.ProjectileManager.Update()
	}
	if s.hasPlayer && s.player != nil {
		space.ResolveCollisions(s.player)
	}
	if frozen {
		// Dialogue hides the action prompt and highlight.
		s.interactTarget = nil
	} else {
		s.handleInteraction()
	}
	space.ProcessRemovals()
	return nil
}

// SetPlayer wires a player into the scene. Calling with non-nil sets
// hasPlayer=true; calling with nil clears the player.
func (s *IsoPhaseScene) SetPlayer(p Player) {
	s.player = p
	s.hasPlayer = p != nil
}

// DeathActive reports whether the death sequence has been triggered.
func (s *IsoPhaseScene) DeathActive() bool { return s.deathActive }

// StartDeathSequence triggers the death sequence programmatically.
func (s *IsoPhaseScene) StartDeathSequence() { s.startDeathSequence() }

// startDeathSequence activates the death state on the player.
func (s *IsoPhaseScene) startDeathSequence() {
	if s.deathActive {
		return
	}
	s.deathActive = true
	if s.player == nil {
		return
	}
	if s.setNewStateFatalHook != nil {
		s.setNewStateFatalHook(actors.Dying)
	} else if ch := s.player.GetCharacter(); ch != nil {
		ch.SetNewStateFatal(actors.Dying)
	}
	s.player.SetImmobile(true)
	if s.OnDeathStarted != nil {
		s.OnDeathStarted()
	}
}

// installTilemapProjection enables the diamond-grid draw path on the loaded
// tilemap. Tiled maps declare orientation in the .tmj; the scene supplies the
// projection so game layers only have to point at the asset.
func (s *IsoPhaseScene) installTilemapProjection() {
	ts := s.TilemapScene()
	if ts == nil {
		return
	}
	applyIsoProjection(ts.Tilemap(), s.cfg)
}

// applyIsoProjection enables the diamond-grid draw path on tm. It returns true
// when a projection was installed and false for nil, non-isometric, or already
// configured maps.
func applyIsoProjection(tm *tilemap.Tilemap, cfg isometrickit.IsoConfig) bool {
	if tm == nil || tm.Orientation != "isometric" || tm.IsoProjection != nil {
		return false
	}
	tm.IsoProjection = isometrickit.NewTileProjection(cfg)
	tm.ResetImage()
	if opts := tm.ImageOptions(); opts != nil {
		// Default is crisp nearest-neighbor. The iso_linear_filter debug flag
		// swaps it for linear smoothing; the camera moves at sub-pixel offsets so
		// diagonal scrolling is smoother at the cost of softened pixels.
		opts.Filter = isoFilter()
	}
	return true
}

// isoFilter returns the filter used by isometric tilemap and sprite draws.
// Default is nearest-neighbor for crisp pixels; the --iso-linear-filter debug
// flag enables linear smoothing for sub-pixel camera motion.
func isoFilter() ebiten.Filter {
	if config.Get().IsoLinearFilter {
		return ebiten.FilterLinear
	}
	return ebiten.FilterNearest
}

// fractionalScreenPlayer exposes sub-pixel projected positions.
type fractionalScreenPlayer interface {
	ScreenPositionF() (sx, sy float64)
}

// initCameraAreas loads camera areas from the tilemap's CameraAreas layer and
// projects their world rects into camera screen space.
func (s *IsoPhaseScene) initCameraAreas() {
	s.cameraAreas = nil
	s.cameraAreaIndex = -1
	ts := s.TilemapScene()
	if ts == nil || ts.Tilemap() == nil {
		return
	}
	for _, area := range ts.Tilemap().GetCameraAreas() {
		world := image.Rect(area.X, area.Y, area.X+area.Width, area.Y+area.Height)
		bounds, ok := s.projectWorldRect(world)
		if !ok {
			continue
		}
		s.cameraAreas = append(s.cameraAreas, cameraArea{id: area.ID, world: world, bounds: bounds})
	}
}

// projectWorldRect converts a world-space rectangle to the axis-aligned
// bounding box of its four projected screen-space corners.
func (s *IsoPhaseScene) projectWorldRect(r image.Rectangle) (image.Rectangle, bool) {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return image.Rectangle{}, false
	}
	corners := [4][2]float64{
		{float64(r.Min.X), float64(r.Min.Y)},
		{float64(r.Max.X), float64(r.Min.Y)},
		{float64(r.Max.X), float64(r.Max.Y)},
		{float64(r.Min.X), float64(r.Max.Y)},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, c := range corners {
		sx, sy := s.cfg.WorldToScreenF(c[0], c[1], 0)
		minX = math.Min(minX, sx)
		maxX = math.Max(maxX, sx)
		minY = math.Min(minY, sy)
		maxY = math.Max(maxY, sy)
	}
	if maxX <= minX || maxY <= minY {
		return image.Rectangle{}, false
	}
	return image.Rect(
		int(math.Floor(minX)), int(math.Floor(minY)),
		int(math.Ceil(maxX)), int(math.Ceil(maxY)),
	), true
}

// projectedPlayerScreenPosition returns the player's projected screen position,
// using the sub-pixel projection when the player exposes it.
func (s *IsoPhaseScene) projectedPlayerScreenPosition() (float64, float64) {
	if fp, ok := s.player.(fractionalScreenPlayer); ok {
		return fp.ScreenPositionF()
	}
	sx, sy := s.player.ScreenPosition()
	return float64(sx), float64(sy)
}

// centerCameraOnProjectedPlayer snaps the camera to the player's projected
// screen position, clamped to the active camera area.
func (s *IsoPhaseScene) centerCameraOnProjectedPlayer() {
	cam := s.Camera()
	if cam == nil || s.player == nil {
		return
	}
	s.applyCameraAreaBounds()
	sx, sy := s.projectedPlayerScreenPosition()
	s.resetCameraLookAhead(sx, sy)
	cam.SetCenterClamped(sx, sy)
}

// resetCameraLookAhead clears the look-ahead state and anchors it to the
// player's current projected position.
func (s *IsoPhaseScene) resetCameraLookAhead(px, py float64) {
	s.cameraLookActive = false
	s.cameraLookDirX = 0
	s.cameraLookDirY = 0
	s.cameraLookWalkDist = 0
	s.cameraLookWalkFrames = 0
	s.cameraLookOffsetX = 0
	s.cameraLookOffsetY = 0
	s.cameraLastPlayerX = px
	s.cameraLastPlayerY = py
	s.cameraHasLastPlayerPos = true
}

// deadZoneRadius returns the radius of the circular dead zone in screen pixels.
func (s *IsoPhaseScene) deadZoneRadius() float64 {
	return math.Min(s.screenWidth, s.screenHeight) / 2 * cameraDeadZoneRadius
}

// updateCameraLookAhead tracks the player's projected movement and eases the
// look-ahead offset toward the walking direction. The offset is applied to the
// dead-zone target point, so the camera moves ahead of the player.
func (s *IsoPhaseScene) updateCameraLookAhead(px, py float64) {
	if !s.cameraHasLastPlayerPos {
		s.resetCameraLookAhead(px, py)
		return
	}
	dx := px - s.cameraLastPlayerX
	dy := py - s.cameraLastPlayerY
	s.cameraLastPlayerX = px
	s.cameraLastPlayerY = py

	dist := math.Hypot(dx, dy)
	if dist < 0.01 {
		s.cameraLookWalkDist = 0
		s.cameraLookWalkFrames = 0
		return
	}
	dirX, dirY := dx/dist, dy/dist
	if s.cameraLookWalkFrames > 0 && s.cameraLookDirX*dirX+s.cameraLookDirY*dirY < 0.98 {
		s.cameraLookWalkDist = 0
		s.cameraLookWalkFrames = 0
	}
	s.cameraLookDirX = dirX
	s.cameraLookDirY = dirY
	s.cameraLookWalkFrames++
	s.cameraLookWalkDist += dist
	if !s.cameraLookActive &&
		s.cameraLookWalkFrames >= cameraLookAheadMinFrames &&
		s.cameraLookWalkDist >= cameraLookAheadWalkDistance {
		s.cameraLookActive = true
	}
	if !s.cameraLookActive {
		return
	}
	magnitude := s.deadZoneRadius() + cameraLookAheadDistance
	desiredX, desiredY := dirX*magnitude, dirY*magnitude
	s.cameraLookOffsetX += (desiredX - s.cameraLookOffsetX) * cameraLookAheadSmooth
	s.cameraLookOffsetY += (desiredY - s.cameraLookOffsetY) * cameraLookAheadSmooth
}

// applyCameraAreaBounds switches the camera bounds to the camera area that
// contains the player's world center. Initial selection snaps; later changes
// start a smooth pan toward the new area.
func (s *IsoPhaseScene) applyCameraAreaBounds() {
	cam := s.Camera()
	if cam == nil || len(s.cameraAreas) == 0 || s.player == nil {
		return
	}
	x, y := s.player.GetPositionMin()
	shape := s.player.GetShape()
	center := image.Pt(x+shape.Width()/2, y+shape.Height()/2)
	idx := -1
	for i := range s.cameraAreas {
		if center.In(s.cameraAreas[i].world) {
			idx = i
			break
		}
	}
	if idx == -1 || idx == s.cameraAreaIndex {
		return
	}
	previous := s.cameraAreaIndex
	s.cameraAreaIndex = idx
	bounds := s.cameraAreas[idx].bounds
	if previous < 0 {
		cam.SetBounds(&bounds)
		s.cameraPanActive = false
		return
	}

	fromX, fromY := cam.GetCenter()
	// The pan blends the camera from its current center toward a virtual
	// follow position that uses the same dead-zone and look-ahead logic as
	// normal play under the new bounds. That keeps the pan moving in the
	// walking direction and joins the normal follow without a jump or a
	// backward swing.
	psx, psy := s.projectedPlayerScreenPosition()
	fx, fy := s.deadZoneTarget(fromX, fromY, psx+s.cameraLookOffsetX, psy+s.cameraLookOffsetY)
	fx, fy = cam.ClampCenterTo(&bounds, fx, fy)
	// Clear bounds during the pan so the camera controller does not clamp the
	// interpolated center. The union of two areas can be smaller than the
	// viewport, and clampToBounds snaps a degenerate axis to the bounds center,
	// which would make the camera jump instead of pan.
	cam.SetBoundsWithoutSnap(nil)
	s.cameraPanActive = true
	s.cameraPanFrame = 0
	s.cameraPanFromX = fromX
	s.cameraPanFromY = fromY
	s.cameraPanFollowX = fx
	s.cameraPanFollowY = fy
	s.cameraPanToBounds = bounds
}

// deadZoneTarget returns the camera center that keeps the player inside the
// circular dead zone centered on the screen while allowing it to move away
// from the center up to the dead-zone radius.
func (s *IsoPhaseScene) deadZoneTarget(cx, cy, px, py float64) (float64, float64) {
	radius := s.deadZoneRadius()
	dx, dy := px-cx, py-cy
	dist := math.Hypot(dx, dy)
	if dist <= radius || dist == 0 {
		return cx, cy
	}
	scale := (dist - radius) / dist
	return cx + dx*scale, cy + dy*scale
}

// followProjectedPlayer moves the camera to keep the player within the screen
// dead zone and clamps it to the active camera area. advance controls whether
// an in-progress area pan consumes a frame.
func (s *IsoPhaseScene) followProjectedPlayer() {
	s.updateProjectedCamera(true)
}

func (s *IsoPhaseScene) syncProjectedPlayerCamera() {
	s.updateProjectedCamera(false)
}

func (s *IsoPhaseScene) updateProjectedCamera(advance bool) {
	if s.player == nil {
		return
	}
	cam := s.Camera()
	if cam == nil {
		return
	}
	s.applyCameraAreaBounds()
	sx, sy := s.projectedPlayerScreenPosition()
	if advance {
		s.updateCameraLookAhead(sx, sy)
	}

	if s.cameraPanActive {
		if advance {
			fx, fy := s.deadZoneTarget(s.cameraPanFollowX, s.cameraPanFollowY, sx+s.cameraLookOffsetX, sy+s.cameraLookOffsetY)
			fx, fy = cam.ClampCenterTo(&s.cameraPanToBounds, fx, fy)
			s.cameraPanFollowX = fx
			s.cameraPanFollowY = fy
			s.cameraPanFrame++
		}
		t := float64(s.cameraPanFrame) / float64(cameraAreaSmoothFrames)
		if t > 1 {
			t = 1
		}
		eased := t * t * (3 - 2*t)
		cx := s.cameraPanFromX + (s.cameraPanFollowX-s.cameraPanFromX)*eased
		cy := s.cameraPanFromY + (s.cameraPanFollowY-s.cameraPanFromY)*eased
		if t >= 1 {
			finalBounds := s.cameraPanToBounds
			cam.SetBoundsWithoutSnap(&finalBounds)
			s.cameraPanActive = false
			cx, cy = s.cameraPanFollowX, s.cameraPanFollowY
		}
		cam.SetCenter(cx, cy)
		return
	}

	cx, cy := cam.GetCenter()
	targetX, targetY := s.deadZoneTarget(cx, cy, sx+s.cameraLookOffsetX, sy+s.cameraLookOffsetY)
	targetX, targetY = cam.ClampCenter(targetX, targetY)
	cam.SetCenter(targetX, targetY)
}

// BeforeCameraUpdate retargets the camera in screen space once per frame,
// immediately before the camera advances.
func (s *IsoPhaseScene) BeforeCameraUpdate() {
	s.followProjectedPlayer()
}

// Draw syncs the camera to the player's current position without advancing an
// area pan, then renders the scene. The base Update path advances the camera
// before actors move, leaving the sprite one frame ahead of the projection;
// syncing again here avoids a 1-frame lag between sprite and map.
func (s *IsoPhaseScene) Draw(screen *ebiten.Image) {
	s.syncProjectedPlayerCamera()
	if s.tilemapScene != nil && s.tilemapScene.Tilemap() != nil {
		s.fullDraw(screen)
		return
	}

	screen.Fill(color.RGBA{0, 0, 0, 0xff})
	if s.space != nil {
		s.drawShadows(screen, s.space.Bodies())
		s.drawDepthSorted(screen, nil, s.space.Bodies())
	}
	if s.flashCount > 0 {
		screenutil.DrawScreenFlash(screen)
		s.flashCount--
	}
	if s.debugDrawHook != nil {
		s.debugDrawHook(screen)
	}
}

func (s *IsoPhaseScene) fullDraw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0, 0, 0, 0xff})
	tm := s.tilemapScene.Tilemap()
	tilemapImg, _ := tm.Image(screen)
	opts := tm.ImageOptions()
	if opts != nil {
		opts.Filter = isoFilter()
	}
	s.camera.Draw(tilemapImg, opts, screen)
	space := s.space
	if space != nil {
		s.drawShadows(screen, space.Bodies())
		s.drawDepthSorted(screen, tm, space.Bodies())
	}
	if s.appCtx.ProjectileManager != nil {
		camX, camY := s.camera.GetActualCenter()
		camX -= float64(config.Get().ScreenWidth) / 2
		camY -= float64(config.Get().ScreenHeight) / 2
		if projected, ok := s.appCtx.ProjectileManager.(projectedProjectileDrawer); ok {
			projected.DrawProjected(screen, s.cfg, camX, camY)
		} else {
			s.appCtx.ProjectileManager.DrawWithOffset(screen, camX, camY)
		}
	}
	if config.Get().CollisionBox {
		if pm := s.appCtx.ProjectileManager; pm != nil {
			pm.DrawCollisionBoxesWithOffset(func(b body.Collidable) {
				s.camera.DrawCollisionBox(screen, b)
			})
		}
	}
	if s.flashCount > 0 {
		screenutil.DrawScreenFlash(screen)
		s.flashCount--
	}
	if s.appCtx.VFX != nil {
		s.appCtx.VFX.Draw(screen, s.camera)
	}
	if s.debugDrawHook != nil {
		s.debugDrawHook(screen)
	}
	if s.pauseScreen != nil && s.pauseScreen.IsPaused() {
		s.drawPause(screen)
	}
	if s.sequencePlayer != nil {
		s.sequencePlayer.Draw(screen)
	}
}

// DrawOver renders overlays that must cover every screen image.
func (s *IsoPhaseScene) DrawOver(screen *ebiten.Image) {
	if s.sequencePlayer != nil {
		s.sequencePlayer.DrawOver(screen)
	}
	if s.overlayDrawHook != nil {
		s.overlayDrawHook(screen)
	}
}

const (
	isoItemOutline = iota
	isoItemTile
	isoItemBody
)

// isoDrawItem is one drawable in the isometric depth-sorted pass.
type isoDrawItem struct {
	depth int
	kind  int
	draw  func(*ebiten.Image)
}

// drawDepthSorted renders overhead tile layers, bodies, and the interaction
// highlight in one list ordered by worldX+worldY (the diamond painter rule).
// At equal depth the highlight draws first, then tiles, then bodies, so the
// target sprite and same-cell props sit above the highlight. Overhead tiles
// behind the highlight draw before it; tiles in front draw after it and cover
// it.
func (s *IsoPhaseScene) drawDepthSorted(screen *ebiten.Image, tm *tilemap.Tilemap, bodies []body.Collidable) {
	items := s.buildIsoDrawItems(tm, bodies)
	sortIsoDrawItems(items)
	for _, it := range items {
		it.draw(screen)
	}
}

func sortIsoDrawItems(items []isoDrawItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].depth != items[j].depth {
			return items[i].depth < items[j].depth
		}
		return items[i].kind < items[j].kind
	})
}

func (s *IsoPhaseScene) buildIsoDrawItems(tm *tilemap.Tilemap, bodies []body.Collidable) []isoDrawItem {
	items := make([]isoDrawItem, 0, len(bodies)+1)
	if s.interactTarget != nil {
		items = append(items, isoDrawItem{
			depth: draworder.IsoDepthFoot(s.interactTarget),
			kind:  isoItemOutline,
			draw:  s.drawInteractionOutline,
		})
	}
	if tm != nil && tm.IsoProjection != nil {
		proj := *tm.IsoProjection
		for _, tile := range tm.IsoOverheadTiles(proj) {
			items = append(items, isoDrawItem{
				depth: tile.Depth,
				kind:  isoItemTile,
				draw: func(dst *ebiten.Image) {
					s.drawIsoTile(dst, tile, proj)
				},
			})
		}
	}
	for _, b := range bodies {
		items = append(items, isoDrawItem{
			depth: draworder.IsoDepthFoot(b),
			kind:  isoItemBody,
			draw: func(dst *ebiten.Image) {
				s.drawBody(dst, b)
			},
		})
	}
	return items
}

// drawIsoTile draws one overhead tile at its absolute projected position
// through the camera, matching the base tilemap's scale and filter.
func (s *IsoPhaseScene) drawIsoTile(
	screen *ebiten.Image,
	t tilemap.IsoTile,
	proj tilemap.IsoProjection,
) {
	if t.Image == nil {
		return
	}
	cam := s.Camera()
	if cam == nil {
		return
	}
	opts := t.DrawOptions(proj)
	opts.Filter = isoFilter()
	cam.Draw(t.Image, opts, screen)
}

// drawShadows draws ground shadows at the projected ground position. Only
// airborne bodies produce a shadow.
func (s *IsoPhaseScene) drawShadows(screen *ebiten.Image, bodies []body.Collidable) {
	cam := s.Camera()
	if cam == nil {
		return
	}
	for _, b := range bodies {
		ab, ok := b.(shadow.AltitudeBody)
		if !ok || ab.Altitude() <= 0 {
			continue
		}
		bounds := shadow.ComputeBounds(ab)
		// ComputeBounds uses the visually raised anchor (GetPositionMin is
		// groundY - altitude). Project the ground-plane foot center instead.
		bounds.CenterY += float64(ab.Altitude())
		sx, sy := s.cfg.WorldToScreen(int(bounds.CenterX), int(bounds.CenterY), 0)
		bounds.CenterX = float64(sx)
		bounds.CenterY = float64(sy)
		shadow.DrawAt(screen, cam, bounds, shadow.ShadowColor)
	}
}

// drawBody draws one body at its projected screen position. Removed items are
// skipped and tilemap obstacles only render collision boxes when debugging.
func (s *IsoPhaseScene) drawBody(screen *ebiten.Image, b body.Collidable) {
	if r, ok := b.(removableDrawable); ok && r.IsRemoved() {
		return
	}

	// Tilemap obstacles are drawable but have no sprite. Skip their transparent
	// image allocation and only render the collision box when debugging.
	if _, isTileObstacle := b.(*bodyphysics.ObstacleRect); !isTileObstacle {
		if d, ok := b.(body.Drawable); ok {
			s.drawProjected(screen, b, d)
		}
	}

	if config.Get().CollisionBox {
		s.drawProjectedCollisionBox(screen, b)
	}
}

// drawProjectedCollisionBox draws a body's collision rectangles in isometric
// screen space. The world-space axis-aligned rectangles become diamonds on
// screen, so each edge is projected independently and then run through the
// camera transform so panning and zooming move the boxes with the tiles.
func (s *IsoPhaseScene) drawProjectedCollisionBox(screen *ebiten.Image, b body.Collidable) {
	cam := s.Camera()
	if cam == nil {
		return
	}

	clr := color.RGBA{G: 0xff, A: 0xff} // non-obstructive
	if b.IsObstructive() {
		clr = color.RGBA{R: 0xff, A: 0xff}
	}

	for _, r := range b.CollisionPosition() {
		for _, e := range s.screenCollisionEdges(cam, r) {
			vector.StrokeLine(
				screen,
				float32(e[0]), float32(e[1]),
				float32(e[2]), float32(e[3]),
				1, clr, false,
			)
		}
	}
}

// screenCollisionEdges projects a world-space collision rectangle and applies
// the camera transform, returning screen-space edges.
func (s *IsoPhaseScene) screenCollisionEdges(
	cam *enginecamera.Controller, r image.Rectangle,
) [][4]float64 {
	edges := s.projectedCollisionEdges(r)
	k := cam.Kamera()
	for i := range edges {
		x0, y0 := k.ApplyCameraTransformToPoint(edges[i][0], edges[i][1])
		x1, y1 := k.ApplyCameraTransformToPoint(edges[i][2], edges[i][3])
		edges[i] = [4]float64{x0, y0, x1, y1}
	}
	return edges
}

// projectedCollisionEdges projects the four corners of a world-space collision
// rectangle and returns its edges in absolute projected coordinates.
func (s *IsoPhaseScene) projectedCollisionEdges(r image.Rectangle) [][4]float64 {
	corners := [4][2]float64{
		{float64(r.Min.X), float64(r.Min.Y)},
		{float64(r.Max.X), float64(r.Min.Y)},
		{float64(r.Max.X), float64(r.Max.Y)},
		{float64(r.Min.X), float64(r.Max.Y)},
	}

	edges := make([][4]float64, 0, len(corners))
	for i := range corners {
		next := (i + 1) % len(corners)
		x0, y0 := s.cfg.WorldToScreenF(corners[i][0], corners[i][1], 0)
		x1, y1 := s.cfg.WorldToScreenF(corners[next][0], corners[next][1], 0)
		edges = append(edges, [4]float64{x0, y0, x1, y1})
	}
	return edges
}

// drawProjected draws d, whose ImageOptions encode world-space placement,
// shifted so the sprite's bottom-center (the foot anchor) lands on the
// projected ground point. Because the diamond projection is affine, a single
// translation is exact and sprites stay upright (billboard).
func (s *IsoPhaseScene) drawProjected(screen *ebiten.Image, b body.Collidable, d body.Drawable) {
	opts := d.ImageOptions()
	d.UpdateImageOptions()
	if opts == nil {
		return
	}
	// Match the crisp nearest-neighbor default; the iso_linear_filter debug
	// flag enables smoothing for sub-pixel camera motion.
	opts.Filter = isoFilter()

	// UpdateImageOptions anchored the sprite at GetPositionMin (ground minus
	// altitude) in integer world pixels. Project the fractional ground anchor
	// instead so the sprite tracks the camera exactly while scrolling.
	x16, y16 := b.GetPosition16()
	unit := float64(fp16.To16(1))
	shape := b.GetShape()
	w, h := float64(shape.Width()), float64(shape.Height())
	gx, gy := float64(x16)/unit, float64(y16)/unit
	altitude := float64(b.Altitude())

	sx, sy := s.cfg.WorldToScreenF(gx+w/2, gy+h, altitude)

	ax, ay := b.GetPositionMin()
	opts.GeoM.Translate(sx-(float64(ax)+w/2), sy-(float64(ay)+h))
	s.Camera().Draw(d.Image(), opts, screen)
}

func (s *IsoPhaseScene) drawPause(screen *ebiten.Image) {
	if !s.canPause() || s.pauseScreen == nil || !s.pauseScreen.IsPaused() {
		return
	}
	cfg := config.Get()
	for x := 0; x < cfg.ScreenWidth; x++ {
		for y := 0; y < cfg.ScreenWidth; y++ {
			if x%2 == 0 && y%2 == 0 {
				vector.FillRect(screen, float32(x), float32(y), 1, 1, color.Black, false)
			}
		}
	}
	speed := 10
	initialW, initialH := cfg.ScreenWidth/4, cfg.ScreenHeight/4
	w := max(min(initialW+s.pauseScreen.Count()*speed, cfg.ScreenWidth/2), 1)
	h := max(min(initialH+s.pauseScreen.Count()*speed, cfg.ScreenHeight/2), 1)
	if s.pauseContainer == nil || s.pauseContainerW != w || s.pauseContainerH != h {
		s.pauseContainer = ebiten.NewImage(w, h)
		s.pauseContainerW, s.pauseContainerH = w, h
	}
	container := s.pauseContainer
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(cfg.ScreenWidth)/2, float64(cfg.ScreenHeight)/2)
	op.GeoM.Translate(-float64(w/2), -float64(h/2))
	container.Fill(color.Black)
	screen.DrawImage(container, op)
	if m := s.pauseScreen.Menu(); m != nil {
		m.Draw(screen, s.pauseScreen.Font(), cfg.ScreenWidth/2, cfg.ScreenHeight/2)
	}
}

// TriggerScreenFlash triggers a white screen flash effect for feedback.
func (s *IsoPhaseScene) TriggerScreenFlash() {
	s.flashCount = 2
}

// ResetTilemapImage clears the cached pre-rendered tilemap image.
func (s *IsoPhaseScene) ResetTilemapImage() {
	if s.tilemapScene == nil || s.tilemapScene.Tilemap() == nil {
		return
	}
	s.tilemapScene.Tilemap().ResetImage()
}

// --- test support -----------------------------------------------------------

// TestOptions configures a scene created via NewForTest.
type TestOptions struct {
	CameraCenterX          float64
	CameraCenterY          float64
	ScreenWidth            float64
	ScreenHeight           float64
	HasPlayerStartPosition bool
	IsoConfig              isometrickit.IsoConfig
}

// NewForTest creates an IsoPhaseScene in a minimal headless state suitable for
// unit tests. It must not be used in production code.
func NewForTest(opts TestOptions) *IsoPhaseScene {
	cfg := opts.IsoConfig
	if cfg == (isometrickit.IsoConfig{}) {
		cfg = isometrickit.DefaultIsoConfig()
	}
	appCfg := config.Get()
	sw := opts.ScreenWidth
	if sw == 0 {
		sw = float64(appCfg.ScreenWidth)
	}
	sh := opts.ScreenHeight
	if sh == 0 {
		sh = float64(appCfg.ScreenHeight)
	}

	cam := enginecamera.NewController(opts.CameraCenterX, opts.CameraCenterY)
	cam.DisableSmoothing()
	cam.SetCenter(opts.CameraCenterX, opts.CameraCenterY)

	s := newScene(cam, &testSpace{}, sw, sh)
	s.cfg = cfg
	s.hasPlayer = opts.HasPlayerStartPosition
	return s
}

// AddBodyForTest adds a body directly to the space for testing.
func (s *IsoPhaseScene) AddBodyForTest(b body.Collidable) {
	s.space.AddBody(b)
}

// SpaceContainsBodyForTest reports whether the given body is still in the space.
func (s *IsoPhaseScene) SpaceContainsBodyForTest(b body.Collidable) bool {
	for _, c := range s.space.Bodies() {
		if c == b {
			return true
		}
	}
	return false
}

// SetPlayerForTest injects a mock player for testing. Delegates to SetPlayer.
func (s *IsoPhaseScene) SetPlayerForTest(p Player) {
	s.SetPlayer(p)
}

// SetSetNewStateFatalRecorder overrides the SetNewStateFatal call path so tests
// can assert it was invoked with the correct state.
func (s *IsoPhaseScene) SetSetNewStateFatalRecorder(f func(actors.ActorStateEnum)) {
	s.setNewStateFatalHook = f
}

// DeathActiveForTest returns whether the death sequence is active.
func (s *IsoPhaseScene) DeathActiveForTest() bool { return s.DeathActive() }

// CameraForTest returns the underlying engine camera controller.
func (s *IsoPhaseScene) CameraForTest() *enginecamera.Controller {
	return s.Camera()
}

// --- minimal in-test space implementation -----------------------------------

type testSpace struct {
	bodies []body.Collidable
}

func (s *testSpace) AddBody(b body.Collidable) { s.bodies = append(s.bodies, b) }
func (s *testSpace) Bodies() []body.Collidable { return s.bodies }
func (s *testSpace) RemoveBody(b body.Collidable) {
	for i, c := range s.bodies {
		if c == b {
			s.bodies = append(s.bodies[:i], s.bodies[i+1:]...)
			return
		}
	}
}
func (s *testSpace) QueueForRemoval(body.Collidable)                                     {}
func (s *testSpace) ProcessRemovals()                                                    {}
func (s *testSpace) Clear()                                                              {}
func (s *testSpace) ResolveCollisions(body.Collidable) (bool, bool)                      { return false, false }
func (s *testSpace) SetTilemapDimensionsProvider(tilemaplayer.TilemapDimensionsProvider) {}
func (s *testSpace) GetTilemapDimensionsProvider() tilemaplayer.TilemapDimensionsProvider {
	return nil
}
func (s *testSpace) Find(id string) body.Collidable {
	for _, b := range s.bodies {
		if b.ID() == id {
			return b
		}
	}
	return nil
}
func (s *testSpace) Query(image.Rectangle) []body.Collidable { return nil }
