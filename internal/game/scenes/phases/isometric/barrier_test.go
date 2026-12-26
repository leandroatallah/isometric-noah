package gameisometricphase

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

// seedHomedGoat homes the dog and a goat on the farm roster.
func seedHomedGoat(t *testing.T, session *world.Session) {
	t.Helper()
	completeDogTutorialForTest(t, session)
	if !session.CaptureAnimal("goat_0", animals.UseCompanion, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal goat_0 = false")
	}
	session.HomeAtFarm()
	session.SetCurrentLocation(world.LocationHub)
}

func barrierBodies(ctx *app.AppContext) []*gameitems.BarrierItem {
	var found []*gameitems.BarrierItem
	for _, b := range ctx.Space.Bodies() {
		if barrier, ok := b.(*gameitems.BarrierItem); ok {
			found = append(found, barrier)
		}
	}
	return found
}

func TestBarrierBreakWithFarmGoat(t *testing.T) {
	oldCfg := *config.Get()
	config.Set(&config.AppConfig{ScreenWidth: 480, ScreenHeight: 270})
	t.Cleanup(func() { config.Set(&oldCfg) })

	ctx, _, _ := newSessionTestContext(t)
	session := world.NewSession()
	seedHomedGoat(t, session)
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	step := func(next input.PlayerCommands) {
		t.Helper()
		cmds = next
		if err := scene.Update(); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	step(input.PlayerCommands{})

	barriers := barrierBodies(ctx)
	if len(barriers) != 1 {
		t.Fatalf("barriers = %d; want 1", len(barriers))
	}
	player := scene.Player()
	atBarrier := func() {
		x, y := barriers[0].GetPositionMin()
		placePlayerFoot(player, x-8, y+64)
	}

	// Without a breaker companion there is no prompt and no break.
	atBarrier()
	step(input.PlayerCommands{})
	if scene.InteractTarget() != nil {
		t.Fatalf("InteractTarget = %v without a goat; want nil", scene.InteractTarget())
	}
	atBarrier()
	step(input.PlayerCommands{Interact: true})
	if session.BarrierBroken("barrier_deep_forest") {
		t.Fatal("barrier broke without a goat")
	}
	step(input.PlayerCommands{})

	// Activating the homed goat spawns its follower in the same scene.
	var goat *gamenpcs.FarmAnimalNPC
	for _, npc := range bodiesOf[*gamenpcs.FarmAnimalNPC](ctx) {
		if npc.ID() == "goat_0" {
			goat = npc
		}
	}
	if goat == nil {
		t.Fatal("homed goat not on the farm")
	}
	// Walk back first: the session location follows the camera area one frame
	// behind, and activation only works on the farm.
	placePlayerOnFarmAnimal(player, goat)
	step(input.PlayerCommands{})
	placePlayerOnFarmAnimal(player, goat)
	step(input.PlayerCommands{CompanionAction: true})
	step(input.PlayerCommands{})
	companions := bodiesOf[*gamenpcs.DogCompanion](ctx)
	if len(companions) != 1 || companions[0].ID() != "goat_0" {
		t.Fatalf("companions = %v; want the goat only", companions)
	}

	atBarrier()
	step(input.PlayerCommands{})
	if scene.InteractTarget() != barriers[0] {
		t.Fatalf("InteractTarget = %T; want the barrier", scene.InteractTarget())
	}
	// Walking into range with E already held must not break the barrier.
	// Stay inside the forest area: entering the farm dismisses the goat.
	placePlayerFoot(player, 9000, 896)
	step(input.PlayerCommands{Interact: true})
	atBarrier()
	step(input.PlayerCommands{Interact: true})
	if session.BarrierBroken("barrier_deep_forest") {
		t.Fatal("held E broke the barrier")
	}
	step(input.PlayerCommands{})
	atBarrier()
	step(input.PlayerCommands{Interact: true})
	step(input.PlayerCommands{})
	if !session.BarrierBroken("barrier_deep_forest") {
		t.Fatal("broken barrier not saved in session")
	}
	if got := len(barrierBodies(ctx)); got != 0 {
		t.Fatalf("barriers in space after break = %d; want 0", got)
	}

	// A new scene on the same session keeps it broken.
	ctx2, _, _ := newSessionTestContext(t)
	again := NewIsometricPhaseSceneWithSession(ctx2, session)
	again.OnStart()
	if err := again.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := len(barrierBodies(ctx2)); got != 0 {
		t.Fatalf("barriers after re-entry = %d; want 0", got)
	}
}

func TestSwappingCompanionKeepsOneFollower(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	session := world.NewSession()
	seedHomedGoat(t, session)
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	for _, id := range []string{"goat_0", world.DogCompanionID, "goat_0"} {
		var target *gamenpcs.FarmAnimalNPC
		for _, npc := range bodiesOf[*gamenpcs.FarmAnimalNPC](ctx) {
			if npc.ID() == id {
				target = npc
			}
		}
		if target == nil {
			t.Fatalf("%s not on the farm", id)
		}
		for _, next := range []input.PlayerCommands{{CompanionAction: true}, {}} {
			placePlayerOnFarmAnimal(scene.Player(), target)
			cmds = next
			if err := scene.Update(); err != nil {
				t.Fatalf("Update: %v", err)
			}
		}
		companions := bodiesOf[*gamenpcs.DogCompanion](ctx)
		if len(companions) != 1 || companions[0].ID() != id {
			t.Fatalf("after activating %s companions = %d; want only %s", id, len(companions), id)
		}
	}
}

func TestMapBarriersAreValidAndUnique(t *testing.T) {
	maps, err := filepath.Glob(filepath.Join(repoRoot(), "assets/tilemap/*/*.tmj"))
	if err != nil || len(maps) == 0 {
		t.Fatalf("glob maps: %v %v", maps, err)
	}
	seen := map[string]string{}
	for _, path := range maps {
		rel, err := filepath.Rel(repoRoot(), path)
		if err != nil {
			t.Fatal(err)
		}
		tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), filepath.ToSlash(rel))
		if err != nil {
			t.Fatalf("load %s: %v", rel, err)
		}
		specs, err := gameitems.ParseBarriers(tm.GetItemsPositionID())
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		for id := range specs {
			if other, ok := seen[id]; ok {
				t.Errorf("barrier %q in both %s and %s", id, other, rel)
			}
			seen[id] = rel
		}
	}
}

func TestCompanionHasRole(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	tests := []struct {
		name     string
		activate string
		want     bool
	}{
		{"no companion", "", false},
		{"dog", world.DogCompanionID, false},
		{"goat", "goat_0", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := world.NewSession()
			seedHomedGoat(t, session)
			if tt.activate != "" && !session.ActivateAnimal(tt.activate, string(world.LocationHub)) {
				t.Fatalf("ActivateAnimal %s = false", tt.activate)
			}
			runtime := newAnimalRuntime(ctx, session, IsoConfig)
			if got := runtime.companionHasRole(animals.RoleBarrierBreaker); got != tt.want {
				t.Errorf("companionHasRole = %v; want %v", got, tt.want)
			}
		})
	}
}
