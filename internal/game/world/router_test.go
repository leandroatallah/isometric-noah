package world

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	phaseskit "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases"
)

type routingFakePhases struct {
	byID    map[int]phases.Phase
	current int
	setErr  error
	setCall int
}

func (f *routingFakePhases) GetPhase(id int) (phases.Phase, error) {
	p, ok := f.byID[id]
	if !ok {
		return phases.Phase{}, errors.New("phase not found")
	}
	return p, nil
}

func (f *routingFakePhases) SetCurrentPhase(id int) error {
	f.setCall++
	if f.setErr != nil {
		return f.setErr
	}
	if _, ok := f.byID[id]; !ok {
		return errors.New("phase not found")
	}
	f.current = id
	return nil
}

type routingFakeNavigator struct {
	calls      int
	sceneType  navigation.SceneType
	fresh      bool
	transition navigation.Transition
}

func (n *routingFakeNavigator) NavigateTo(
	sceneType navigation.SceneType, sceneTransition navigation.Transition, freshInstance bool,
) {
	n.calls++
	n.sceneType = sceneType
	n.fresh = freshInstance
	n.transition = sceneTransition
}

func routingTestAssets(t *testing.T) fs.FS {
	t.Helper()
	return fstest.MapFS{
		"maps/forest.tmj": &fstest.MapFile{Data: []byte(`{
			"width":1,"height":1,"orientation":"isometric","tilewidth":256,"tileheight":128,
			"layers":[
				{"name":"PlayerStart","type":"objectgroup","visible":true,"objects":[{"id":1,"x":4000,"y":2000}]},
				{"name":"SpawnPoints","type":"objectgroup","visible":false,"objects":[{"id":2,"name":"from_hub","x":4100,"y":2100}]}
			],
			"tilesets":[{"firstgid":1}]
		}`)},
		"maps/nostart.tmj": &fstest.MapFile{Data: []byte(`{
			"width":1,"height":1,"orientation":"isometric","tilewidth":256,"tileheight":128,
			"layers":[
				{"name":"SpawnPoints","type":"objectgroup","visible":false,"objects":[{"id":2,"name":"from_hub","x":4100,"y":2100}]}
			],
			"tilesets":[{"firstgid":1}]
		}`)},
		"maps/arksite.tmj": &fstest.MapFile{Data: []byte(`{
			"width":1,"height":1,"orientation":"isometric","tilewidth":256,"tileheight":128,
			"layers":[
				{"name":"PlayerStart","type":"objectgroup","visible":true,"objects":[{"id":1,"x":4000,"y":2000}]},
				{"name":"SpawnPoints","type":"objectgroup","visible":false,"objects":[{"id":2,"name":"from_hub","x":4100,"y":2100}]}
			],
			"tilesets":[{"firstgid":1}]
		}`)},
	}
}

func routingTestPhases() *routingFakePhases {
	return &routingFakePhases{
		byID: map[int]phases.Phase{
			PhaseHub: {
				ID: PhaseHub, Name: "Hub", TilemapPath: "maps/hub.tmj",
				Genre: phaseskit.GenreIsometric, SceneType: scenestypes.SceneIsometricPhase,
			},
			PhaseDeepForest: {
				ID: PhaseDeepForest, Name: "Deep Forest", TilemapPath: "maps/forest.tmj",
				Genre: phaseskit.GenreIsometric, SceneType: scenestypes.SceneIsometricPhase,
			},
			PhaseArkSite: {
				ID: PhaseArkSite, Name: "Ark Site", TilemapPath: "maps/nostart.tmj",
				Genre: phaseskit.GenreIsometric, SceneType: scenestypes.SceneIsometricPhase,
			},
		},
		current: PhaseHub,
	}
}

func TestRouterTravelToNamedSpawnNavigatesFreshScene(t *testing.T) {
	s := NewSession()
	pm := routingTestPhases()
	nav := &routingFakeNavigator{}
	r := NewRouter(routingTestAssets(t), pm, nav, s)

	if err := r.Travel(ExitRoute{TargetLocation: LocationDeepForest, TargetSpawn: "from_hub"}); err != nil {
		t.Fatalf("Travel error: %v", err)
	}

	if pm.current != PhaseDeepForest {
		t.Errorf("phase = %d; want %d", pm.current, PhaseDeepForest)
	}
	if got := s.CurrentLocation(); got != LocationDeepForest {
		t.Errorf("session location = %q; want %q", got, LocationDeepForest)
	}
	if got := s.PendingSpawn(); got != "from_hub" {
		t.Errorf("pending spawn = %q; want from_hub", got)
	}
	if nav.calls != 1 {
		t.Fatalf("NavigateTo calls = %d; want 1", nav.calls)
	}
	if nav.sceneType != scenestypes.SceneIsometricPhase {
		t.Errorf("scene type = %v; want isometric phase", nav.sceneType)
	}
	if !nav.fresh {
		t.Error("freshInstance = false; want true")
	}
	if nav.transition == nil {
		t.Error("transition = nil; want fader")
	}
}

func TestRouterTravelFallsBackToPlayerStartWhenMarkerMissing(t *testing.T) {
	s := NewSession()
	pm := routingTestPhases()
	nav := &routingFakeNavigator{}
	r := NewRouter(routingTestAssets(t), pm, nav, s)

	if err := r.Travel(ExitRoute{TargetLocation: LocationDeepForest, TargetSpawn: "missing_marker"}); err != nil {
		t.Fatalf("Travel error: %v", err)
	}
	if got := s.PendingSpawn(); got != "" {
		t.Errorf("pending spawn = %q; want empty (PlayerStart fallback)", got)
	}
	if pm.current != PhaseDeepForest {
		t.Errorf("phase = %d; want %d", pm.current, PhaseDeepForest)
	}
	if nav.calls != 1 {
		t.Fatalf("NavigateTo calls = %d; want 1", nav.calls)
	}
}

