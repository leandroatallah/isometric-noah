package world

import (
	"fmt"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/transition"
)

// RoutePlan is a validated location transition. It contains everything the
// router needs to mutate the phase/session and request a fresh scene.
type RoutePlan struct {
	Location    Location
	PhaseID     int
	SceneType   navigation.SceneType
	TargetSpawn string
}

// Router validates and executes isometric location transitions. Validation is
// side-effect free so unknown locations, missing maps, or missing spawn anchors
// never fade, clear actors, or change the current phase.
type Router struct {
	ctx     *app.AppContext
	session *Session
	// TransitionFactory optionally overrides the fade transition used for a
	// successful route. Tests can inject a deterministic transition; nil uses
	// the engine fader.
	TransitionFactory func() navigation.Transition
}

// NewRouter returns a router bound to ctx and session. A nil session uses the
// session attached to ctx (creating one if needed).
func NewRouter(ctx *app.AppContext, session *Session) *Router {
	if session == nil {
		session = EnsureSession(ctx)
	}
	return &Router{ctx: ctx, session: session}
}

// Session returns the session the router writes to.
func (r *Router) Session() *Session {
	if r == nil {
		return nil
	}
	return r.session
}

// Validate checks a target location and spawn marker. If spawnName is set but
// missing from the target map, the map's PlayerStart is used; when neither the
// named marker nor PlayerStart exists, validation fails. Validate never mutates
// the session, phase manager, scene manager or physics space.
func (r *Router) Validate(target Location, spawnName string) (RoutePlan, error) {
	var plan RoutePlan
	if r == nil || r.ctx == nil {
		return plan, fmt.Errorf("world: router has no app context")
	}
	phaseID, ok := PhaseIDForLocation(target)
	if !ok {
		return plan, fmt.Errorf("world: unknown target location %q", target)
	}
	if r.ctx.PhaseManager == nil {
		return plan, fmt.Errorf("world: phase manager is nil")
	}
	if r.ctx.SceneManager == nil {
		return plan, fmt.Errorf("world: scene manager is nil")
	}
	if r.ctx.SceneManager.IsTransitioning() {
		return plan, fmt.Errorf("world: scene transition already in progress")
	}
	phase, err := r.ctx.PhaseManager.GetPhase(phaseID)
	if err != nil {
		return plan, fmt.Errorf("world: target location %q has no phase %d: %w", target, phaseID, err)
	}
	if phase.TilemapPath == "" {
		return plan, fmt.Errorf("world: target location %q has no tilemap", target)
	}
	if r.ctx.Assets == nil {
		return plan, fmt.Errorf("world: assets filesystem is nil")
	}
	tm, err := tilemap.LoadTilemap(r.ctx.Assets, phase.TilemapPath)
	if err != nil {
		return plan, fmt.Errorf("world: load target map %q: %w", phase.TilemapPath, err)
	}

	resolvedSpawn := ""
	spawnFound := false
	if spawnName != "" {
		if _, ok := tm.FindSpawnPoint(spawnName); ok {
			resolvedSpawn = spawnName
			spawnFound = true
		}
	}
	if !spawnFound {
		if _, _, ok := tm.GetPlayerStartPosition(); !ok {
			return plan, fmt.Errorf(
				"world: target location %q has neither spawn %q nor PlayerStart",
				target, spawnName,
			)
		}
	}

	plan = RoutePlan{
		Location:    target,
		PhaseID:     phaseID,
		SceneType:   phase.SceneType,
		TargetSpawn: resolvedSpawn,
	}
	return plan, nil
}

// Travel validates and, only when validation succeeds, updates the session and
// current phase and starts a fresh-scene fade to the target location. Errors
// are logged and leave the current scene and session untouched.
func (r *Router) Travel(target Location, spawnName string) error {
	if r == nil {
		err := fmt.Errorf("world: nil router")
		log.Printf("world: route to %q rejected: %v", target, err)
		return err
	}
	plan, err := r.Validate(target, spawnName)
	if err != nil {
		log.Printf("world: route to %q rejected: %v", target, err)
		return err
	}
	if r.session == nil {
		err := fmt.Errorf("world: router has no session")
		log.Printf("world: route to %q rejected: %v", target, err)
		return err
	}
	prevPhase := r.ctx.PhaseManager.CurrentPhase
	if err := r.ctx.PhaseManager.SetCurrentPhase(plan.PhaseID); err != nil {
		log.Printf("world: route to %q rejected: %v", target, err)
		return err
	}
	if err := r.session.BeginTravel(plan.Location, plan.TargetSpawn); err != nil {
		// Restore the previous phase if the session rejects the target after
		// phase selection (defensive: Validate should have caught it).
		if restoreErr := r.ctx.PhaseManager.SetCurrentPhase(prevPhase); restoreErr != nil {
			log.Printf("world: restore phase %d failed: %v", prevPhase, restoreErr)
		}
		log.Printf("world: route to %q rejected: %v", target, err)
		return err
	}
	r.session.MarkInteractionConsumed()

	var tr navigation.Transition
	if r.TransitionFactory != nil {
		tr = r.TransitionFactory()
	} else {
		tr = transition.NewFader(0, config.Get().FadeVisibleDuration)
	}
	if tr == nil {
		tr = transition.NewFader(0, 0)
	}
	r.ctx.SceneManager.NavigateTo(plan.SceneType, tr, true)
	return nil
}

// DefaultTransitionFactory returns the engine fade used by location travel.
func DefaultTransitionFactory() navigation.Transition {
	return transition.NewFader(0, config.Get().FadeVisibleDuration)
}
