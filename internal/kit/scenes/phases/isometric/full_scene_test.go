package isometricphasescene_test

import (
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	enginescene "github.com/boilerplate/ebiten-template/internal/engine/scene"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

func fullTestMapFS(t *testing.T) fstest.MapFS {
	t.Helper()
	tm := map[string]any{
		"width":       8,
		"height":      8,
		"tilewidth":   32,
		"tileheight":  32,
		"orientation": "isometric",
		"tilesets":    []map[string]any{{"firstgid": 1}},
		"layers": []map[string]any{
			{
				"name": "PlayerStart", "type": "objectgroup", "visible": true,
				"objects": []any{
					map[string]any{"id": 1, "name": "start", "x": 100, "y": 200, "width": 0, "height": 0},
				},
			},
			{
				"name": "SpawnPoints", "type": "objectgroup", "visible": false,
				"objects": []any{
					map[string]any{
						"id": 2, "name": "from_hub", "x": 300, "y": 400, "width": 0, "height": 0,
						"properties": []any{
							map[string]any{"name": "spawn_id", "type": "string", "value": "from_hub"},
						},
					},
				},
			},
			{
				"name": "Obstacles", "type": "objectgroup", "visible": true,
				"objects": []any{},
			},
			{
				"name": "Endpoint", "type": "objectgroup", "visible": true,
				"objects": []any{},
			},
		},
	}
	data, err := json.Marshal(tm)
	if err != nil {
		t.Fatalf("marshal map: %v", err)
	}
	return fstest.MapFS{"maps/test.tmj": &fstest.MapFile{Data: data}}
}

func newFullSceneTestContext(t *testing.T) *app.AppContext {
	t.Helper()
	pm := phases.NewManager()
	pm.AddPhase(phases.Phase{
		ID:          1,
		TilemapPath: "maps/test.tmj",
	})
	if err := pm.SetCurrentPhase(1); err != nil {
		t.Fatalf("SetCurrentPhase: %v", err)
	}
	return &app.AppContext{
		Assets:       fullTestMapFS(t),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
		PhaseManager: pm,
	}
}

func TestIsoPhaseScene_FullStartResolvesSpawnBeforeInitActors(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32}
	ctx := newFullSceneTestContext(t)
	player := newMockIsoPlayer("player", 0, 0, cfg)

	resolverCalls := 0
	var capturedX, capturedY, capturedFootY int
	var capturedShapeH int
	isoScene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			return player, nil
		},
		IsoConfig: cfg,
		ResolvePlayerSpawn: func(tm *tilemap.Tilemap) (int, int, bool) {
			resolverCalls++
			x, y, ok := tm.GetSpawnPoint("from_hub")
			return x, y, ok
		},
		InitActors: func(*enginescene.TilemapScene) {
			capturedX, capturedY = player.GetPositionMin()
			shape := player.GetShape()
			capturedShapeH = shape.Height()
			capturedFootY = capturedY + shape.Height()
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}

	isoScene.OnStart()

	if resolverCalls != 1 {
		t.Fatalf("resolver calls = %d; want 1", resolverCalls)
	}
	if capturedX != 300 || capturedFootY != 400 {
		t.Errorf("InitActors player = (%d, %d), footY=%d; want (300, ?), footY=400", capturedX, capturedFootY, capturedFootY)
	}
	if capturedY != 400-capturedShapeH {
		t.Errorf("InitActors player Y = %d; want %d", capturedY, 400-capturedShapeH)
	}
	px, py := player.GetPositionMin()
	if px != 300 || py != 400-player.GetShape().Height() {
		t.Errorf("player after start = (%d,%d); want (300,%d)", px, py, 400-player.GetShape().Height())
	}
}

