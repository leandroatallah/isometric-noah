// Package isometricphasescene provides a genre-reusable isometric phase scene.
// Physics and collisions run in flat world XY pixel space; rendering projects
// entities onto the diamond grid defined by isometric.IsoConfig.
//
// The scene composes the beat-em-up phase scene and replaces only its
// genre-specific pieces: draw order (painter's algorithm on wx+wy), per-entity
// screen projection, projected shadows, and the screen-space camera. Pause
// menu, sequences, goals and death handling are inherited unchanged.
package isometricphasescene

import (
	"errors"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/scene"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	beatemupphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/beatemup"
	"github.com/hajimehoshi/ebiten/v2"
)

// Player is the minimal interface the isometric scene requires from a player:
// the beat-em-up player surface plus the diamond projection hook.
type Player interface {
	beatemupphasescene.Player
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
	// RebootSceneType is the scene navigated to after the player dies.
	RebootSceneType navigation.SceneType
	// MenuSceneType is the scene navigated to when exiting to the main menu.
	MenuSceneType navigation.SceneType
	// InitActors is an optional hook called after tilemap load to spawn entities.
	InitActors func(*scene.TilemapScene)
}

// NewWithOptions creates an IsoPhaseScene from the provided options.
func NewWithOptions(opts Options) (*IsoPhaseScene, error) {
	if opts.PlayerFactory == nil {
		return nil, errors.New("isometricphasescene: Options.PlayerFactory must not be nil")
	}
	if opts.IsoConfig == (isometrickit.IsoConfig{}) {
		opts.IsoConfig = isometrickit.DefaultIsoConfig()
	}

	var player Player
	base, err := beatemupphasescene.NewWithOptions(beatemupphasescene.Options[beatemupphasescene.Player]{
		Ctx: opts.Ctx,
		PlayerFactory: func(ctx *app.AppContext) (beatemupphasescene.Player, error) {
			p, ferr := opts.PlayerFactory(ctx)
			if ferr != nil {
				return nil, ferr
			}
			player = p
			return p, nil
		},
		DebugDrawHook:   opts.DebugDrawHook,
		RebootSceneType: opts.RebootSceneType,
		MenuSceneType:   opts.MenuSceneType,
		InitActors:      opts.InitActors,
	})
	if err != nil {
		return nil, err
	}

	s := &IsoPhaseScene{
		BeatemupPhaseScene: base,
		cfg:                opts.IsoConfig,
		player:             player,
	}
	s.wireHooks()
	return s, nil
}
