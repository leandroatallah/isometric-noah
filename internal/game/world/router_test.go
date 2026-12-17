package world

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/audio"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	"github.com/hajimehoshi/ebiten/v2"
)

func repoRoot() string {
	return filepath.Join("..", "..", "..")
}

type navCall struct {
	sceneType navigation.SceneType
	tr        navigation.Transition
	fresh     bool
}

type fakeSceneManager struct {
	transitioning bool
	calls         []navCall
	audio         audio.Manager
	current       navigation.Scene
}

func (m *fakeSceneManager) AudioManager() audio.Manager { return m.audio }
func (m *fakeSceneManager) Draw(_ *ebiten.Image)        {}
func (m *fakeSceneManager) DrawOver(_ *ebiten.Image)    {}
func (m *fakeSceneManager) NavigateTo(sceneType navigation.SceneType, tr navigation.Transition, fresh bool) {
	m.calls = append(m.calls, navCall{sceneType: sceneType, tr: tr, fresh: fresh})
}
func (m *fakeSceneManager) NavigateBack(_ navigation.Transition) {}
func (m *fakeSceneManager) SwitchTo(scene navigation.Scene)      { m.current = scene }
func (m *fakeSceneManager) Update() error                        { return nil }
func (m *fakeSceneManager) CurrentScene() navigation.Scene       { return m.current }
func (m *fakeSceneManager) IsTransitioning() bool                { return m.transitioning }
func (m *fakeSceneManager) ResetTilemapImage()                   {}

type stubTransition struct {
	started bool
}

func (s *stubTransition) Update()                   {}
func (s *stubTransition) Draw(_ *ebiten.Image)      {}
func (s *stubTransition) StartTransition(cb func()) { s.started = true; cb() }
func (s *stubTransition) EndTransition(_ func())    {}
func (s *stubTransition) IsRunning() bool           { return s.started }

func newTestPhaseManager() *phases.Manager {
	m := phases.NewManager()
	m.AddPhase(phases.Phase{ID: PhaseIDHub, TilemapPath: HubMapPath, SceneType: navigation.SceneType(103)})
	m.AddPhase(phases.Phase{ID: PhaseIDForest, TilemapPath: ForestMapPath, SceneType: navigation.SceneType(104)})
	m.AddPhase(phases.Phase{ID: PhaseIDArkSite, TilemapPath: ArkSiteMapPath, SceneType: navigation.SceneType(105)})
	return m
}

func newRouterTestContext(t *testing.T) (*app.AppContext, *fakeSceneManager, *phases.Manager) {
	t.Helper()
	pm := newTestPhaseManager()
	sm := &fakeSceneManager{}
	ctx := &app.AppContext{
		Assets:       os.DirFS(repoRoot()),
		PhaseManager: pm,
		SceneManager: sm,
	}
	return ctx, sm, pm
}

func writeMap(t *testing.T, layers []map[string]any) fstest.MapFS {
	t.Helper()
	tm := map[string]any{
		"width":       4,
		"height":      4,
		"tilewidth":   16,
		"tileheight":  16,
		"orientation": "isometric",
		"layers":      layers,
		"tilesets":    []map[string]any{{"firstgid": 1}},
	}
	data, err := json.Marshal(tm)
	if err != nil {
		t.Fatalf("marshal map: %v", err)
	}
	return fstest.MapFS{"maps/test.tmj": &fstest.MapFile{Data: data}}
}

func pointObject(name string, x, y float64, props map[string]string) map[string]any {
	propsList := make([]map[string]any, 0, len(props))
	for k, v := range props {
		propsList = append(propsList, map[string]any{"name": k, "type": "string", "value": v})
	}
	return map[string]any{
		"id": 1, "name": name, "x": x, "y": y, "width": 0, "height": 0,
		"properties": propsList,
	}
}

func TestRouterValidateAcceptedDoesNotMutate(t *testing.T) {
	ctx, sm, pm := newRouterTestContext(t)
	session := NewSession()
	r := NewRouter(ctx, session)

	plan, err := r.Validate(LocationForest, "from_hub")
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if plan.Location != LocationForest || plan.PhaseID != PhaseIDForest ||
		plan.SceneType != navigation.SceneType(104) || plan.TargetSpawn != "from_hub" {
		t.Errorf("plan = %+v", plan)
	}
	if pm.CurrentPhase != 0 {
		t.Errorf("Validate changed current phase to %d; want untouched 0", pm.CurrentPhase)
	}
	if session.CurrentLocation() != LocationHub || session.PendingSpawn() != "" {
		t.Error("Validate must not mutate session")
	}
	if len(sm.calls) != 0 {
		t.Errorf("Validate called NavigateTo %d times; want 0", len(sm.calls))
	}
}

