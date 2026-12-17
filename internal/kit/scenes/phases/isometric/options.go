// Package isometricphasescene provides a genre-reusable isometric phase scene.
// Physics and collisions run in flat world XY pixel space; rendering projects
// entities onto the diamond grid defined by isometric.IsoConfig.
//
// The scene is standalone: it owns its lifecycle (tilemap, pause menu,
// sequences, goals, death handling) and does not embed another genre's scene.
// Platformer, beat-em-up and isometric are different games and evolve apart;
// only shared engine contracts are reused.
package isometricphasescene

import (
	"errors"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	enginecamera "github.com/boilerplate/ebiten-template/internal/engine/render/camera"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

// Player is the minimal interface the isometric scene requires from a player.
// It is a subset of isoactor.IsoActorEntity so mock and production types both
// satisfy it. ScreenPosition projects the foot anchor onto the diamond grid.
type Player interface {
	body.Collidable
	body.Drawable

	GetPositionMin() (x, y int)
	GetShape() body.Shape

	State() actors.ActorStateEnum
	SetImmobile(bool)
	GetCharacter() *actors.Character
	Update(body.BodiesSpace) error

	ScreenPosition() (sx, sy int)
}

// Options configures an IsoPhaseScene created via NewWithOptions.
// Ctx, PlayerFactory and IsoConfig are required; the rest are optional.
type Options struct {
	// Ctx is the shared application context (required).
	Ctx *app.AppContext
	// PlayerFactory constructs the player on scene start (required).
	PlayerFactory func(*app.AppContext) (Player, error)
	// IsoConfig is the diamond projection (defaults to DefaultIsoConfig).
	IsoConfig isometrickit.IsoConfig
	// DebugDrawHook is called at the end of Draw when non-nil (optional).
	DebugDrawHook func(*ebiten.Image)
	// DrawOverlay renders HUD content in DrawOver when non-nil (optional).
	DrawOverlay func(*ebiten.Image)
	// RebootSceneType is the scene navigated to after the player dies.
	RebootSceneType navigation.SceneType
	// MenuSceneType is the scene navigated to when exiting to the main menu.
	MenuSceneType navigation.SceneType
	// InitActors is an optional hook called after tilemap load to spawn entities.
	InitActors func(*scene.TilemapScene)
	// ResolvePlayerSpawn optionally selects the world-space ground point where
	// the player starts (for example a named SpawnPoints marker). Returning
	// found=false falls back to the map's PlayerStart layer.
	ResolvePlayerSpawn func(*tilemap.Tilemap) (x, y int, found bool)
	// InitialInteractHeld seeds the interact edge detector. Set true when the
	// interact press that opened this scene may still be held down.
	InitialInteractHeld bool
}

// NewWithOptions creates an IsoPhaseScene from the provided options.
func NewWithOptions(opts Options) (*IsoPhaseScene, error) {
	if opts.Ctx == nil {
		return nil, errors.New("isometricphasescene: Options.Ctx must not be nil")
	}
	if opts.PlayerFactory == nil {
		return nil, errors.New("isometricphasescene: Options.PlayerFactory must not be nil")
	}
	if opts.IsoConfig == (isometrickit.IsoConfig{}) {
		opts.IsoConfig = isometrickit.DefaultIsoConfig()
	}

	cfg := config.Get()
	sw := float64(cfg.ScreenWidth)
	sh := float64(cfg.ScreenHeight)

	cam := enginecamera.NewController(sw/2, sh/2)
	s := newScene(cam, nil, sw, sh)
	s.cfg = opts.IsoConfig
	s.appCtx = opts.Ctx
	s.playerFactory = opts.PlayerFactory
	s.initActors = opts.InitActors
	s.resolvePlayerSpawn = opts.ResolvePlayerSpawn
	s.interactHeld = opts.InitialInteractHeld
	s.rebootScene = opts.RebootSceneType
	s.menuScene = opts.MenuSceneType
	s.debugDrawHook = opts.DebugDrawHook
	s.overlayDrawHook = opts.DrawOverlay

	p, err := opts.PlayerFactory(opts.Ctx)
	if err != nil {
		return nil, err
	}
	s.player = p

	return s, nil
}
