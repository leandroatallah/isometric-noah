package gameisometricphase

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	gameark "github.com/boilerplate/ebiten-template/internal/game/ark"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

// completeDogTutorialForTest seeds the session state produced by capturing,
// activating, and returning the tutorial dog to the farm.
func completeDogTutorialForTest(t *testing.T, session *world.Session) {
	t.Helper()
	if session == nil {
		t.Fatal("completeDogTutorialForTest: nil session")
	}
	if !session.DogTutorialComplete() {
		session.SetCurrentLocation(world.LocationForest)
		if _, ok := session.AnimalRecord(world.DogCompanionID); !ok {
			if !session.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationForest)) {
				t.Fatal("CaptureAnimal dog_0 = false")
			}
		}
		if !session.AnimalActivated(world.DogCompanionID) {
			if !session.ActivateAnimal(world.DogCompanionID, string(world.LocationForest)) {
				t.Fatal("ActivateAnimal dog_0 = false")
			}
		}
		if !session.AnimalHomed(world.DogCompanionID) {
			session.HomeAtFarm()
		}
	}
	session.SetCurrentLocation(world.LocationForest)
}

func TestForestCowHiddenUntilDogTutorialComplete(t *testing.T) {
	tests := []struct {
		name      string
		seed      func(t *testing.T, s *world.Session)
		wantCow   int
		wantWildD int
	}{
		{
			name:      "fresh session",
			seed:      func(*testing.T, *world.Session) {},
			wantCow:   0,
			wantWildD: 1,
		},
		{
			name: "dog captured only",
			seed: func(t *testing.T, s *world.Session) {
				t.Helper()
				s.SetCurrentLocation(world.LocationForest)
				if !s.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationForest)) {
					t.Fatal("CaptureAnimal dog_0 = false")
				}
			},
			wantCow:   0,
			wantWildD: 1,
		},
		{
			name: "dog activated not homed",
			seed: func(t *testing.T, s *world.Session) {
				t.Helper()
				s.SetCurrentLocation(world.LocationForest)
				if !s.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationForest)) {
					t.Fatal("CaptureAnimal dog_0 = false")
				}
				if !s.ActivateAnimal(world.DogCompanionID, string(world.LocationForest)) {
					t.Fatal("ActivateAnimal dog_0 = false")
				}
			},
			wantCow:   0,
			wantWildD: 0,
		},
		{
			name: "dog homed not activated",
			seed: func(t *testing.T, s *world.Session) {
				t.Helper()
				s.SetCurrentLocation(world.LocationForest)
				if !s.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationForest)) {
					t.Fatal("CaptureAnimal dog_0 = false")
				}
				s.HomeAtFarm()
			},
			wantCow:   0,
			wantWildD: 0,
		},
		{
			name: "dog tutorial complete",
			seed: func(t *testing.T, s *world.Session) {
				t.Helper()
				completeDogTutorialForTest(t, s)
			},
			wantCow:   1,
			wantWildD: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _, _ := newSessionTestContext(t)
			cmds := input.PlayerCommands{}
			installCommands(t, &cmds)
			session := world.NewSession()
			tt.seed(t, session)

			scene := newFirstForestScene(t, ctx, session)
			scene.OnStart()

			cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
			if len(cows) != tt.wantCow {
				t.Fatalf("forest wild cows = %d; want %d", len(cows), tt.wantCow)
			}
			if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != tt.wantWildD {
				t.Errorf("forest wild dogs = %d; want %d", got, tt.wantWildD)
			}
			if _, found := ctx.ActorManager.Find(world.CowMountID); found != (tt.wantCow == 1) {
				t.Errorf("ActorManager cow found = %v; want cow visible=%v",
					found, tt.wantCow == 1)
			}
			if tt.wantCow == 0 {
				player := scene.Player()
				if player == nil {
					t.Fatal("scene player is nil")
				}
				placePlayerFoot(player, 7920, 1560)
				if err := scene.Update(); err != nil {
					t.Fatalf("Update at gated cow area: %v", err)
				}
				if tasks := scene.runtime.cowTutorialTasks(); len(tasks) != 0 {
					t.Errorf("gated cow tutorial tasks = %+v; want none", tasks)
				}
				labels := scene.runtime.statusLabels()
				for _, status := range []string{"Calm", "Stressed", "Hostile", "Tame", "Captured"} {
					if hasStatusText(labels, status) {
						t.Errorf("gated cow status labels = %+v; want no %q cow label", labels, status)
					}
				}
				if prompt, ok := scene.runtime.capturePrompt(); ok || prompt != "" {
					t.Errorf("gated cow capture prompt = (%q,%v); want none", prompt, ok)
				}
				if prompt, ok := scene.runtime.callPrompt(); ok || prompt != "" {
					t.Errorf("gated cow call prompt = (%q,%v); want none", prompt, ok)
				}
				if prompt, ok := scene.runtime.companionPrompt(); ok || prompt != "" {
					t.Errorf("gated cow companion prompt = (%q,%v); want none", prompt, ok)
				}
				if hint, ok := scene.runtime.hint(); ok || hint != "" {
					t.Errorf("gated cow hint = (%q,%v); want none", hint, ok)
				}
				return
			}
			cow := cows[0]
			if cow.ID() != world.CowMountID {
				t.Errorf("cow ID = %q; want %q", cow.ID(), world.CowMountID)
			}
			if x, y := cow.GetPositionMin(); x != 7920 || y != 1560 {
				t.Errorf("cow spawn = (%d,%d); want (7920,1560)", x, y)
			}
			if cow.Animal().Lifecycle() != animals.LifecycleWild {
				t.Errorf("cow lifecycle = %q; want wild", cow.Animal().Lifecycle())
			}
			if got := cow.Animal().StatusLabel(); got != "Calm" {
				t.Errorf("cow status = %q; want Calm", got)
			}
			if tasks := scene.runtime.tutorialTasks(); len(tasks) != 0 {
				t.Errorf("tutorial tasks after dog complete = %+v; want none", tasks)
			}

			// Re-entering the forest restores the same single cow, no duplicate.
			reentry := newFirstForestScene(t, ctx, session)
			reentry.OnStart()
			if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 1 {
				t.Errorf("re-entry forest cows = %d; want 1", got)
			}
		})
	}
}

