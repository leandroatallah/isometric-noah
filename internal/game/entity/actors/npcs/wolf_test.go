package gamenpcs

import (
	"image"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	bodycontract "github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

type wolfTestEnv struct {
	wolf   *WildWolfNPC
	player *cowDashPlayer
	store  *cowTestStore
	cmds   *input.PlayerCommands
	space  bodycontract.BodiesSpace
}

func newWolfTestEnv(t *testing.T) *wolfTestEnv {
	t.Helper()
	sp := space.NewSpace()
	sp.SetTilemapDimensionsProvider(stubDimensions{w: 7680, h: 2048})
	ctx := &app.AppContext{
		Assets:       os.DirFS(repoRoot(t)),
		ActorManager: actors.NewManager(),
		Space:        sp,
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	store := newCowTestStore()
	wolf, err := NewWildWolfNPC(ctx, cfg, WildCowConfig{
		ID:             "wolf_0",
		Location:       "forest",
		Name:           "wolf",
		Behaviour:      animals.BehaviourHostile,
		Use:            animals.UseNone,
		Rule:           animals.NewOfferFoodRule(3),
		InteractRadius: 96,
		VisionRadius:   160,
		CalmHoldFrames: 180,
		FoodSteps:      3,
		X:              400,
		Y:              400,
	}, store)
	if err != nil {
		t.Fatalf("NewWildWolfNPC: %v", err)
	}
	dog, err := NewWildDogNPC(ctx, cfg, WildDogConfig{
		ID: "player", Location: "forest", Behaviour: animals.BehaviourDocile,
		Use: animals.UseCompanion, Rule: animals.NewAutomaticRule(), WanderRadius: 96, X: 900, Y: 900,
	}, nil)
	if err != nil {
		t.Fatalf("NewWildDogNPC(player): %v", err)
	}
	player := &cowDashPlayer{WildDogNPC: dog}
	ctx.ActorManager.RegisterPrimary(player)

	cmds := input.PlayerCommands{}
	oldReader := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = oldReader })
	input.CommandsReader = func() input.PlayerCommands { return cmds }
	return &wolfTestEnv{wolf: wolf, player: player, store: store, cmds: &cmds, space: sp}
}

func (e *wolfTestEnv) placePlayerNear(dx int) {
	x, y := e.wolf.GetPositionMin()
	e.player.SetPosition(x+dx, y)
}

func TestWildWolfFoodOutsideVisionIgnoredAndInsideCountsStep(t *testing.T) {
	env := newWolfTestEnv(t)
	env.wolf.OnFoodLanded(3000, 3000)
	if env.wolf.eating {
		t.Error("food outside vision radius started eating; want ignored")
	}
	if got := env.wolf.Animal().Progress().Progress; got != 0 {
		t.Errorf("progress after ignored food = %d; want 0", got)
	}

	fx, fy := footAnchor(env.wolf)
	for step := 1; step <= 3; step++ {
		env.wolf.OnFoodLanded(fx, fy)
		if !env.wolf.eating {
			wx, wy := footAnchor(env.wolf)
			px, py := env.wolf.GetPositionMin()
			t.Fatalf("step %d: food inside vision did not start eating (progress=%+v lifecycle=%v food=(%d,%d) wolfFoot=(%d,%d) wolfPos=(%d,%d) vision=%.1f)",
				step, env.wolf.Animal().Progress(), env.wolf.Animal().Lifecycle(), fx, fy, wx, wy, px, py, env.wolf.visionRadius)
		}
		for i := 0; i < WolfEatFrames+5; i++ {
			if err := env.wolf.Update(env.space); err != nil {
				t.Fatalf("wolf Update: %v", err)
			}
			if !env.wolf.eating {
				break
			}
		}
		if got := env.wolf.Animal().Progress().Progress; got != step {
			t.Fatalf("progress after food %d = %d; want %d", step, got, step)
		}
	}
	if !env.wolf.Animal().Progress().Complete {
		t.Fatalf("wolf rule not complete after 3 food steps: %+v", env.wolf.Animal().Progress())
	}
	if got := env.store.progress["wolf_0"]; got != 3 {
		t.Errorf("stored progress = %d; want 3", got)
	}

	env.placePlayerNear(30)
	env.cmds.Interact = true
	if err := env.wolf.Update(env.space); err != nil {
		t.Fatalf("wolf Update capture: %v", err)
	}
	if !env.store.captured["wolf_0"] {
		t.Error("E near a fully tamed wolf did not capture it")
	}
}

