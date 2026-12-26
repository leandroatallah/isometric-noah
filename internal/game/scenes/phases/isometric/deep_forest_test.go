package gameisometricphase

import (
	"strings"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

// takeExit presses E on the scene's exit to target and starts the next scene.
func takeExit(
	t *testing.T, ctx *app.AppContext, scene *Scene, session *world.Session,
	cmds *input.PlayerCommands, target world.Location,
) *Scene {
	t.Helper()
	for _, exit := range bodiesOf[*world.Exit](ctx) {
		if exit.TargetLocation() != target {
			continue
		}
		if exit.Locked() {
			t.Fatalf("exit to %q is locked", target)
		}
		placePlayerOnExit(scene.Player(), exit)
		cmds.Interact = true
		if err := scene.Update(); err != nil {
			t.Fatalf("Update exit press: %v", err)
		}
		cmds.Interact = false
		if session.PendingSpawn() == "" {
			t.Fatalf("exit to %q did not travel", target)
		}
		next := NewIsometricPhaseSceneWithSession(ctx, session)
		next.OnStart()
		if err := next.Update(); err != nil {
			t.Fatalf("Update after arrival: %v", err)
		}
		if got := session.CurrentLocation(); got != target {
			t.Fatalf("location after travel = %q; want %q", got, target)
		}
		return next
	}
	t.Fatalf("scene has no exit to %q", target)
	return nil
}

func TestDeepForestRoundTripKeepsCompanionOrMount(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		use       animals.UseKind
		companion int
		homed     bool
	}{
		{name: "new goat", id: "goat_0", use: animals.UseCompanion, companion: 1},
		{name: "goat from the farm", id: "goat_0", use: animals.UseCompanion, companion: 1, homed: true},
		{name: "new cow", id: world.CowMountID, use: animals.UseMount},
		{name: "horse from the farm", id: "horse_0", use: animals.UseMount, homed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _, _ := newSessionTestContext(t)
			dm := &mocks.MockDialogueManager{}
			ctx.DialogueManager = dm
			cmds := input.PlayerCommands{}
			installCommands(t, &cmds)
			session := world.NewSession()
			completeDogTutorialForTest(t, session)

			loc := world.LocationForest
			if !session.CaptureAnimal(tt.id, tt.use, string(loc)) {
				t.Fatal("CaptureAnimal = false")
			}
			if tt.homed {
				session.HomeAtFarm()
				loc = world.LocationHub
				session.SetCurrentLocation(loc)
			}
			if !session.ActivateAnimal(tt.id, string(loc)) {
				t.Fatal("ActivateAnimal = false")
			}

			check := func(where string, scene *Scene) {
				t.Helper()
				if session.ActiveAnimalID() != tt.id {
					t.Errorf("%s: active animal = %q; want %q", where, session.ActiveAnimalID(), tt.id)
				}
				if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != tt.companion {
					t.Errorf("%s: companions = %d; want %d", where, got, tt.companion)
				}
				if got := playerMounted(scene.Player()); got != (tt.use == animals.UseMount) {
					t.Errorf("%s: mounted = %v", where, got)
				}
				if session.AnimalHomed(tt.id) != tt.homed {
					t.Errorf("%s: homed = %v; want %v", where, !tt.homed, tt.homed)
				}
			}

			scene := newFirstForestScene(t, ctx, session)
			scene.OnStart()
			check("first forest", scene)
			scene = takeExit(t, ctx, scene, session, &cmds, world.LocationDeepForest)
			check("deep forest", scene)
			scene = takeExit(t, ctx, scene, session, &cmds, world.LocationForest)
			check("return", scene)
			if dm.ShowMessagesCalls != 0 {
				t.Errorf("dialogue before the farm = %q; want none", dm.LastLines)
			}
			if got := len(bodiesOf[*gamenpcs.VillagerNPC](ctx)); got != 0 {
				t.Errorf("villagers in the first forest = %d; want 0", got)
			}

			// The farm fills up when Noah walks in, and only once.
			for range 2 {
				walkIntoFarm(t, scene)
				roster := map[string]int{}
				for _, a := range bodiesOf[*gamenpcs.FarmAnimalNPC](ctx) {
					roster[a.ID()]++
				}
				if len(roster) != 2 || roster[world.DogCompanionID] != 1 || roster[tt.id] != 1 {
					t.Errorf("farm roster = %v; want dog_0 and %s once", roster, tt.id)
				}
				villagers := map[string]int{}
				for _, v := range bodiesOf[*gamenpcs.VillagerNPC](ctx) {
					villagers[v.ID()]++
				}
				if len(villagers) == 0 {
					t.Error("no villagers after walking to the farm")
				}
				for id, n := range villagers {
					if n != 1 || !strings.HasPrefix(id, "villager_hub_") {
						t.Errorf("villager %q count = %d; want one farm villager", id, n)
					}
				}
				placePlayerFoot(scene.Player(), 7936, 2040)
				if err := scene.Update(); err != nil {
					t.Fatalf("Update back to the forest: %v", err)
				}
			}
		})
	}
}