func TestRouterValidateMissingSpawnFallsBackToPlayerStart(t *testing.T) {
	ctx, _, pm := newRouterTestContext(t)
	fsys := writeMap(t, []map[string]any{
		{
			"name": "PlayerStart", "type": "objectgroup", "visible": true,
			"objects": []any{pointObject("", 40, 80, nil)},
		},
	})
	ctx.Assets = fsys
	pm.AddPhase(phases.Phase{
		ID: PhaseIDForest, TilemapPath: "maps/test.tmj", SceneType: navigation.SceneType(204),
	})
	r := NewRouter(ctx, NewSession())

	plan, err := r.Validate(LocationForest, "missing_spawn")
	if err != nil {
		t.Fatalf("Validate fallback: %v", err)
	}
	if plan.TargetSpawn != "" {
		t.Errorf("TargetSpawn = %q; want empty fallback", plan.TargetSpawn)
	}
}

func TestRouterValidateRejections(t *testing.T) {
	makeBase := func() (*Router, *app.AppContext, *fakeSceneManager, *Session) {
		ctx, sm, _ := newRouterTestContext(t)
		session := NewSession()
		return NewRouter(ctx, session), ctx, sm, session
	}

	assertRejected := func(t *testing.T, r *Router, target Location, spawn string, wantSubstr string) {
		t.Helper()
		_, err := r.Validate(target, spawn)
		if err == nil {
			t.Fatalf("Validate(%q,%q) succeeded; want error", target, spawn)
		}
		if wantSubstr != "" && !strings.Contains(err.Error(), wantSubstr) {
			t.Errorf("error %q does not contain %q", err, wantSubstr)
		}
	}

	t.Run("unknown target", func(t *testing.T) {
		r, ctx, sm, session := makeBase()
		assertRejected(t, r, "moon", "", "unknown target location")
		if len(sm.calls) != 0 || ctx.PhaseManager.CurrentPhase != 0 ||
			session.CurrentLocation() != LocationHub || session.PendingSpawn() != "" {
			t.Error("rejected route mutated state")
		}
	})
	t.Run("nil router", func(t *testing.T) {
		var r *Router
		if _, err := r.Validate(LocationHub, ""); err == nil {
			t.Fatal("nil router must reject")
		}
		if err := r.Travel(LocationHub, ""); err == nil {
			t.Fatal("nil router Travel must reject")
		}
	})
	t.Run("nil context", func(t *testing.T) {
		r := &Router{session: NewSession()}
		assertRejected(t, r, LocationHub, "", "no app context")
	})
	t.Run("nil managers", func(t *testing.T) {
		ctx := &app.AppContext{Assets: os.DirFS(repoRoot())}
		r := NewRouter(ctx, NewSession())
		assertRejected(t, r, LocationHub, "", "phase manager is nil")
		ctx.PhaseManager = newTestPhaseManager()
		assertRejected(t, r, LocationHub, "", "scene manager is nil")
	})
	t.Run("transition in progress", func(t *testing.T) {
		r, _, sm, _ := makeBase()
		sm.transitioning = true
		assertRejected(t, r, LocationHub, "", "already in progress")
	})
	t.Run("missing phase", func(t *testing.T) {
		r, ctx, _, _ := makeBase()
		ctx.PhaseManager = phases.NewManager()
		assertRejected(t, r, LocationHub, "", "no phase")
	})
	t.Run("empty tilemap path", func(t *testing.T) {
		r, ctx, _, _ := makeBase()
		ctx.PhaseManager.AddPhase(phases.Phase{ID: PhaseIDHub})
		assertRejected(t, r, LocationHub, "", "no tilemap")
	})
	t.Run("nil assets", func(t *testing.T) {
		r, ctx, _, _ := makeBase()
		ctx.Assets = nil
		assertRejected(t, r, LocationHub, "", "filesystem is nil")
	})
	t.Run("missing map", func(t *testing.T) {
		r, ctx, _, _ := makeBase()
		ctx.PhaseManager.AddPhase(phases.Phase{ID: PhaseIDHub, TilemapPath: "missing.tmj"})
		assertRejected(t, r, LocationHub, "", "load target map")
	})
	t.Run("neither spawn nor PlayerStart", func(t *testing.T) {
		r, ctx, _, _ := makeBase()
		ctx.Assets = writeMap(t, []map[string]any{
			{"name": "Exits", "type": "objectgroup", "visible": true, "objects": []any{}},
		})
		ctx.PhaseManager.AddPhase(phases.Phase{ID: PhaseIDHub, TilemapPath: "maps/test.tmj"})
		assertRejected(t, r, LocationHub, "missing", "neither spawn")
	})
}

