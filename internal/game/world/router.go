package world

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"time"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/transition"
)

// ArkConstructionBlackDuration is how long the Ark completion event holds the
// black screen before fading back into the rebuilt Ark-site scene.
const ArkConstructionBlackDuration = 3 * time.Second

// ExitRoute is the destination requested by an exit entity.
type ExitRoute struct {
	TargetLocation Location
	TargetSpawn    string
}

// PhaseLookup is the subset of the phase manager routing needs.
type PhaseLookup interface {
	GetPhase(id int) (phases.Phase, error)
	SetCurrentPhase(id int) error
}

// SceneNavigator is the subset of the scene manager routing needs.
type SceneNavigator interface {
	NavigateTo(navigation.SceneType, navigation.Transition, bool)
}

// Router validates and performs location transitions.
type Router struct {
	assets fs.FS
	phases PhaseLookup
	nav    SceneNavigator
	s      *Session
}

// NewRouter constructs a router over the shared assets, phase manager,
// navigator, and session.
func NewRouter(assets fs.FS, phases PhaseLookup, nav SceneNavigator, s *Session) *Router {
	return &Router{assets: assets, phases: phases, nav: nav, s: s}
}

func (r *Router) reject(err error) error {
	log.Printf("world router: %v", err)
	return err
}

// Travel validates the route before mutating any state, then switches to the
// target phase with a fresh isometric scene and fader.
func (r *Router) Travel(route ExitRoute) error {
	return r.travel(route, transition.NewFader(0, config.Get().FadeVisibleDuration))
}

// CompleteArkConstruction returns to a fresh Ark-site scene after a longer
// black-screen hold so the completed Ark visual is revealed.
func (r *Router) CompleteArkConstruction() error {
	return r.travel(
		ExitRoute{TargetLocation: LocationArkSite, TargetSpawn: "from_hub"},
		transition.NewFader(0, ArkConstructionBlackDuration),
	)
}

func (r *Router) travel(route ExitRoute, sceneTransition navigation.Transition) error {
	if r == nil {
		return errors.New("router is nil")
	}
	if r.s == nil {
		return r.reject(errors.New("session is nil"))
	}
	if r.phases == nil {
		return r.reject(errors.New("phase lookup is nil"))
	}
	if r.nav == nil {
		return r.reject(errors.New("scene navigator is nil"))
	}
	if r.assets == nil {
		return r.reject(errors.New("assets are nil"))
	}

	phaseID, ok := PhaseIDForLocation(route.TargetLocation)
	if !ok {
		return r.reject(fmt.Errorf("unknown target location %q", route.TargetLocation))
	}
	phase, err := r.phases.GetPhase(phaseID)
	if err != nil {
		return r.reject(fmt.Errorf("target phase %d: %w", phaseID, err))
	}
	tm, err := tilemap.LoadTilemap(r.assets, phase.TilemapPath)
	if err != nil {
		return r.reject(fmt.Errorf("load target tilemap %q: %w", phase.TilemapPath, err))
	}
	if _, _, ok := tm.ResolveSpawnPosition(route.TargetSpawn); !ok {
		return r.reject(fmt.Errorf("target spawn %q does not resolve on %q", route.TargetSpawn, phase.TilemapPath))
	}

	pendingSpawn := ""
	if route.TargetSpawn != "" && tm.HasSpawnPoint(route.TargetSpawn) {
		pendingSpawn = route.TargetSpawn
	}

	if err := r.phases.SetCurrentPhase(phaseID); err != nil {
		return r.reject(fmt.Errorf("set target phase %d: %w", phaseID, err))
	}
	r.s.SetCurrentLocation(route.TargetLocation)
	r.s.SetPendingSpawn(pendingSpawn)
	r.nav.NavigateTo(phase.SceneType, sceneTransition, true)
	return nil
}
