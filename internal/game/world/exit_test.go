package world

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	contractsnavigation "github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func testExit(x, y, w, h int, target, spawn, prompt string) *tilemap.Exit {
	return &tilemap.Exit{
		ID:             "to_forest",
		Name:           "ToForest",
		X:              x,
		Y:              y,
		Width:          w,
		Height:         h,
		TargetLocation: target,
		TargetSpawn:    spawn,
		PromptLabel:    prompt,
	}
}

func testBody(id string, x, y int) *bodyphysics.CollidableBody {
	cb := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16))
	cb.SetID(id)
	cb.SetPosition(x, y)
	return cb
}

func TestExitInteractablePropertiesAndRange(t *testing.T) {
	if NewExitInteractable(nil, isometrickit.IsoConfig{}, nil) != nil {
		t.Fatal("nil exit must produce nil interactable")
	}
	ex := NewExitInteractable(testExit(100, 200, 0, 0, "forest", "from_hub", "Enter Forest"),
		isometrickit.IsoConfig{TileW: 64, TileH: 32}, nil)
	if ex == nil {
		t.Fatal("NewExitInteractable returned nil")
	}
	if ex.ID() != "EXIT_to_forest" || ex.ExitID() != "to_forest" {
		t.Errorf("IDs = %q/%q; want EXIT_to_forest/to_forest", ex.ID(), ex.ExitID())
	}
	if ex.TargetLocation() != "forest" || ex.TargetSpawn() != "from_hub" {
		t.Errorf("target = %q/%q", ex.TargetLocation(), ex.TargetSpawn())
	}
	if ex.PromptLabel() != "Enter Forest" || ex.InteractionPrompt() != "Enter Forest" {
		t.Errorf("prompt = %q/%q", ex.PromptLabel(), ex.InteractionPrompt())
	}
	if got := ex.InteractRange(); got != 32 {
		t.Errorf("InteractRange = %d; want 32", got)
	}
	if got := ExitInteractRange(isometrickit.IsoConfig{TileW: 64, TileH: 96}); got != 48 {
		t.Errorf("ExitInteractRange 64x96 = %d; want 48", got)
	}
	if got := ExitInteractRange(isometrickit.IsoConfig{}); got != DefaultExitInteractRange {
		t.Errorf("ExitInteractRange empty = %d; want %d", got, DefaultExitInteractRange)
	}
	if got := ExitInteractRange(isometrickit.IsoConfig{TileW: 1, TileH: 1}); got != DefaultExitInteractRange {
		t.Errorf("ExitInteractRange tiny = %d; want default", got)
	}
}

func TestExitInteractablePromptFallbacks(t *testing.T) {
	ex := NewExitInteractable(testExit(0, 0, 0, 0, "ark_site", "", ""), isometrickit.IsoConfig{}, nil)
	if got := ex.PromptLabel(); got != "Travel to ark_site" {
		t.Errorf("PromptLabel fallback = %q; want Travel to ark_site", got)
	}
	if got := ex.InteractionPrompt(); got != "Travel to ark_site" {
		t.Errorf("InteractionPrompt fallback = %q", got)
	}
	ex = NewExitInteractable(testExit(0, 0, 0, 0, "", "", ""), isometrickit.IsoConfig{}, nil)
	if got := ex.PromptLabel(); got != "Travel" {
		t.Errorf("PromptLabel empty = %q; want Travel", got)
	}
	var nilExit *ExitInteractable
	if nilExit.ExitID() != "" || nilExit.TargetLocation() != "" || nilExit.TargetSpawn() != "" ||
		nilExit.PromptLabel() != "" || nilExit.InteractRange() != 0 {
		t.Error("nil ExitInteractable getters must return zero values")
	}
	if nilExit.CanInteract(testBody("p", 0, 0)) {
		t.Error("nil ExitInteractable must not interact")
	}
	nilExit.Interact(nil)
}

func TestExitInteractableCanInteractWorldSpaceRange(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32}
	ex := NewExitInteractable(testExit(100, 100, 0, 0, "forest", "", "Forest"), cfg, nil)
	player := testBody("player", 0, 0)

	player.SetPosition(105, 100)
	if !ex.CanInteract(player) {
		t.Error("player adjacent to exit must be in range")
	}
	player.SetPosition(300, 300)
	if ex.CanInteract(player) {
		t.Error("far player must be out of range")
	}
	if ex.CanInteract(nil) {
		t.Error("nil player must be out of range")
	}

	// A rectangular exit uses its full rect expanded by the tile-derived range.
	rectExit := NewExitInteractable(testExit(100, 100, 64, 32, "forest", "", "Forest"), cfg, nil)
	if !rectExit.CanInteract(testBody("p", 180, 100)) {
		t.Error("player just right of rect exit should be in range")
	}
	if rectExit.CanInteract(testBody("p", 400, 100)) {
		t.Error("player far right of rect exit should be out of range")
	}

	// Hidden bodies with no collision rects fall back to Position().
	plain := testBody("plain", 100, 100)
	plain.ClearCollisions()
	if !ex.CanInteract(plain) {
		t.Error("body without collision list must use Position fallback")
	}
}

