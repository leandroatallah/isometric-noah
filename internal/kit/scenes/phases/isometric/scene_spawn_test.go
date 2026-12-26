package isometricphasescene_test

import (
	"image"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	enginescene "github.com/boilerplate/ebiten-template/internal/engine/scene"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

// spawnTestActor adapts mocks.MockActor to the kit scene's Player interface
// while staying an actors.ActorEntity so the scene can position and register it.
type spawnTestActor struct {
	*mocks.MockActor
}

func (a *spawnTestActor) ScreenPosition() (int, int) { return 0, 0 }

var _ isometricphasescene.Player = (*spawnTestActor)(nil)

func spawnTestMap(withPlayerStart bool) []byte {
	layers := `{
		"name":"SpawnPoints","type":"objectgroup","visible":false,
		"objects":[{"id":2,"name":"from_hub","x":4100,"y":2100}]
	}`
	if withPlayerStart {
		layers = `{
			"name":"PlayerStart","type":"objectgroup","visible":true,
			"objects":[{"id":1,"x":4024,"y":2112}]
		},` + layers
	}
	return []byte(`{
		"width":1,"height":1,"orientation":"isometric","tilewidth":256,"tileheight":128,
		"layers":[` + layers + `],
		"tilesets":[{"firstgid":1}]
	}`)
}

func newFullStartContext(t *testing.T, mapData []byte) *app.AppContext {
	t.Helper()
	assets := fstest.MapFS{
		"maps/test.tmj": &fstest.MapFile{Data: mapData},
	}
	pm := phases.NewManager()
	pm.AddPhase(phases.Phase{
		ID: 3, Name: "Test", TilemapPath: "maps/test.tmj",
		GoalType: phases.NoGoalType,
	})
	if err := pm.SetCurrentPhase(3); err != nil {
		t.Fatalf("SetCurrentPhase: %v", err)
	}
	ctx := &app.AppContext{
		Assets:       assets,
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
		PhaseManager: pm,
	}
	return ctx
}

func newSpawnTestActor() *spawnTestActor {
	actor := &mocks.MockActor{
		Id:  "player",
		Pos: image.Rect(0, 0, 32, 48),
	}
	return &spawnTestActor{MockActor: actor}
}

func TestFullOnStart_ResolvesNamedSpawnBeforeInitActors(t *testing.T) {
	ctx := newFullStartContext(t, spawnTestMap(true))
	var player *spawnTestActor
	resolverCalls := 0
	initCalled := false
	posAtInit := image.Rectangle{}

	scene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			player = newSpawnTestActor()
			return player, nil
		},
		IsoConfig: isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25},
		SpawnPointName: func() string {
			resolverCalls++
			return "from_hub"
		},
		InitActors: func(*enginescene.TilemapScene) {
			initCalled = true
			posAtInit = player.Pos
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}

	scene.OnStart()

	if resolverCalls != 1 {
		t.Errorf("SpawnPointName calls = %d; want 1", resolverCalls)
	}
	if !initCalled {
		t.Fatal("InitActors not called")
	}
	// Spawn marker from_hub is Tiled (4100,2100) -> world (8200,2100).
	// Actor bottom aligns with the marker, so top-left is y - height.
	want := image.Pt(8200, 2100-48)
	if posAtInit.Min != want {
		t.Errorf("player position at InitActors = %v; want %v", posAtInit.Min, want)
	}
	if got := player.Pos.Min; got != want {
		t.Errorf("player position after start = %v; want %v", got, want)
	}
	if _, found := ctx.ActorManager.Find("player"); !found {
		t.Error("player not registered in ActorManager")
	}
	if !sceneContains(ctx, player) {
		t.Error("player not added to physics space")
	}
}

func TestFullOnStart_FallsBackToPlayerStartWhenMarkerMissing(t *testing.T) {
	ctx := newFullStartContext(t, spawnTestMap(true))
	var player *spawnTestActor
	resolverCalls := 0

	scene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			player = newSpawnTestActor()
			return player, nil
		},
		IsoConfig: isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25},
		SpawnPointName: func() string {
			resolverCalls++
			return "missing_marker"
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	scene.OnStart()

	if resolverCalls != 1 {
		t.Errorf("SpawnPointName calls = %d; want 1", resolverCalls)
	}
	if !sceneContains(ctx, player) {
		t.Fatal("player not added to physics space on PlayerStart fallback")
	}
	// PlayerStart Tiled (4024,2112) -> world (8048,2112).
	want := image.Pt(8048, 2112-48)
	if got := player.Pos.Min; got != want {
		t.Errorf("player position = %v; want %v", got, want)
	}
}

func TestFullOnStart_WhenNoSpawnResolvesDoesNotActivatePlayer(t *testing.T) {
	ctx := newFullStartContext(t, spawnTestMap(false))
	var player *spawnTestActor
	resolverCalls := 0

	scene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			player = newSpawnTestActor()
			return player, nil
		},
		IsoConfig: isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25},
		SpawnPointName: func() string {
			resolverCalls++
			return "missing_marker"
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	scene.OnStart()

	if resolverCalls != 1 {
		t.Errorf("SpawnPointName calls = %d; want 1", resolverCalls)
	}
	if sceneContains(ctx, player) {
		t.Error("player added to space without any resolvable spawn")
	}
	if _, found := ctx.ActorManager.Find("player"); found {
		t.Error("player registered in ActorManager without any resolvable spawn")
	}
}

func TestFullOnStart_HeldInteractAtStartDoesNotTriggerUntilRelease(t *testing.T) {
	ctx := newFullStartContext(t, spawnTestMap(true))
	target := &interactTarget{
		mockIsoBody: newMockIsoBody("near", 0, 0, nil),
		can:         true,
	}

	scene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			return newSpawnTestActor(), nil
		},
		IsoConfig: isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25},
		InitActors: func(ts *enginescene.TilemapScene) {
			ts.PhysicsSpace().AddBody(target)
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}

	cmds := input.PlayerCommands{Interact: true}
	setInteractInput(t, &cmds)

	scene.OnStart()
	if err := scene.Update(); err != nil {
		t.Fatalf("Update while held: %v", err)
	}
	if target.calls != 0 {
		t.Fatalf("calls while E held from start = %d; want 0", target.calls)
	}

	cmds = input.PlayerCommands{}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update after release: %v", err)
	}
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update after fresh press: %v", err)
	}
	if target.calls != 1 {
		t.Errorf("calls after fresh press = %d; want 1", target.calls)
	}
}

func sceneContains(ctx *app.AppContext, want body.Collidable) bool {
	for _, b := range ctx.Space.Bodies() {
		if b == want {
			return true
		}
	}
	return false
}

func TestFullOnStart_SpawnPositionOverridesMarkers(t *testing.T) {
	tests := []struct {
		name string
		ok   bool
		want image.Point
	}{
		{name: "exact position wins", ok: true, want: image.Pt(500, 700-48)},
		{name: "not set falls back to the marker", ok: false, want: image.Pt(8200, 2100-48)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := newSpawnTestActor()
			scene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
				Ctx: newFullStartContext(t, spawnTestMap(true)),
				PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
					return player, nil
				},
				SpawnPointName: func() string { return "from_hub" },
				SpawnPosition:  func() (int, int, bool) { return 500, 700, tt.ok },
			})
			if err != nil {
				t.Fatalf("NewWithOptions: %v", err)
			}
			scene.OnStart()
			if got := player.Pos.Min; got != tt.want {
				t.Errorf("player position = %v; want %v", got, tt.want)
			}
		})
	}
}