func TestWildWolfCalmAndHostileKnockback(t *testing.T) {
	env := newWolfTestEnv(t)
	env.placePlayerNear(60)
	env.cmds.Call = true
	if err := env.wolf.Update(env.space); err != nil {
		t.Fatalf("wolf Update calm: %v", err)
	}
	if env.wolf.calmRemaining <= 0 {
		t.Error("F near the wolf did not calm it")
	}
	if env.wolf.attackCooldown != 0 || env.wolf.rootFrames != 0 {
		t.Error("calmed wolf attacked or knocked back the player")
	}

	env2 := newWolfTestEnv(t)
	env2.placePlayerNear(10)
	if err := env2.wolf.Update(env2.space); err != nil {
		t.Fatalf("wolf Update hostile: %v", err)
	}
	if env2.wolf.attackCooldown != WolfAttackCooldownFrames {
		t.Errorf("attack cooldown = %d; want %d", env2.wolf.attackCooldown, WolfAttackCooldownFrames)
	}
	if env2.wolf.rootFrames != CowKnockbackFrames {
		t.Errorf("knockback root frames = %d; want %d", env2.wolf.rootFrames, CowKnockbackFrames)
	}
}

func TestWildWolfRespectsObstacles(t *testing.T) {
	// The wolf starts at (400,400) with a 32x32 body. Every obstacle stands
	// on its right side, across the whole vision radius.
	wall := image.Rect(440, 100, 480, 700)
	keepOutWall := func() *testObstacleBody {
		zone := newTestObstacleBody("tree_area", wall.Min.X, wall.Min.Y, wall.Dx(), wall.Dy(), false)
		zone.keepOut = wall
		return zone
	}
	solidWall := func() *testObstacleBody {
		return newTestObstacleBody("rock", wall.Min.X, wall.Min.Y, wall.Dx(), wall.Dy(), true)
	}
	tests := []struct {
		name     string
		obstacle func() *testObstacleBody
		food     bool
		blocked  bool
	}{
		{name: "free chase", blocked: false},
		{name: "chase blocked by solid body", obstacle: solidWall, blocked: true},
		{name: "chase blocked by tree patch", obstacle: keepOutWall, blocked: true},
		{name: "free food walk", food: true, blocked: false},
		{name: "food walk blocked by solid body", obstacle: solidWall, food: true, blocked: true},
		{name: "food walk blocked by tree patch", obstacle: keepOutWall, food: true, blocked: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newWolfTestEnv(t)
			if tt.obstacle != nil {
				env.space.AddBody(tt.obstacle())
			}
			if tt.food {
				fx, fy := footAnchor(env.wolf)
				env.wolf.OnFoodLanded(fx+120, fy)
			} else {
				env.placePlayerNear(90)
			}
			for frame := range WolfApproachMaxFrames {
				if err := env.wolf.Update(env.space); err != nil {
					t.Fatalf("wolf Update: %v", err)
				}
				if tt.blocked && env.wolf.Position().Overlaps(wall) {
					t.Fatalf("frame %d: wolf %v entered obstacle %v", frame, env.wolf.Position(), wall)
				}
			}
			x, _ := env.wolf.GetPositionMin()
			if x <= 400 {
				t.Errorf("wolf x = %d; want it to walk toward the target", x)
			}
			if passed := x+32 > wall.Min.X; passed == tt.blocked {
				t.Errorf("wolf x = %d, reached the wall area = %v; want %v", x, passed, !tt.blocked)
			}
		})
	}
}

func TestWildWolfGivesUpOnUnreachableFood(t *testing.T) {
	env := newWolfTestEnv(t)
	env.space.AddBody(newTestObstacleBody("rock", 440, 100, 40, 600, true))
	fx, fy := footAnchor(env.wolf)
	env.wolf.OnFoodLanded(fx+120, fy)

	for range WolfApproachMaxFrames - 1 {
		if err := env.wolf.Update(env.space); err != nil {
			t.Fatalf("wolf Update: %v", err)
		}
	}
	if !env.wolf.eating {
		t.Fatal("wolf gave up before the frame limit")
	}
	if err := env.wolf.Update(env.space); err != nil {
		t.Fatalf("wolf Update at limit: %v", err)
	}
	if env.wolf.eating {
		t.Fatal("wolf still walks to unreachable food after the frame limit")
	}
	if got := env.wolf.Animal().Progress().Progress; got != 0 {
		t.Errorf("progress after unreachable food = %d; want 0", got)
	}

	// Hostile again: Noah in reach gets knocked back.
	env.placePlayerNear(10)
	if err := env.wolf.Update(env.space); err != nil {
		t.Fatalf("wolf Update hostile: %v", err)
	}
	if env.wolf.rootFrames != CowKnockbackFrames {
		t.Errorf("knockback frames = %d; want %d (hostile again)", env.wolf.rootFrames, CowKnockbackFrames)
	}

	// The next landing gets a fresh frame limit and still counts when reached.
	fx, fy = footAnchor(env.wolf)
	env.wolf.OnFoodLanded(fx-60, fy)
	for range WolfApproachMaxFrames + WolfEatFrames {
		if err := env.wolf.Update(env.space); err != nil {
			t.Fatalf("wolf Update second food: %v", err)
		}
		if !env.wolf.eating {
			break
		}
	}
	if got := env.wolf.Animal().Progress().Progress; got != 1 {
		t.Errorf("progress after reachable food = %d; want 1", got)
	}
}
