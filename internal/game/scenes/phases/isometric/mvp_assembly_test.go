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
			ctx, _, pm := newSessionTestContext(t)
			if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
				t.Fatalf("SetCurrentPhase(forest): %v", err)
			}
			cmds := input.PlayerCommands{}
			installCommands(t, &cmds)
			session := world.NewSession()
			tt.seed(t, session)

			scene := NewIsometricPhaseSceneWithSession(ctx, session)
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
				placePlayerFoot(player, 3600, 900)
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
			if x, y := cow.GetPositionMin(); x != 3600 || y != 900 {
				t.Errorf("cow spawn = (%d,%d); want (3600,900)", x, y)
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
			reentry := NewIsometricPhaseSceneWithSession(ctx, session)
			reentry.OnStart()
			if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 1 {
				t.Errorf("re-entry forest cows = %d; want 1", got)
			}
		})
	}
}

func TestMVPAssembledHubForestArkAndFarmFlow(t *testing.T) {
	ctx, navigator, pm := newSessionTestContext(t)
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
	findExit := func(target world.Location) *world.Exit {
		t.Helper()
		for _, exit := range bodiesOf[*world.Exit](ctx) {
			if exit.TargetLocation() == target {
				return exit
			}
		}
		t.Fatalf("scene has no exit to %q", target)
		return nil
	}
	forestExit := findExit(world.LocationForest)
	if !forestExit.Locked() || forestExit.InteractionPrompt() != "Complete the Ark first" {
		t.Fatalf("fresh hub forest exit locked=%v prompt=%q; want locked/Complete the Ark first",
			forestExit.Locked(), forestExit.InteractionPrompt())
	}

	// Complete the Ark requirement and verify the forest route opens.
	session.Materials.AddWood(gameark.DefaultWoodRequired)
	session.Materials.AddStone(gameark.DefaultStoneRequired)
	if _, ok := session.ArkProgress().Deposit(session.Materials); !ok {
		t.Fatal("Ark Deposit = false; want complete")
	}
	hub2 := NewIsometricPhaseSceneWithSession(ctx, session)
	hub2.OnStart()
	forestExit = findExit(world.LocationForest)
	if forestExit.Locked() {
		t.Fatal("hub forest exit locked after Ark complete")
	}
	placePlayerOnExit(hub2.Player(), forestExit)
	cmds.Interact = true
	if err := hub2.Update(); err != nil {
		t.Fatalf("Update open forest exit: %v", err)
	}
	if navigator.calls != 1 || pm.CurrentPhase != world.PhaseForest ||
		session.CurrentLocation() != world.LocationForest ||
		session.PendingSpawn() != "from_hub" {
		t.Fatalf("forest route state: calls=%d phase=%d loc=%q spawn=%q",
			navigator.calls, pm.CurrentPhase, session.CurrentLocation(), session.PendingSpawn())
	}
	cmds.Interact = false

	// First forest visit: dog only, cow gated.
	forest := NewIsometricPhaseSceneWithSession(ctx, session)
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
	forestHubExit := findExit(world.LocationHub)
	if forestHubExit.Locked() {
		t.Fatal("forest hub exit locked before any cow capture")
	}
	placePlayerOnExit(player, forestHubExit)
	cmds.Interact = true
	if err := forest.Update(); err != nil {
		t.Fatalf("Update forest hub exit: %v", err)
	}
	if navigator.calls != 2 || pm.CurrentPhase != world.PhaseHub ||
		session.CurrentLocation() != world.LocationHub ||
		session.PendingSpawn() != "hub_from_forest" {
		t.Fatalf("forest return route state: calls=%d phase=%d loc=%q spawn=%q",
			navigator.calls, pm.CurrentPhase, session.CurrentLocation(), session.PendingSpawn())
	}
	cmds.Interact = false

	// Dog joins farm roster; second forest visit exposes the cow.
	hub3 := NewIsometricPhaseSceneWithSession(ctx, session)
	hub3.OnStart()
	if !session.DogTutorialComplete() {
		t.Fatal("DogTutorialComplete() false after returning activated dog to farm")
	}
	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != world.DogCompanionID {
		t.Fatalf("hub roster after dog return = %+v; want dog_0", roster)
	}
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest reentry): %v", err)
	}
	session.SetPendingSpawn("from_hub")
	forest2 := NewIsometricPhaseSceneWithSession(ctx, session)
	forest2.OnStart()
	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 || cows[0].ID() != world.CowMountID {
		t.Fatalf("forest reentry wild cows = %+v; want one cow_0", cows)
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
		t.Errorf("forest reentry wild dogs = %d; want 0 (homed)", got)
	}

	// Capture and mount the cow, then verify the exit unlocks and returns home.
	if !session.CaptureAnimal(world.CowMountID, animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	if !session.ActivateAnimal(world.CowMountID, string(world.LocationForest)) {
		t.Fatal("ActivateAnimal cow_0 = false")
	}
	forest3 := NewIsometricPhaseSceneWithSession(ctx, session)
	forest3.OnStart()
	player3 := forest3.Player()
	if !playerMounted(player3) {
		t.Fatal("player not mounted after active cow scene start")
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Errorf("active cow marker still spawned: %d; want 0", got)
	}
	forestHubExit = findExit(world.LocationHub)
	if forestHubExit.Locked() {
		t.Fatal("forest hub exit locked while mounted on cow")
	}
	placePlayerOnExit(player3, forestHubExit)
	cmds.Interact = true
	if err := forest3.Update(); err != nil {
		t.Fatalf("Update mounted hub exit: %v", err)
	}
	if navigator.calls != 3 || pm.CurrentPhase != world.PhaseHub ||
		session.CurrentLocation() != world.LocationHub ||
		session.PendingSpawn() != "hub_from_forest" {
		t.Fatalf("mounted route state: calls=%d phase=%d loc=%q spawn=%q",
			navigator.calls, pm.CurrentPhase, session.CurrentLocation(), session.PendingSpawn())
	}
	cmds.Interact = false

	dialogueBeforeHome := dm.ShowMessagesCalls
	hub4 := NewIsometricPhaseSceneWithSession(ctx, session)
	hub4.OnStart()
	if dm.ShowMessagesCalls != dialogueBeforeHome+1 {
		t.Errorf("homecoming dialogue calls delta = %d; want 1",
			dm.ShowMessagesCalls-dialogueBeforeHome)
	}
	if len(dm.LastLines) != 2 ||
		dm.LastLines[0] != cowHomecomingDialogueTitle ||
		dm.LastLines[1] != cowHomecomingDialogueBody {
		t.Errorf("homecoming dialogue = %+v; want cow homecoming", dm.LastLines)
	}
	if msg, ok := hub4.runtime.tutorialBanner(); !ok || msg != cowHomecomingBanner {
		t.Errorf("homecoming banner = (%q,%v); want %q", msg, ok, cowHomecomingBanner)
	}
	if session.ActiveAnimalID() != "" || session.Companion().Kind != world.CompanionNone ||
		playerMounted(hub4.Player()) {
		t.Errorf("hub arrival did not clear active/mount: id=%q companion=%+v mounted=%v",
			session.ActiveAnimalID(), session.Companion(), playerMounted(hub4.Player()))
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