func TestUnriddenCowDoesNotLockTheDeepForestExit(t *testing.T) {
	ctx, _, _ := newSessionTestContext(t)
	ctx.DialogueManager = &mocks.MockDialogueManager{}
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)
	session := world.NewSession()
	completeDogTutorialForTest(t, session)
	if !session.CaptureAnimal(world.CowMountID, animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}

	scene := newFirstForestScene(t, ctx, session)
	scene.OnStart()
	scene = takeExit(t, ctx, scene, session, &cmds, world.LocationDeepForest)
	scene = takeExit(t, ctx, scene, session, &cmds, world.LocationForest)
	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 || cows[0].Animal().Lifecycle() != animals.LifecycleCaptured {
		t.Fatalf("cows after the trip = %+v; want the captured cow waiting", cows)
	}

	// Walking home without riding it still resets the capture.
	walkIntoFarm(t, scene)
	if session.AnimalCaptured(world.CowMountID) {
		t.Error("unridden cow is still captured at the farm; want reset")
	}
}

func TestWolfStateSurvivesLeavingTheDeepForest(t *testing.T) {
	tests := []struct {
		name     string
		captured bool
		steps    int
	}{
		{name: "partly fed", steps: 2},
		{name: "captured", captured: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _, pm := newSessionTestContext(t)
			ctx.DialogueManager = &mocks.MockDialogueManager{}
			cmds := input.PlayerCommands{}
			installCommands(t, &cmds)
			session := world.NewSession()
			if err := pm.SetCurrentPhase(world.PhaseDeepForest); err != nil {
				t.Fatal(err)
			}
			scene := NewIsometricPhaseSceneWithSession(ctx, session)
			scene.OnStart()
			if tt.captured && !session.CaptureAnimal("wolf_0", animals.UseNone, string(world.LocationDeepForest)) {
				t.Fatal("CaptureAnimal wolf_0 = false")
			}
			session.SetAnimalProgress("wolf_0", tt.steps)

			scene = takeExit(t, ctx, scene, session, &cmds, world.LocationForest)
			scene = takeExit(t, ctx, scene, session, &cmds, world.LocationDeepForest)
			wolves := bodiesOf[*gamenpcs.WildWolfNPC](ctx)
			if len(wolves) != 1 {
				t.Fatalf("wolves = %d; want 1", len(wolves))
			}
			wolf := wolves[0].Animal()
			if got := wolf.Lifecycle() == animals.LifecycleCaptured; got != tt.captured {
				t.Fatalf("captured = %v; want %v", got, tt.captured)
			}
			if !tt.captured {
				if got := wolf.Progress().Progress; got != tt.steps {
					t.Errorf("food steps = %d; want %d", got, tt.steps)
				}
				return
			}
			scene = takeExit(t, ctx, scene, session, &cmds, world.LocationForest)
			walkIntoFarm(t, scene)
			if !session.AnimalHomed("wolf_0") {
				t.Error("captured wolf did not go home")
			}
		})
	}
}
