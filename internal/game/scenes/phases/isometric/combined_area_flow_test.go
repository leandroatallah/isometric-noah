package gameisometricphase

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

// TestCombinedMapDogHomedAtFarmArea verifies that walking the tutorial dog back
// into the farm camera area clears the active companion, homes the dog on the
// farm roster, unlocks the cow, and leaves the dog at the farm on the next trip.
func TestCombinedMapDogHomedAtFarmArea(t *testing.T) {
	oldCfg := *config.Get()
	config.Set(&config.AppConfig{ScreenWidth: 480, ScreenHeight: 270})
	t.Cleanup(func() { config.Set(&oldCfg) })

	ctx, _, _ := newSessionTestContext(t)
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	if err := scene.Update(); err != nil {
		t.Fatalf("Update initial farm frame: %v", err)
	}
	if got := session.CurrentLocation(); got != world.LocationHub {
		t.Fatalf("fresh combined map location = %q; want hub", got)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Fatalf("fresh combined map wild cows = %d; want 0 before dog tutorial", got)
	}
	dogs := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(dogs) != 1 || dogs[0].ID() != world.DogCompanionID {
		t.Fatalf("fresh combined map wild dogs = %+v; want one dog_0", dogs)
	}
	player := scene.Player()
	if player == nil {
		t.Fatal("combined map player is nil")
	}

	// Walk into the forest area near the dog. The camera-area change updates
	// the session location before capture.
	placePlayerNearDog(player, dogs[0])
	if err := scene.Update(); err != nil {
		t.Fatalf("Update in forest area: %v", err)
	}
	if got := session.CurrentLocation(); got != world.LocationForest {
		t.Fatalf("forest area location = %q; want forest", got)
	}
	cmds.Interact = true
	placePlayerNearDog(player, dogs[0])
	if err := scene.Update(); err != nil {
		t.Fatalf("Update dog capture: %v", err)
	}
	if !session.AnimalCaptured(world.DogCompanionID) {
		t.Fatal("dog not captured after E in forest area")
	}
	if record, _ := session.AnimalRecord(world.DogCompanionID); record.Location != world.LocationForest {
		t.Errorf("captured dog location = %q; want forest", record.Location)
	}
	cmds = input.PlayerCommands{}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update dog capture release: %v", err)
	}

	cmds.CompanionAction = true
	placePlayerNearDog(player, dogs[0])
	if err := scene.Update(); err != nil {
		t.Fatalf("Update dog activation: %v", err)
	}
	if !session.AnimalActive(world.DogCompanionID) {
		t.Fatal("dog not active after C in forest area")
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 1 {
		t.Fatalf("active companion dogs = %d; want 1", got)
	}
	cmds = input.PlayerCommands{}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update dog activation release: %v", err)
	}

	// Approach the farm gate from the forest side, then step through it into
	// the farm area. Arrival homes the dog and leaves it on the farm roster
	// instead of following Noah.
	placePlayerFoot(player, 7936, 2040)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update forest gate approach: %v", err)
	}
	if got := session.CurrentLocation(); got != world.LocationForest {
		t.Fatalf("forest gate approach location = %q; want forest", got)
	}
	if got := scene.CurrentCameraAreaID(); got != "forest" {
		t.Fatalf("forest gate approach camera area = %q; want forest", got)
	}
	placePlayerFoot(player, 7936, 2070)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update farm gate crossing: %v", err)
	}
	if got := session.CurrentLocation(); got != world.LocationHub {
		t.Fatalf("farm gate crossing location = %q; want hub", got)
	}
	if got := scene.CurrentCameraAreaID(); got != "farm" {
		t.Fatalf("farm gate crossing camera area = %q; want farm", got)
	}
	if session.AnimalActive(world.DogCompanionID) || session.ActiveAnimalID() != "" {
		t.Fatalf("dog still active at farm: active=%v id=%q",
			session.AnimalActive(world.DogCompanionID), session.ActiveAnimalID())
	}
	record, ok := session.AnimalRecord(world.DogCompanionID)
	if !ok || !record.Homed || !record.Captured || !record.Activated || record.Location != world.LocationHub {
		t.Fatalf("dog record after farm arrival = %+v ok=%v; want homed/captured/activated at hub", record, ok)
	}
	if !session.DogTutorialComplete() {
		t.Fatal("DogTutorialComplete() = false after returning dog to farm area")
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 0 {
		t.Errorf("companion dogs after farm arrival = %d; want 0", got)
	}
	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != world.DogCompanionID {
		t.Fatalf("farm roster after dog arrival = %+v; want dog_0", roster)
	}
	if x, y := roster[0].GetPositionMin(); x != 8000 || y != 2500 {
		t.Errorf("farm dog position = (%d,%d); want farm_dog (8000,2500)", x, y)
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
		t.Errorf("wild dogs after homing = %d; want 0", got)
	}
	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 || cows[0].ID() != world.CowMountID {
		t.Fatalf("unlocked wild cows = %+v; want one cow_0", cows)
	}
	if cows[0].Animal().Location() != string(world.LocationForest) {
		t.Errorf("unlocked cow location = %q; want forest", cows[0].Animal().Location())
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 0 {
		t.Errorf("tutorial tasks after dog homed = %+v; want empty", tasks)
	}

	// Let the farm gate camera pan settle and verify the newly homed dog is
	// actually visible on screen after arriving through the gate.
	advanceSceneFrames(t, scene, 30)
	requireOnScreen(t, scene, "homed farm dog", roster[0])

	// Leave the dog at the farm and step back through the gate into the
	// forest: the farm roster dog stays home and no companion follows.
	placePlayerFoot(player, 7936, 2040)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update forest gate crossing: %v", err)
	}
	if got := session.CurrentLocation(); got != world.LocationForest {
		t.Fatalf("forest departure location = %q; want forest", got)
	}
	if got := scene.CurrentCameraAreaID(); got != "forest" {
		t.Fatalf("forest gate crossing camera area = %q; want forest", got)
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 0 {
		t.Errorf("companion dogs after leaving dog at farm = %d; want 0", got)
	}
	roster = bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != world.DogCompanionID {
		t.Errorf("farm roster after leaving dog at farm = %+v; want dog_0 retained", roster)
	}
	if !session.AnimalHomed(world.DogCompanionID) {
		t.Error("dog lost homed state after leaving farm without it")
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
		t.Errorf("wild dog respawned after homing = %d; want 0", got)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 1 {
		t.Errorf("wild cows after forest departure = %d; want 1", got)
	}
	if cows[0].Animal().Lifecycle() != animals.LifecycleWild {
		t.Errorf("unlocked cow lifecycle = %q; want wild", cows[0].Animal().Lifecycle())
	}

	// Let the forest gate camera pan settle and verify the unlocked cow is
	// visible on screen from the farm-to-forest gate arrival point.
	advanceSceneFrames(t, scene, 30)
	requireOnScreen(t, scene, "unlocked forest cow", cows[0])
}

func advanceSceneFrames(t *testing.T, scene *Scene, frames int) {
	t.Helper()
	for i := 0; i < frames; i++ {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update frame %d: %v", i, err)
		}
	}
}

type screenPositioned interface {
	ScreenPositionF() (float64, float64)
}

func requireOnScreen(t *testing.T, scene *Scene, name string, actor screenPositioned) {
	t.Helper()
	cam := scene.Camera()
	if cam == nil {
		t.Fatal("scene camera is nil")
	}
	sx, sy := actor.ScreenPositionF()
	x, y := cam.Kamera().ApplyCameraTransformToPoint(sx, sy)
	const margin = 16.0
	w, h := cam.Width(), cam.Height()
	if x < margin || x > w-margin || y < margin || y > h-margin {
		cx, cy := cam.Kamera().Center()
		px, py := 0, 0
		if p, ok := actor.(interface{ GetPositionMin() (int, int) }); ok {
			px, py = p.GetPositionMin()
		}
		t.Errorf(
			"%s screen position = (%.1f,%.1f) outside %.0fx%.0f viewport with %.0fpx margin (camera %.1f,%.1f, actor pos (%d,%d), actor world screen %.1f,%.1f)",
			name, x, y, w, h, margin, cx, cy, px, py, sx, sy,
		)
	}
}