func TestRouterTravelRejectsInvalidRoutesWithoutSideEffects(t *testing.T) {
	tests := []struct {
		name   string
		route  ExitRoute
		phases func(*routingFakePhases)
	}{
		{
			name:  "unknown location",
			route: ExitRoute{TargetLocation: Location("moon"), TargetSpawn: "from_hub"},
		},
		{
			name:   "phase set failure",
			route:  ExitRoute{TargetLocation: LocationDeepForest, TargetSpawn: "from_hub"},
			phases: func(pm *routingFakePhases) { pm.setErr = errors.New("boom") },
		},
		{
			name:  "missing target tilemap",
			route: ExitRoute{TargetLocation: LocationHub, TargetSpawn: "from_hub"},
		},
		{
			name:  "missing marker and no PlayerStart",
			route: ExitRoute{TargetLocation: LocationArkSite, TargetSpawn: "missing_marker"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSession()
			s.SetCurrentLocation(LocationDeepForest)
			s.SetPendingSpawn("keep_me")
			pm := routingTestPhases()
			if tc.phases != nil {
				tc.phases(pm)
			}
			nav := &routingFakeNavigator{}
			r := NewRouter(routingTestAssets(t), pm, nav, s)

			if err := r.Travel(tc.route); err == nil {
				t.Fatal("Travel error = nil; want rejection")
			}
			if nav.calls != 0 {
				t.Errorf("NavigateTo calls = %d; want 0", nav.calls)
			}
			if pm.current != PhaseHub {
				t.Errorf("phase = %d; want unchanged %d", pm.current, PhaseHub)
			}
			if got := s.CurrentLocation(); got != LocationDeepForest {
				t.Errorf("session location = %q; want unchanged forest", got)
			}
			if got := s.PendingSpawn(); got != "keep_me" {
				t.Errorf("pending spawn = %q; want unchanged keep_me", got)
			}
		})
	}
}

func TestRouterTravelRejectsMissingDependencies(t *testing.T) {
	route := ExitRoute{TargetLocation: LocationDeepForest, TargetSpawn: "from_hub"}
	tests := []struct {
		name string
		r    *Router
	}{
		{name: "nil router", r: nil},
		{name: "nil session", r: NewRouter(routingTestAssets(t), routingTestPhases(), &routingFakeNavigator{}, nil)},
		{name: "nil phases", r: NewRouter(routingTestAssets(t), nil, &routingFakeNavigator{}, NewSession())},
		{name: "nil navigator", r: NewRouter(routingTestAssets(t), routingTestPhases(), nil, NewSession())},
		{name: "nil assets", r: NewRouter(nil, routingTestPhases(), &routingFakeNavigator{}, NewSession())},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.r.Travel(route); err == nil {
				t.Fatal("Travel error = nil; want rejection")
			}
		})
	}
}

func TestRouterTravelRejectsMissingPhase(t *testing.T) {
	pm := routingTestPhases()
	delete(pm.byID, PhaseDeepForest)
	s := NewSession()
	nav := &routingFakeNavigator{}
	r := NewRouter(routingTestAssets(t), pm, nav, s)

	err := r.Travel(ExitRoute{TargetLocation: LocationDeepForest, TargetSpawn: "from_hub"})
	if err == nil || !strings.Contains(err.Error(), "phase") {
		t.Fatalf("Travel error = %v; want phase rejection", err)
	}
	if nav.calls != 0 || s.CurrentLocation() != LocationHub || s.PendingSpawn() != "" {
		t.Error("rejected route mutated state")
	}
}

func TestRouterCompleteArkConstructionReturnsToFreshArkSiteAfterBlackScreen(t *testing.T) {
	pm := routingTestPhases()
	pm.byID[PhaseArkSite] = phases.Phase{
		ID: PhaseArkSite, Name: "Ark Site", TilemapPath: "maps/arksite.tmj",
		Genre: phaseskit.GenreIsometric, SceneType: scenestypes.SceneIsometricPhase,
	}
	s := NewSession()
	s.SetCurrentLocation(LocationArkSite)
	nav := &routingFakeNavigator{}
	r := NewRouter(routingTestAssets(t), pm, nav, s)

	if err := r.CompleteArkConstruction(); err != nil {
		t.Fatalf("CompleteArkConstruction error: %v", err)
	}
	if pm.current != PhaseArkSite {
		t.Errorf("phase = %d; want %d", pm.current, PhaseArkSite)
	}
	if got := s.CurrentLocation(); got != LocationArkSite {
		t.Errorf("session location = %q; want ark_site", got)
	}
	if got := s.PendingSpawn(); got != "from_hub" {
		t.Errorf("pending spawn = %q; want from_hub", got)
	}
	if nav.calls != 1 {
		t.Fatalf("NavigateTo calls = %d; want 1", nav.calls)
	}
	if nav.sceneType != scenestypes.SceneIsometricPhase {
		t.Errorf("scene type = %v; want isometric phase", nav.sceneType)
	}
	if !nav.fresh {
		t.Error("freshInstance = false; want true (rebuilt Ark-site scene)")
	}
	if nav.transition == nil {
		t.Error("transition = nil; want black-screen fader")
	}
	if ArkConstructionBlackDuration < 2*time.Second {
		t.Errorf("ArkConstructionBlackDuration = %v; want a few seconds of black screen", ArkConstructionBlackDuration)
	}
}
