package gameisometricphase

import (
	"bytes"
	"log"
	"slices"
	"strings"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

const (
	cowHomecomingDialogueTitle = "The cow is home!"
	cowHomecomingDialogueBody  = "It will stay on the farm now."
	cowHomecomingBanner        = "Cow joined the farm!"
)

func TestCapturedWolfLivesCalmlyAtTheFarm(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	var logs bytes.Buffer
	oldOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(oldOutput) })

	session := world.NewSession()
	session.SetCurrentLocation(world.LocationForest)
	if !session.CaptureAnimal("wolf_0", animals.UseNone, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal wolf_0 = false")
	}
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()

	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != "wolf_0" {
		t.Fatalf("farm roster = %+v; want only wolf_0", roster)
	}
	if strings.Contains(logs.String(), "skip unknown farm animal") {
		t.Errorf("unexpected log: %s", logs.String())
	}
	wantLines := []string{"The wolf is home!", "It will stay on the farm now."}
	if !slices.Equal(dm.LastLines, wantLines) {
		t.Errorf("homecoming dialogue = %q; want %q", dm.LastLines, wantLines)
	}
	if msg, _ := scene.runtime.tutorialBanner(); msg != "Wolf joined the farm!" {
		t.Errorf("homecoming banner = %q; want wolf banner", msg)
	}

	wolf := roster[0]
	placePlayerOnFarmAnimal(scene.Player(), wolf)
	if prompt, ok := scene.runtime.companionPrompt(); ok {
		t.Errorf("companion prompt near farm wolf = %q; want none", prompt)
	}
	cmds.CompanionAction = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update C near wolf: %v", err)
	}
	cmds.CompanionAction = false
	if session.AnimalActive("wolf_0") || wolf.Activated() || playerMounted(scene.Player()) {
		t.Error("C near the farm wolf activated it; want nothing")
	}

	playerX, playerY := scene.Player().GetPositionMin()
	moved := false
	for range gamenpcs.FarmIdleMaxFrames * 2 {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update farm wolf: %v", err)
		}
		moved = moved || wolf.Moving()
	}
	if !moved {
		t.Error("farm wolf never wandered")
	}
	if x, y := scene.Player().GetPositionMin(); x != playerX || y != playerY {
		t.Errorf("player moved from (%d,%d) to (%d,%d); want no attack", playerX, playerY, x, y)
	}
}

func TestForestWolfSpawnIsNotStuck(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	ctx.DialogueManager = &mocks.MockDialogueManager{}
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	session := world.NewSession()
	if !session.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationHub)) ||
		!session.ActivateAnimal(world.DogCompanionID, string(world.LocationHub)) {
		t.Fatal("could not finish the dog tutorial")
	}
	session.HomeAtFarm()
	session.SetCurrentLocation(world.LocationForest)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	wolves := bodiesOf[*gamenpcs.WildWolfNPC](ctx)
	if len(wolves) != 1 {
		t.Fatalf("forest wolves = %d; want 1", len(wolves))
	}
	wolf := wolves[0]
	x, y := wolf.GetPositionMin()
	scene.Player().SetPosition(x+70, y)
	for range 10 {
		if err := wolf.Update(ctx.Space); err != nil {
			t.Fatalf("wolf Update: %v", err)
		}
	}
	if gotX, _ := wolf.GetPositionMin(); gotX <= x {
		t.Errorf("wolf x = %d; want it to chase from spawn x %d", gotX, x)
	}
}

func TestHomecomingTextNamesTheAnimals(t *testing.T) {
	tests := []struct {
		name       string
		ids        []string
		wantLines  []string
		wantBanner string
	}{
		{name: "nobody"},
		{name: "dog keeps its tutorial feedback", ids: []string{"dog_0"}},
		{name: "unknown animal", ids: []string{"deer_1"}},
		{
			name: "cow", ids: []string{"cow_0"},
			wantLines:  []string{"The cow is home!", "It will stay on the farm now."},
			wantBanner: "Cow joined the farm!",
		},
		{
			name: "horse with dog", ids: []string{"dog_0", "horse_0"},
			wantLines:  []string{"The horse is home!", "It will stay on the farm now."},
			wantBanner: "Horse joined the farm!",
		},
		{
			name: "goat", ids: []string{"goat_0"},
			wantLines:  []string{"The goat is home!", "It will stay on the farm now."},
			wantBanner: "Goat joined the farm!",
		},
		{
			name: "two animals", ids: []string{"goat_0", "wolf_0"},
			wantLines:  []string{"The goat and wolf are home!", "They will stay on the farm now."},
			wantBanner: "Goat and wolf joined the farm!",
		},
		{
			name: "three animals", ids: []string{"goat_0", "horse_0", "wolf_0"},
			wantLines:  []string{"The goat, horse and wolf are home!", "They will stay on the farm now."},
			wantBanner: "Goat, horse and wolf joined the farm!",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _, _ := newSessionTestContext(t)
			dm := &mocks.MockDialogueManager{}
			ctx.DialogueManager = dm
			runtime := newAnimalRuntime(ctx, world.NewSession(), IsoConfig)
			var records []world.AnimalRecord
			for _, id := range tt.ids {
				records = append(records, world.AnimalRecord{ID: id, Captured: true, Homed: true})
			}
			runtime.onFarmHomecoming(records)
			if !slices.Equal(dm.LastLines, tt.wantLines) {
				t.Errorf("dialogue = %q; want %q", dm.LastLines, tt.wantLines)
			}
			if msg, _ := runtime.tutorialBanner(); msg != tt.wantBanner {
				t.Errorf("banner = %q; want %q", msg, tt.wantBanner)
			}
		})
	}
}
