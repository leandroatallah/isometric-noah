package gamesetup

import (
	"fmt"
	"image"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/transition"
	gamescene "github.com/boilerplate/ebiten-template/internal/game/scenes"
	gameisometricphase "github.com/boilerplate/ebiten-template/internal/game/scenes/phases/isometric"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

type checkpointGame struct {
	ctx     *app.AppContext
	session *world.Session
	manager *scene.SceneManager
	menu    *debugActionMenu
}

// newCheckpointGame wires the real scene manager, phases, and maps headlessly.
func newCheckpointGame(t *testing.T) *checkpointGame {
	t.Helper()
	oldCfg := *config.Get()
	config.Set(&config.AppConfig{ScreenWidth: 480, ScreenHeight: 270})
	oldReader := input.CommandsReader
	input.CommandsReader = func() input.PlayerCommands { return input.PlayerCommands{} }
	t.Cleanup(func() {
		config.Set(&oldCfg)
		input.CommandsReader = oldReader
	})

	pm := phases.NewManager()
	for _, p := range GetPhases() {
		pm.AddPhase(p)
	}
	manager := scene.NewSceneManager()
	ctx := &app.AppContext{
		Assets:       os.DirFS(appRepoRoot(t)),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
		PhaseManager: pm,
		SceneManager: manager,
	}
	session := world.NewSession()
	factory := scene.NewDefaultSceneFactory(gamescene.InitSceneMapWithSession(ctx, session))
	factory.SetAppContext(ctx)
	manager.SetFactory(factory)
	manager.SetAppContext(ctx)

	// Most of the test time is map parsing, so one test shares its maps.
	menu := &debugActionMenu{ctx: ctx, session: session, maps: newCheckpointMapCache(ctx.Assets, pm)}
	return &checkpointGame{ctx: ctx, session: session, manager: manager, menu: menu}
}

func (g *checkpointGame) tilemap(t *testing.T, cp checkpoint) *tilemap.Tilemap {
	t.Helper()
	tm, err := g.menu.maps.get(checkpointMaps[cp.Map])
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

// load selects the checkpoint the way the F7 menu does.
func (g *checkpointGame) load(t *testing.T, cp checkpoint) *gameisometricphase.Scene {
	t.Helper()
	before := g.manager.CurrentScene()
	g.menu.checkpoints = []checkpoint{cp}
	g.menu.Actions()[1].Run()
	current, ok := g.manager.CurrentScene().(*gameisometricphase.Scene)
	if !ok || g.manager.CurrentScene() == before {
		t.Fatalf("checkpoint %q did not start a fresh isometric scene", cp.ID)
	}
	return current
}

// problem returns why the checkpoint is broken, or nil. Position checks run
// against the bodies of the loaded scene, so trees, rocks, barriers, and the
// Ark count as obstacles too.
func (g *checkpointGame) problem(t *testing.T, cp checkpoint) error {
	t.Helper()
	if err := applyCheckpoint(cp, g.menu.maps, world.NewSession()); err != nil {
		return err
	}
	player := g.load(t, cp).Player()
	rects := player.CollisionPosition()
	if len(rects) == 0 {
		x, y := player.GetPositionMin()
		rects = []image.Rectangle{image.Rect(x, y, x+player.GetShape().Width(), y+player.GetShape().Height())}
	}
	tm := g.tilemap(t, cp)
	for _, r := range rects {
		for _, p := range []image.Point{
			r.Min, {X: r.Max.X - 1, Y: r.Min.Y}, {X: r.Min.X, Y: r.Max.Y - 1}, r.Max.Sub(image.Pt(1, 1)),
		} {
			if !onFloor(tm, p) {
				return fmt.Errorf("start %v is outside the floor", p)
			}
		}
		for _, b := range g.ctx.Space.Bodies() {
			if b.ID() == player.ID() || !b.IsObstructive() {
				continue
			}
			if overlapsAny(r, b) {
				return fmt.Errorf("start %v is inside obstacle %q", r, b.ID())
			}
		}
	}
	// A dog or goat companion appears on Noah's spot and cannot walk out of a
	// tree patch. A mount has no actor of its own, so it is not affected.
	if companion, ok := g.ctx.ActorManager.Find(cp.Active); ok {
		for _, b := range g.ctx.Space.Bodies() {
			zone, ok := b.(interface {
				AnimalKeepOutRect() (image.Rectangle, bool)
			})
			if !ok {
				continue
			}
			if r, has := zone.AnimalKeepOutRect(); has && companion.Position().Overlaps(r) {
				return fmt.Errorf("active %q would be stuck in the tree patch %v", cp.Active, r)
			}
		}
	}
	return nil
}

func overlapsAny(r image.Rectangle, b body.Collidable) bool {
	for _, other := range b.CollisionPosition() {
		if r.Overlaps(other) {
			return true
		}
	}
	return false
}

func onFloor(tm *tilemap.Tilemap, p image.Point) bool {
	layer, ok := tm.FindLayerByName("Floor")
	if !ok || p.X < 0 || p.Y < 0 {
		return false
	}
	col, row := p.X/tm.Tilewidth, p.Y/tm.Tileheight
	return col < layer.Width && row < layer.Height && layer.Data[row*layer.Width+col] != 0
}

func realCheckpoints(t *testing.T) []checkpoint {
	t.Helper()
	checkpoints, err := loadCheckpoints(os.DirFS(appRepoRoot(t)))
	if err != nil {
		t.Fatalf("loadCheckpoints: %v", err)
	}
	return checkpoints
}

func realCheckpoint(t *testing.T, id string) checkpoint {
	t.Helper()
	for _, cp := range realCheckpoints(t) {
		if cp.ID == id {
			return cp
		}
	}
	t.Skipf("checkpoint %q is no longer in %s", id, checkpointsPath)
	return checkpoint{}
}

// TestCheckpointsFileIsValid checks every shipped checkpoint against the real
// maps. Run it after editing assets/data/checkpoints.json.
func TestCheckpointsFileIsValid(t *testing.T) {
	game := newCheckpointGame(t)
	for _, cp := range realCheckpoints(t) {
		t.Run(cp.ID, func(t *testing.T) {
			if err := game.problem(t, cp); err != nil {
				t.Fatalf("checkpoint %q: %v", cp.ID, err)
			}
			for range 5 {
				if err := game.manager.Update(); err != nil {
					t.Fatalf("checkpoint %q: Update: %v", cp.ID, err)
				}
			}
			if got := game.session.ActiveAnimalID(); got != cp.Active {
				t.Errorf("checkpoint %q: active animal after start = %q; want %q", cp.ID, got, cp.Active)
			}
			for _, id := range cp.AtFarm {
				if !game.session.AnimalHomed(id) {
					t.Errorf("checkpoint %q: %q is not at the farm", cp.ID, id)
				}
			}
			// The animal the checkpoint is named after must be there to tame.
			if spec, ok := animalOnMap(cp.Near, checkpointMaps[cp.Map], game.tilemap(t, cp)); ok &&
				!game.session.AnimalCaptured(spec.ID) {
				if _, found := game.ctx.ActorManager.Find(spec.ID); !found {
					t.Errorf("checkpoint %q: wild %q did not appear", cp.ID, spec.ID)
				}
			}
		})
	}
}

func TestParseCheckpointsRejectsBadData(t *testing.T) {
	tests := []struct {
		name, data, want string
	}{
		{"malformed", `[`, "EOF"},
		{"trailing data", `[] []`, "unexpected data"},
		{"unknown field", `[{"id":"a","name":"A","map":"farm","speed":1}]`, "unknown field"},
		{"missing id", `[{"name":"A","map":"farm"}]`, "missing id"},
		{"missing name", `[{"id":"a","map":"farm"}]`, "missing name"},
		{"duplicate id", `[{"id":"a","name":"A","map":"farm"},{"id":"a","name":"B","map":"farm"}]`, `"a": duplicate id`},
		{"unknown map", `[{"id":"a","name":"A","map":"moon"}]`, `unknown map "moon"`},
		{"first forest is not a map", `[{"id":"a","name":"A","map":"forest"}]`, `unknown map "forest"`},
		{"short offset", `[{"id":"a","name":"A","map":"farm","near":"dog_0","offset":[1]}]`, "offset must be"},
		{"offset without near", `[{"id":"a","name":"A","map":"farm","offset":[1,2]}]`, "offset needs near"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseCheckpoints([]byte(tt.data)); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v; want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadCheckpointsReportsMissingFile(t *testing.T) {
	checkpoints, err := loadCheckpoints(fstest.MapFS{})
	if err == nil || len(checkpoints) != 0 {
		t.Fatalf("loadCheckpoints = %v, %v; want no checkpoints and an error", checkpoints, err)
	}
	if rows := newDebugActionMenu(nil, nil, checkpoints).Actions(); len(rows) != 1 {
		t.Fatalf("menu rows = %d; want only the Ark action", len(rows))
	}
}

func TestCheckpointValidation(t *testing.T) {
	tests := []struct {
		name string
		cp   checkpoint
		want string // empty = valid
	}{
		{"unknown farm animal", checkpoint{Map: "farm", AtFarm: []string{"cat_0"}}, `unknown animal "cat_0"`},
		{"unknown active animal", checkpoint{Map: "deep_forest", Active: "cat_0"}, `unknown animal "cat_0"`},
		{"duplicate farm animal", checkpoint{Map: "farm", AtFarm: []string{"dog_0", "dog_0"}}, "listed twice"},
		{"near missing from map", checkpoint{Map: "farm", Near: "wolf_0"}, `near "wolf_0"`},
		{"cow before the dog is home", checkpoint{Map: "farm", Near: "cow_0", Offset: []int{-400, 0}}, "does not appear"},
		{"active animal in the farm area", checkpoint{Map: "farm", Active: "dog_0"}, "sends it home"},
		{"active animal without a use", checkpoint{Map: "deep_forest", Active: "wolf_0"}, "cannot follow"},
		{"off the floor", checkpoint{Map: "farm", Near: "dog_0", Offset: []int{0, -5000}}, "outside the floor"},
		{"inside the barrier", checkpoint{Map: "farm", Near: "barrier_deep_forest", Offset: []int{64, 64}}, "inside obstacle"},
		{"companion inside a tree patch", checkpoint{
			Map: "farm", Near: "dog_0", Offset: []int{-360, -300}, Active: "dog_0",
		}, "stuck in the tree patch"},
		{"no companion inside a tree patch", checkpoint{
			Map: "farm", Near: "dog_0", Offset: []int{-360, -300},
		}, ""},
		{"mount on another map", checkpoint{Map: "ark_site", AtFarm: []string{"dog_0"}, Active: "horse_0"}, ""},
		{"farm animal taken along", checkpoint{
			Map: "farm", Near: "goat_0", Offset: []int{-400, 0},
			AtFarm: []string{"dog_0"}, Active: "dog_0",
		}, ""},
	}
	game := newCheckpointGame(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.cp.ID, tt.cp.Name = "test", "Test"
			err := game.problem(t, tt.cp)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("error = %v; want valid", err)
				}
				if got := game.session.ActiveAnimalID(); got != tt.cp.Active {
					t.Fatalf("active animal = %q; want %q", got, tt.cp.Active)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v; want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestDebugMenuListsCheckpointsInFileOrder(t *testing.T) {
	checkpoints := realCheckpoints(t)
	rows := newDebugActionMenu(nil, nil, checkpoints).Actions()
	got := make([]string, 0, len(rows))
	for _, row := range rows {
		got = append(got, row.Text())
	}
	want := []string{debugCompleteArkLabel}
	for _, cp := range checkpoints {
		want = append(want, debugCheckpointPrefix+cp.Name)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rows = %q; want %q", got, want)
	}
}

func TestLoadCheckpointResetsTheSession(t *testing.T) {
	game := newCheckpointGame(t)
	cp := realCheckpoint(t, "after_goat")
	materials, progress := game.session.Materials, game.session.ArkProgress()

	var positions []image.Point
	var records [][]world.AnimalRecord
	for range 2 {
		game.session.Materials.AddWood(2)
		if _, ok := game.session.ArkProgress().Deposit(game.session.Materials); !ok {
			t.Fatal("setup deposit failed")
		}
		game.session.Materials.AddStone(1)
		game.session.MarkBarrierBroken("barrier_deep_forest")
		game.session.UseFood()

		x, y := game.load(t, cp).Player().GetPositionMin()
		positions = append(positions, image.Pt(x, y))
		records = append(records, game.session.CapturedAnimals())

		if game.session.Materials != materials || game.session.ArkProgress() != progress {
			t.Fatal("reset replaced the shared Materials or Ark pointer")
		}
		if materials.Wood() != 0 || materials.Stone() != 0 || progress.Deposited().Wood != 0 {
			t.Errorf("materials or Ark deposits survived the reset")
		}
		if !materials.CanCollectWood() || !materials.CanCollectStone() {
			t.Error("collection is blocked after the reset")
		}
		if game.session.BarrierBroken("barrier_deep_forest") || game.session.Food() != world.DefaultFoodCount {
			t.Error("barrier or food state survived the reset")
		}
		if game.session.CurrentLocation() != world.LocationForest {
			t.Errorf("location = %q; want forest", game.session.CurrentLocation())
		}
		if game.ctx.ActionMenu == nil {
			t.Error("F7 menu is gone after loading")
		}
	}
	if positions[0] != positions[1] || !reflect.DeepEqual(records[0], records[1]) {
		t.Errorf("second load differs: %v %+v vs %v %+v", positions[0], records[0], positions[1], records[1])
	}
}

func TestLoadCheckpointStopsDialogueSoundAndEffects(t *testing.T) {
	game := newCheckpointGame(t)
	dialogue := &mocks.MockDialogueManager{}
	sound := &mocks.MockAudioManager{}
	cleared := 0
	game.ctx.DialogueManager = dialogue
	game.ctx.AudioManager = sound
	game.ctx.VFX = &mocks.MockVFXManager{ClearFunc: func() { cleared++ }}

	game.load(t, realCheckpoint(t, "beginning"))
	if dialogue.StopCalls != 1 || sound.StopAllCount != 1 || cleared != 1 {
		t.Errorf("dialogue stops = %d, sound stops = %d, effect clears = %d; want 1 each",
			dialogue.StopCalls, sound.StopAllCount, cleared)
	}
}

func TestLoadCheckpointReplacesRunningFade(t *testing.T) {
	game := newCheckpointGame(t)
	if err := game.ctx.PhaseManager.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatal(err)
	}
	game.manager.NavigateTo(scenestypes.SceneIsometricPhase, nil, true)
	game.manager.NavigateTo(scenestypes.SceneIsometricPhase, transition.NewFader(0, 0), true)

	loaded := game.load(t, realCheckpoint(t, "dog"))
	for range 200 {
		if err := game.manager.Update(); err != nil {
			t.Fatal(err)
		}
	}
	if game.manager.CurrentScene() != loaded {
		t.Error("the old fade replaced the checkpoint scene")
	}
}

func TestLoadBrokenCheckpointLeavesTheGameUntouched(t *testing.T) {
	game := newCheckpointGame(t)
	game.session.Materials.AddWood(1)
	menu := newDebugActionMenu(game.ctx, game.session, []checkpoint{{ID: "bad", Name: "Bad", Map: "farm", Near: "nope"}})
	menu.Actions()[1].Run()
	if game.manager.CurrentScene() != nil || game.session.Materials.Wood() != 1 {
		t.Error("a broken checkpoint changed the game")
	}
}
