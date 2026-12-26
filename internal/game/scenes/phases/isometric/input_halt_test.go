package gameisometricphase

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

func TestDialogueHoldsFoodLandingAndThrowCycle(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseDeepForest); err != nil {
		t.Fatalf("SetCurrentPhase(deep forest): %v", err)
	}
	speaking := true
	ctx.DialogueManager = &mocks.MockDialogueManager{IsSpeakingFunc: func() bool { return speaking }}
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)
	session := world.NewSession()
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	update := func(frames int) {
		t.Helper()
		for range frames {
			if err := scene.Update(); err != nil {
				t.Fatalf("Update: %v", err)
			}
		}
	}

	scene.runtime.scheduleFoodLanding(10, 10)
	before := session.SelectedThrowItem()
	cmds.ThrowItemCycle = true
	update(foodLandingFrames * 2)
	if len(scene.runtime.foodLandings) != 1 || scene.runtime.foodLandings[0].frames != foodLandingFrames {
		t.Errorf("food landings during dialogue = %+v; want full countdown", scene.runtime.foodLandings)
	}
	if got := session.SelectedThrowItem(); got != before {
		t.Errorf("throw item during dialogue = %q; want %q", got, before)
	}

	// The key is still held when dialogue ends: it must not count as a press.
	speaking = false
	update(2)
	if got := session.SelectedThrowItem(); got != before {
		t.Errorf("throw item after held key = %q; want %q", got, before)
	}
	cmds.ThrowItemCycle = false
	update(1)
	cmds.ThrowItemCycle = true
	update(1)
	if got := session.SelectedThrowItem(); got == before {
		t.Error("fresh press after dialogue did not cycle the throw item")
	}
	update(foodLandingFrames)
	if got := len(scene.runtime.foodLandings); got != 0 {
		t.Errorf("food landings after dialogue = %d; want 0", got)
	}
}

func TestCompanionKeyActivatesOnlyTheNearestFarmAnimal(t *testing.T) {
	for _, nearest := range []string{world.DogCompanionID, "horse_0"} {
		t.Run(nearest, func(t *testing.T) {
			ctx, _, pm := newSessionTestContext(t)
			ctx.DialogueManager = &mocks.MockDialogueManager{}
			cmds := input.PlayerCommands{}
			installCommands(t, &cmds)
			session := world.NewSession()
			session.SetCurrentLocation(world.LocationForest)
			uses := map[string]animals.UseKind{
				world.DogCompanionID: animals.UseCompanion,
				"horse_0":            animals.UseMount,
			}
			for id, use := range uses {
				if !session.CaptureAnimal(id, use, string(world.LocationForest)) {
					t.Fatalf("CaptureAnimal(%s) = false", id)
				}
			}
			if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
				t.Fatalf("SetCurrentPhase(hub): %v", err)
			}
			scene := NewIsometricPhaseSceneWithSession(ctx, session)
			scene.OnStart()

			roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
			if len(roster) != 2 {
				t.Fatalf("farm roster = %d; want 2", len(roster))
			}
			target := scene.Player().CollisionPosition()[0]
			for _, animal := range roster {
				offset := 40
				if animal.ID() == nearest {
					offset = 5
				}
				// Align collision centers, since each species has its own body size.
				rect := animal.CollisionPosition()[0]
				x, y := animal.GetPositionMin()
				animal.SetPosition(
					x+(target.Min.X+target.Max.X-rect.Min.X-rect.Max.X)/2+offset,
					y+(target.Min.Y+target.Max.Y-rect.Min.Y-rect.Max.Y)/2,
				)
				animal.RefreshCollisions()
				if !animal.Interaction().InRange(scene.Player()) {
					t.Fatalf("%s is not in range", animal.ID())
				}
			}

			cmds.CompanionAction = true
			for range 3 {
				if err := scene.Update(); err != nil {
					t.Fatalf("Update: %v", err)
				}
			}
			for _, animal := range roster {
				if got, want := animal.Activated(), animal.ID() == nearest; got != want {
					t.Errorf("%s activated = %v; want %v", animal.ID(), got, want)
				}
			}
			if !session.AnimalActive(nearest) {
				t.Errorf("%s is not the active animal", nearest)
			}
		})
	}
}