// walkIntoFarm moves Noah through the gate between the first forest and the farm.
func walkIntoFarm(t *testing.T, scene *Scene) {
	t.Helper()
	placePlayerFoot(scene.Player(), 7936, 2070)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update farm gate crossing: %v", err)
	}
}

func TestMVPAssembledHubForestArkAndFarmFlow(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	session := world.NewSession()
	hub := NewIsometricPhaseSceneWithSession(ctx, session)
	hub.OnStart()
	if got := session.Companion(); got.Kind != world.CompanionNone {
		t.Fatalf("fresh companion = %+v; want none", got)
	}
	if got := len(bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)); got != 0 {
		t.Fatalf("fresh hub farm roster = %d; want 0", got)
	}
	if got := len(bodiesOf[*world.Exit](ctx)); got != 1 {
		t.Fatalf("fresh combined hub exits = %d; want only the deep forest", got)
	}
	if got := len(bodiesOf[*gameark.Site](ctx)); got != 1 {
		t.Fatalf("fresh combined hub ark sites = %d; want 1", got)
	}

	// Complete the Ark requirement, then enter the forest area directly: the
	// combined hub map connects areas by walking rather than by exit objects.
	session.Materials.AddWood(gameark.DefaultWoodRequired)
	session.Materials.AddStone(gameark.DefaultStoneRequired)
	if _, ok := session.ArkProgress().Deposit(session.Materials); !ok {
		t.Fatal("Ark Deposit = false; want complete")
	}

	// First forest visit: dog only, cow gated.
	forest := newFirstForestScene(t, ctx, session)
	forest.OnStart()
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 1 {
		t.Fatalf("fresh forest wild dogs = %d; want 1", got)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Fatalf("fresh forest wild cows = %d; want 0 before dog tutorial", got)
	}
	dog := bodiesOf[*gamenpcs.WildDogNPC](ctx)[0]
	player := forest.Player()
	if player == nil {
		t.Fatal("forest player is nil")
	}
	placePlayerNearDog(player, dog)
	if err := forest.Update(); err != nil {
		t.Fatalf("Update dog approach: %v", err)
	}
	cmds.Interact = true
	placePlayerNearDog(player, dog)
	if err := forest.Update(); err != nil {
		t.Fatalf("Update dog capture: %v", err)
	}
	if !session.AnimalCaptured(world.DogCompanionID) {
		t.Fatal("dog not captured after E")
	}
	cmds.Interact = false
	if err := forest.Update(); err != nil {
		t.Fatalf("Update dog release: %v", err)
	}
	placePlayerNearDog(player, dog)
	cmds.CompanionAction = true
	if err := forest.Update(); err != nil {
		t.Fatalf("Update dog activate: %v", err)
	}
	if !session.AnimalActivated(world.DogCompanionID) {
		t.Fatal("dog not activated after C")
	}
	cmds.CompanionAction = false
	if err := forest.Update(); err != nil {
		t.Fatalf("Update dog activation release: %v", err)
	}
	// The dog joins the farm roster when Noah walks into the farm area; the
	// second forest visit exposes the cow.
	walkIntoFarm(t, forest)
	if !session.DogTutorialComplete() {
		t.Fatal("DogTutorialComplete() false after returning activated dog to farm")
	}
	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != world.DogCompanionID {
		t.Fatalf("hub roster after dog return = %+v; want dog_0", roster)
	}
	forest2 := newFirstForestScene(t, ctx, session)
	forest2.OnStart()
	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 || cows[0].ID() != world.CowMountID {
		t.Fatalf("forest reentry wild cows = %+v; want one cow_0", cows)
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
		t.Errorf("forest reentry wild dogs = %d; want 0 (homed)", got)
	}

	// Capture and mount the cow, then ride it home.
	if !session.CaptureAnimal(world.CowMountID, animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	if !session.ActivateAnimal(world.CowMountID, string(world.LocationForest)) {
		t.Fatal("ActivateAnimal cow_0 = false")
	}
	forest3 := newFirstForestScene(t, ctx, session)
	forest3.OnStart()
	player3 := forest3.Player()
	if !playerMounted(player3) {
		t.Fatal("player not mounted after active cow scene start")
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Errorf("active cow marker still spawned: %d; want 0", got)
	}

	dialogueBeforeHome := dm.ShowMessagesCalls
	walkIntoFarm(t, forest3)
	if dm.ShowMessagesCalls != dialogueBeforeHome+1 {
		t.Errorf("homecoming dialogue calls delta = %d; want 1",
			dm.ShowMessagesCalls-dialogueBeforeHome)
	}
	if len(dm.LastLines) != 2 ||
		dm.LastLines[0] != cowHomecomingDialogueTitle ||
		dm.LastLines[1] != cowHomecomingDialogueBody {
		t.Errorf("homecoming dialogue = %+v; want cow homecoming", dm.LastLines)
	}
	if msg, ok := forest3.runtime.tutorialBanner(); !ok || msg != cowHomecomingBanner {
		t.Errorf("homecoming banner = (%q,%v); want %q", msg, ok, cowHomecomingBanner)
	}
	if session.ActiveAnimalID() != "" || session.Companion().Kind != world.CompanionNone ||
		playerMounted(forest3.Player()) {
		t.Errorf("hub arrival did not clear active/mount: id=%q companion=%+v mounted=%v",
			session.ActiveAnimalID(), session.Companion(), playerMounted(forest3.Player()))
	}
	roster = bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	seen := map[string]int{}
	for _, a := range roster {
		seen[a.ID()]++
	}
	if seen[world.DogCompanionID] != 1 || seen[world.CowMountID] != 1 || len(roster) != 2 {
		t.Fatalf("hub roster after cow homecoming = %+v; want dog_0+cow_0 once each", seen)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Errorf("hub wild cows after homecoming = %d; want 0", got)
	}

	// Repeat hub entry does not repeat feedback or duplicate animals.
	dialogueBeforeReload := dm.ShowMessagesCalls
	hub5 := NewIsometricPhaseSceneWithSession(ctx, session)
	hub5.OnStart()
	if dm.ShowMessagesCalls != dialogueBeforeReload {
		t.Errorf("reload dialogue calls = %d; want unchanged %d",
			dm.ShowMessagesCalls, dialogueBeforeReload)
	}
	if msg, ok := hub5.runtime.tutorialBanner(); ok || msg != "" {
		t.Errorf("reload banner = (%q,%v); want none", msg, ok)
	}
	if got := len(bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)); got != 2 {
		t.Errorf("reload farm roster = %d; want 2", got)
	}

	// Ark site remains construction-only: no animal roster or delivery state.
	if err := pm.SetCurrentPhase(world.PhaseArkSite); err != nil {
		t.Fatalf("SetCurrentPhase(ark_site): %v", err)
	}
	arkScene := NewIsometricPhaseSceneWithSession(ctx, session)
	arkScene.OnStart()
	if got := len(bodiesOf[*gameark.Site](ctx)); got != 1 {
		t.Errorf("ark-site site bodies = %d; want 1", got)
	}
	if got := len(bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)); got != 0 {
		t.Errorf("ark-site farm roster = %d; want 0", got)
	}
}