func TestIsoPhaseScene_FullStartFallsBackToPlayerStart(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32}
	ctx := newFullSceneTestContext(t)
	player := newMockIsoPlayer("player", 0, 0, cfg)

	cases := []struct {
		name     string
		resolver func(*tilemap.Tilemap) (int, int, bool)
	}{
		{name: "missing marker", resolver: func(*tilemap.Tilemap) (int, int, bool) { return 0, 0, false }},
		{name: "nil resolver", resolver: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			player.SetPosition(1, 1)
			isoScene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
				Ctx: ctx,
				PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
					return player, nil
				},
				IsoConfig:          cfg,
				ResolvePlayerSpawn: tc.resolver,
			})
			if err != nil {
				t.Fatalf("NewWithOptions: %v", err)
			}
			isoScene.OnStart()
			px, py := player.GetPositionMin()
			if px != 100 || py != 200-player.GetShape().Height() {
				t.Errorf("player = (%d,%d); want PlayerStart (100,%d)", px, py, 200-player.GetShape().Height())
			}
		})
	}
}

func TestIsoPhaseScene_FullStartInitialInteractHeldRequiresRelease(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32}
	ctx := newFullSceneTestContext(t)
	target := &interactTarget{
		mockIsoBody: newMockIsoBody("target", 300*16, 380*16, nil),
		can:         true,
	}
	isoScene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			return newMockIsoPlayer("player", 0, 0, cfg), nil
		},
		IsoConfig: cfg,
		ResolvePlayerSpawn: func(*tilemap.Tilemap) (int, int, bool) {
			return 300, 400, true
		},
		InitialInteractHeld: true,
		InitActors: func(ts *enginescene.TilemapScene) {
			ts.PhysicsSpace().AddBody(target)
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	isoScene.OnStart()

	var cmds input.PlayerCommands
	setInteractInput(t, &cmds)

	// Holding the key that arrived with the scene must not trigger interact.
	cmds = input.PlayerCommands{Interact: true}
	if err := isoScene.Update(); err != nil {
		t.Fatalf("Update held: %v", err)
	}
	if target.calls != 0 {
		t.Fatalf("calls while held after arrival = %d; want 0", target.calls)
	}

	// Release then press edge-triggers normally.
	cmds = input.PlayerCommands{}
	if err := isoScene.Update(); err != nil {
		t.Fatalf("Update release: %v", err)
	}
	cmds = input.PlayerCommands{Interact: true}
	if err := isoScene.Update(); err != nil {
		t.Fatalf("Update press: %v", err)
	}
	if target.calls != 1 {
		t.Errorf("calls after fresh press = %d; want 1", target.calls)
	}
}

func TestIsoPhaseScene_FullStartNearestTieIsDeterministic(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32}
	ctx := newFullSceneTestContext(t)
	// Both targets are the same distance from the player; the real space
	// orders bodies by ID, so "target_a" must win regardless of the order
	// InitActors adds them.
	targetA := &interactTarget{
		mockIsoBody: newMockIsoBody("target_a", 280*16, 400*16, nil),
		can:         true,
	}
	targetB := &interactTarget{
		mockIsoBody: newMockIsoBody("target_b", 320*16, 400*16, nil),
		can:         true,
	}
	isoScene, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: ctx,
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			return newMockIsoPlayer("player", 0, 0, cfg), nil
		},
		IsoConfig: cfg,
		ResolvePlayerSpawn: func(*tilemap.Tilemap) (int, int, bool) {
			return 300, 400, true
		},
		InitActors: func(ts *enginescene.TilemapScene) {
			ts.PhysicsSpace().AddBody(targetB)
			ts.PhysicsSpace().AddBody(targetA)
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	isoScene.OnStart()

	var cmds input.PlayerCommands
	setInteractInput(t, &cmds)
	cmds = input.PlayerCommands{Interact: true}
	if err := isoScene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if targetA.calls != 1 || targetB.calls != 0 {
		t.Errorf("tie calls A=%d B=%d; want A=1 B=0 (deterministic space order)", targetA.calls, targetB.calls)
	}
}