func TestRouterTravelAcceptedUpdatesStateAndNavigatesFresh(t *testing.T) {
	ctx, sm, pm := newRouterTestContext(t)
	session := NewSession()
	r := NewRouter(ctx, session)
	tr := &stubTransition{}
	r.TransitionFactory = func() navigation.Transition { return tr }

	if err := r.Travel(LocationArkSite, "from_hub"); err != nil {
		t.Fatalf("Travel: %v", err)
	}
	if pm.CurrentPhase != PhaseIDArkSite {
		t.Errorf("current phase = %d; want %d", pm.CurrentPhase, PhaseIDArkSite)
	}
	if session.CurrentLocation() != LocationArkSite {
		t.Errorf("session location = %q; want ark_site", session.CurrentLocation())
	}
	if session.PendingSpawn() != "from_hub" {
		t.Errorf("pending spawn = %q; want from_hub", session.PendingSpawn())
	}
	if !session.ConsumeStartInteractionHeld() {
		t.Error("accepted route must latch the held interact key")
	}
	if len(sm.calls) != 1 {
		t.Fatalf("NavigateTo calls = %d; want 1", len(sm.calls))
	}
	call := sm.calls[0]
	if call.sceneType != navigation.SceneType(105) || !call.fresh {
		t.Errorf("navigate call = %+v; want fresh scene 105", call)
	}
	if call.tr != tr {
		t.Errorf("transition = %v; want injected transition", call.tr)
	}
}

func TestRouterTravelAcceptedUsesDefaultFader(t *testing.T) {
	ctx, sm, _ := newRouterTestContext(t)
	r := NewRouter(ctx, NewSession())
	if err := r.Travel(LocationForest, "from_hub"); err != nil {
		t.Fatalf("Travel: %v", err)
	}
	if len(sm.calls) != 1 || sm.calls[0].tr == nil {
		t.Fatalf("navigate calls = %+v; want one with non-nil transition", sm.calls)
	}
	if DefaultTransitionFactory() == nil {
		t.Error("DefaultTransitionFactory returned nil")
	}
}

func TestRouterTravelRejectedDoesNotMutateOrNavigate(t *testing.T) {
	ctx, sm, pm := newRouterTestContext(t)
	ctx.PhaseManager.SetCurrentPhase(PhaseIDHub)
	session := NewSession()
	session.SetCurrentLocation(LocationHub)
	session.SetPendingSpawn("keep")
	r := NewRouter(ctx, session)

	var logs bytes.Buffer
	oldOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(oldOutput) })

	if err := r.Travel("moon", "x"); err == nil {
		t.Fatal("Travel(moon) must fail")
	}
	if !strings.Contains(logs.String(), "route to \"moon\" rejected") {
		t.Errorf("rejection not logged: %q", logs.String())
	}
	if pm.CurrentPhase != PhaseIDHub {
		t.Errorf("phase = %d; want hub", pm.CurrentPhase)
	}
	if len(sm.calls) != 0 {
		t.Errorf("NavigateTo calls = %d; want 0", len(sm.calls))
	}
	if session.CurrentLocation() != LocationHub || session.PendingSpawn() != "keep" {
		t.Error("rejected Travel mutated session")
	}
	if session.ConsumeStartInteractionHeld() {
		t.Error("rejected Travel must not latch interact")
	}
}

func TestRouterTravelWithoutSessionRejects(t *testing.T) {
	ctx, sm, _ := newRouterTestContext(t)
	r := &Router{ctx: ctx}
	// Validate succeeds against the hub map, then Travel must reject because
	// the explicit nil session was not replaced.
	if _, err := r.Validate(LocationHub, ""); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := r.Travel(LocationHub, ""); err == nil {
		t.Fatal("Travel without session must fail")
	}
	if len(sm.calls) != 0 {
		t.Error("Travel without session navigated")
	}
	if r.Session() != nil {
		t.Errorf("Session() = %v; want nil", r.Session())
	}
}