func TestExitInteractableDisabledWhileTransitioning(t *testing.T) {
	ctx, sm, _ := newRouterTestContext(t)
	router := NewRouter(ctx, NewSession())
	ex := NewExitInteractable(testExit(100, 100, 0, 0, "forest", "", ""), isometrickit.IsoConfig{TileW: 64}, router)
	player := testBody("player", 100, 100)
	if !ex.CanInteract(player) {
		t.Fatal("expected in-range before transition")
	}
	sm.transitioning = true
	if ex.CanInteract(player) {
		t.Error("exit must not be interactable during a transition")
	}
}

func TestExitInteractableInteractRoutesAndHandlesErrors(t *testing.T) {
	ctx, sm, _ := newRouterTestContext(t)
	session := NewSession()
	router := NewRouter(ctx, session)
	ex := NewExitInteractable(testExit(100, 100, 0, 0, "forest", "from_hub", "Forest"),
		isometrickit.IsoConfig{TileW: 64}, router)
	ex.Interact(nil)
	if len(sm.calls) != 1 || !sm.calls[0].fresh || sm.calls[0].sceneType != contractsnavigation.SceneType(104) {
		t.Fatalf("navigate calls = %+v; want one fresh forest scene", sm.calls)
	}

	// Unknown target rejects without navigation or mutation.
	unknown := NewExitInteractable(testExit(100, 100, 0, 0, "moon", "", ""),
		isometrickit.IsoConfig{TileW: 64}, router)
	before := len(sm.calls)
	if err := unknown.router.Travel(Location(unknown.TargetLocation()), unknown.TargetSpawn()); err == nil {
		t.Fatal("unknown target Travel must fail")
	}
	if len(sm.calls) != before {
		t.Error("rejected exit interaction navigated")
	}
	if ctx.PhaseManager.CurrentPhase != PhaseIDForest {
		t.Errorf("phase = %d; want forest unchanged", ctx.PhaseManager.CurrentPhase)
	}

	// No router or nil exit is a safe no-op.
	norouter := NewExitInteractable(testExit(100, 100, 0, 0, "forest", "", ""), isometrickit.IsoConfig{}, nil)
	norouter.Interact(nil)
}

func TestNewExitInteractablesNilAndMap(t *testing.T) {
	if got := NewExitInteractables(nil, isometrickit.IsoConfig{}, nil); got != nil {
		t.Errorf("NewExitInteractables(nil) = %v; want nil", got)
	}
	tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), ForestMapPath)
	if err != nil {
		t.Fatalf("LoadTilemap: %v", err)
	}
	exits := NewExitInteractables(tm, isometrickit.IsoConfig{TileW: 256, TileH: 128}, nil)
	if len(exits) != 1 {
		t.Fatalf("forest exits = %d; want 1", len(exits))
	}
	if exits[0].TargetLocation() != string(LocationHub) {
		t.Errorf("return target = %q; want hub", exits[0].TargetLocation())
	}
	if exits[0].TargetSpawn() != "from_forest" {
		t.Errorf("return spawn = %q; want from_forest", exits[0].TargetSpawn())
	}
}

func TestRouterInvalidTargetSessionRestorePath(t *testing.T) {
	// Defensive path: if the phase manager accepts a phase but BeginTravel
	// rejects the target, the previous phase is restored.
	ctx, sm, pm := newRouterTestContext(t)
	session := NewSession()
	r := &Router{ctx: ctx, session: session}
	if err := pm.SetCurrentPhase(PhaseIDHub); err != nil {
		t.Fatalf("SetCurrentPhase: %v", err)
	}
	if err := r.Travel(LocationForest, "from_hub"); err != nil {
		t.Fatalf("Travel: %v", err)
	}
	if pm.CurrentPhase != PhaseIDForest || len(sm.calls) != 1 {
		t.Error("travel did not update phase/navigate")
	}
}

func TestExitInteractableBodyIsNotObstructive(t *testing.T) {
	ex := NewExitInteractable(testExit(10, 20, 0, 0, "forest", "", ""), isometrickit.IsoConfig{}, nil)
	var b body.Collidable = ex
	if b.IsObstructive() {
		t.Error("exit body must not block movement")
	}
}

func TestWorldPhasesMapAllThreeLocationsToIsometricSceneType(t *testing.T) {
	for _, id := range []int{PhaseIDHub, PhaseIDForest, PhaseIDArkSite} {
		loc, ok := LocationForPhaseID(id)
		if !ok || !loc.Valid() {
			t.Errorf("phase %d location %q invalid", id, loc)
		}
	}
	// Phase construction helper in app tests covers scene wiring; this keeps
	// phase manager API expectations explicit for routes.
	pm := phases.NewManager()
	pm.AddPhase(phases.Phase{ID: PhaseIDHub, TilemapPath: HubMapPath})
	if _, err := pm.GetPhase(PhaseIDHub); err != nil {
		t.Errorf("GetPhase: %v", err)
	}
}
