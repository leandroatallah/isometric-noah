package gameisometricphase

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

func placePlayerOnFarmAnimal(p isometricphasescene.Player, a *gamenpcs.FarmAnimalNPC) {
	if p == nil || a == nil {
		return
	}
	x, y := a.GetPositionMin()
	p.SetPosition(x, y)
}

func placePlayerOnExit(p isometricphasescene.Player, exit *world.Exit) {
	if p == nil || exit == nil {
		return
	}
	pos := exit.Position()
	shape := p.GetShape()
	p.SetPosition(
		pos.Min.X+pos.Dx()/2-shape.Width()/2,
		pos.Min.Y+pos.Dy()/2-shape.Height(),
	)
}

func playerMounted(p isometricphasescene.Player) bool {
	if p == nil {
		return false
	}
	mounter, ok := p.(interface{ Mounted() bool })
	return ok && mounter.Mounted()
}

func TestForestHubExitRequiresRidingCapturedCow(t *testing.T) {
	ctx, navigator, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	session := world.NewSession()
	completeDogTutorialForTest(t, session)
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	findHubExit := func(t *testing.T) *world.Exit {
		t.Helper()
		for _, exit := range bodiesOf[*world.Exit](ctx) {
			if exit.TargetLocation() == world.LocationHub {
				return exit
			}
		}
		t.Fatal("forest scene has no exit to hub")
		return nil
	}

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	hubExit := findHubExit(t)
	if hubExit.Locked() {
		t.Fatal("fresh forest hub exit locked; want open before cow capture")
	}
	if got := hubExit.InteractionPrompt(); got != "Return to Hub" {
		t.Errorf("fresh forest hub prompt = %q; want Return to Hub", got)
	}

	// Capturing the cow without mounting locks the farm exit.
	if !session.CaptureAnimal(world.CowMountID, animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	scene = NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	hubExit = findHubExit(t)
	if !hubExit.Locked() {
		t.Fatal("forest hub exit unlocked with captured unmounted cow; want locked")
	}
	if got := hubExit.InteractionPrompt(); got != "Ride the cow home" {
		t.Errorf("locked cow return prompt = %q; want Ride the cow home", got)
	}
	player := scene.Player()
	if player == nil {
		t.Fatal("forest player is nil")
	}
	placePlayerOnExit(player, hubExit)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update before locked exit press: %v", err)
	}
	cmds.Interact = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update locked exit press: %v", err)
	}
	if navigator.calls != 0 {
		t.Fatalf("NavigateTo calls on locked cow exit = %d; want 0", navigator.calls)
	}
	if !session.AnimalCaptured(world.CowMountID) {
		t.Fatal("blocked exit press reset cow capture; want capture retained until mounted return")
	}
	cmds.Interact = false
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release locked exit press: %v", err)
	}

	// Mount the captured cow at the map marker, then the exit unlocks.
	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 || cows[0].ID() != world.CowMountID {
		t.Fatalf("restored forest cows = %+v; want one cow_0", cows)
	}
	cow := cows[0]
	if cow.Animal().Lifecycle() != animals.LifecycleCaptured {
		t.Fatalf("cow lifecycle = %q; want captured", cow.Animal().Lifecycle())
	}
	placePlayerTouchingCow(player, cow)
	cmds.CompanionAction = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update mount cow: %v", err)
	}
	if !session.AnimalActive(world.CowMountID) || !playerMounted(player) {
		t.Fatalf("cow not mounted: active=%v mounted=%v",
			session.AnimalActive(world.CowMountID), playerMounted(player))
	}
	if hubExit.Locked() {
		t.Fatal("forest hub exit locked while riding cow; want unlocked")
	}
	if got := hubExit.InteractionPrompt(); got != "Return to Hub" {
		t.Errorf("unlocked cow return prompt = %q; want Return to Hub", got)
	}
	cmds.CompanionAction = false
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release mount key: %v", err)
	}

	placePlayerOnExit(player, hubExit)
	cmds.Interact = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update mounted exit press: %v", err)
	}
	if navigator.calls != 1 {
		t.Fatalf("NavigateTo calls after mounted exit = %d; want 1", navigator.calls)
	}
	if got := session.CurrentLocation(); got != world.LocationHub {
		t.Errorf("session location after mounted route = %q; want hub", got)
	}
	if got := session.PendingSpawn(); got != "hub_from_forest" {
		t.Errorf("pending spawn after mounted route = %q; want hub_from_forest", got)
	}
}

func TestHubEntryAloneResetsUnmountedCowCaptureWithoutHomecoming(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	session := world.NewSession()
	session.SetCurrentLocation(world.LocationForest)
	if !session.CaptureAnimal(world.CowMountID, animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	if !session.SetAnimalProgress(world.CowMountID, 2) {
		t.Fatal("SetAnimalProgress cow_0 = false")
	}
	if !session.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal dog_0 = false")
	}
	if !session.ActivateAnimal(world.DogCompanionID, string(world.LocationForest)) {
		t.Fatal("ActivateAnimal dog_0 = false")
	}
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	if _, ok := session.AnimalRecord(world.CowMountID); ok || session.AnimalCaptured(world.CowMountID) ||
		session.AnimalHomed(world.CowMountID) {
		t.Fatalf("unmounted cow survived farm entry: captured=%v homed=%v record=%+v",
			session.AnimalCaptured(world.CowMountID), session.AnimalHomed(world.CowMountID),
			mustAnimalRecord(session, world.CowMountID))
	}
	if got := session.AnimalProgress(world.CowMountID); got != 0 {
		t.Errorf("cow progress after lone return = %d; want 0", got)
	}
	if session.CowReturnRequiresMount() {
		t.Error("CowReturnRequiresMount after lone return reset = true; want false")
	}
	if !session.AnimalHomed(world.DogCompanionID) {
		t.Error("dog capture did not home on farm entry")
	}
	if dm.ShowMessagesCalls != 0 {
		t.Errorf("lone return homecoming dialogue calls = %d; want 0", dm.ShowMessagesCalls)
	}
	if msg, ok := scene.runtime.tutorialBanner(); ok || msg != "" {
		t.Errorf("lone return banner = (%q,%v); want none", msg, ok)
	}
	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != world.DogCompanionID {
		t.Fatalf("hub roster after lone cow return = %+v; want only dog_0", roster)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 1 {
		t.Errorf("hub wild cows = %d; want 1 (combined map authors the forest cow)", got)
	}

	// The next forest visit has a fresh wild cow with taming progress reset.
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	forest := NewIsometricPhaseSceneWithSession(ctx, session)
	forest.OnStart()
	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 || cows[0].ID() != world.CowMountID {
		t.Fatalf("forest cows after reset = %+v; want one wild cow_0", cows)
	}
	if got := cows[0].Animal().Lifecycle(); got != animals.LifecycleWild {
		t.Errorf("cow lifecycle after lone return = %q; want wild", got)
	}
	if got := cows[0].Animal().StatusLabel(); got != "Calm" {
		t.Errorf("cow label after lone return = %q; want Calm", got)
	}
	if got := session.AnimalProgress(world.CowMountID); got != 0 {
		t.Errorf("cow progress after forest reload = %d; want 0", got)
	}
}

func mustAnimalRecord(session *world.Session, id string) world.AnimalRecord {
	record, _ := session.AnimalRecord(id)
	return record
}

func TestHubCowHomecomingDialogueBannerAndOneShot(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	session := world.NewSession()
	session.SetCurrentLocation(world.LocationForest)
	if !session.CaptureAnimal("cow_0", animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	if !session.ActivateAnimal("cow_0", string(world.LocationForest)) {
		t.Fatal("ActivateAnimal cow_0 = false")
	}
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	if got := session.CurrentLocation(); got != world.LocationHub {
		t.Errorf("session location = %q; want hub", got)
	}
	record, ok := session.AnimalRecord("cow_0")
	if !ok || !record.Homed || record.Location != world.LocationHub || record.Active || !record.Activated {
		t.Errorf("cow record after homing = %+v ok=%v; want homed/active=false/activated", record, ok)
	}
	if got := session.ActiveAnimalID(); got != "" {
		t.Errorf("active animal after hub entry = %q; want empty", got)
	}
	if got := session.Companion(); got.Kind != world.CompanionNone || got.AnimalID != "" {
		t.Errorf("companion after hub entry = %+v; want none", got)
	}
	if playerMounted(scene.Player()) {
		t.Error("player mounted after hub entry; want active cleared/unmounted")
	}

	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != "cow_0" {
		t.Fatalf("hub farm roster = %+v; want one cow_0", roster)
	}
	cow := roster[0]
	if x, y := cow.GetPositionMin(); x != 8080 || y != 2400 {
		t.Errorf("cow farm position = (%d,%d); want farm_cow (8080,2400)", x, y)
	}
	if got := cow.Animal().Lifecycle(); got != animals.LifecycleCaptured {
		t.Errorf("cow lifecycle = %q; want captured", got)
	}
	if got := cow.Animal().StatusLabel(); got != "At farm" {
		t.Errorf("cow status label = %q; want At farm", got)
	}
	if got := cow.Animal().Use(); got != animals.UseMount {
		t.Errorf("cow use = %q; want mount", got)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Errorf("hub wild cows = %d; want 0 (homed marker suppressed)", got)
	}
	if got := len(bodiesOf[*gamenpcs.CowNPC](ctx)); got != 0 {
		t.Errorf("hub decorative cows = %d; want 0", got)
	}
	if actor, found := ctx.ActorManager.Find("cow_0"); !found || actor != cow {
		t.Errorf("ActorManager cow = %v found=%v; want farm roster actor", actor, found)
	}
	placePlayerOnFarmAnimal(scene.Player(), cow)
	if prompt, ok := scene.runtime.companionPrompt(); !ok || prompt != "Ride mount" {
		t.Errorf("companionPrompt near farm cow = (%q,%v); want Ride mount,true", prompt, ok)
	}

	if dm.ShowMessagesCalls != 1 {
		t.Fatalf("homecoming ShowMessagesCalls = %d; want 1", dm.ShowMessagesCalls)
	}
	if len(dm.LastLines) != 2 ||
		dm.LastLines[0] != cowHomecomingDialogueTitle ||
		dm.LastLines[1] != cowHomecomingDialogueBody {
		t.Errorf("homecoming dialogue = %+v; want %q/%q",
			dm.LastLines, cowHomecomingDialogueTitle, cowHomecomingDialogueBody)
	}
	if msg, ok := scene.runtime.tutorialBanner(); !ok || msg != cowHomecomingBanner {
		t.Errorf("homecoming banner = (%q,%v); want %q", msg, ok, cowHomecomingBanner)
	}
	for range tutorialFeedbackFrames - 1 {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update banner decay: %v", err)
		}
	}
	if msg, ok := scene.runtime.tutorialBanner(); !ok || msg != cowHomecomingBanner {
		t.Errorf("banner one frame before expiry = (%q,%v); want still active", msg, ok)
	}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update banner expire: %v", err)
	}
	if msg, ok := scene.runtime.tutorialBanner(); ok || msg != "" {
		t.Errorf("expired banner = (%q,%v); want none", msg, ok)
	}
	scene.DrawOver(ebiten.NewImage(320, 224))

	// A second entry/reload must not repeat dialogue, banner, or duplicate cow.
	dmCalls := dm.ShowMessagesCalls
	second := NewIsometricPhaseSceneWithSession(ctx, session)
	second.OnStart()
	if dm.ShowMessagesCalls != dmCalls {
		t.Errorf("second hub entry ShowMessagesCalls = %d; want unchanged %d",
			dm.ShowMessagesCalls, dmCalls)
	}
	if msg, ok := second.runtime.tutorialBanner(); ok || msg != "" {
		t.Errorf("second hub entry banner = (%q,%v); want none", msg, ok)
	}
	roster = bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != "cow_0" {
		t.Errorf("second hub roster = %+v; want one cow_0", roster)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Errorf("second hub wild cows = %d; want 0", got)
	}
	actor, found := ctx.ActorManager.Find("cow_0")
	if !found || actor != roster[0] {
		t.Errorf("second hub ActorManager cow = %v found=%v; want single roster actor", actor, found)
	}
	second.DrawOver(ebiten.NewImage(320, 224))
}

func TestHubFarmRosterFallbackAndUnknownRecordSkip(t *testing.T) {
	root := repoRoot()
	raw, err := os.ReadFile(filepath.Join(root, hubTilemapPath))
	if err != nil {
		t.Fatalf("read hub map: %v", err)
	}
	missing := strings.Replace(string(raw), `"name":"farm_dog"`, `"name":"farm_dog_removed"`, 1)
	if missing == string(raw) {
		t.Fatal("could not rename farm_dog spawn marker")
	}
	withMissingCow := strings.Replace(missing, `"name":"farm_cow"`, `"name":"farm_cow_removed"`, 1)
	if withMissingCow == missing {
		t.Fatal("could not rename farm_cow spawn marker")
	}

	ctx, _, pm := newSessionTestContext(t)
	ctx.Assets = overrideFS{
		base:      os.DirFS(root),
		overrides: map[string][]byte{hubTilemapPath: []byte(withMissingCow)},
	}
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	session := world.NewSession()
	session.SetCurrentLocation(world.LocationForest)
	if !session.CaptureAnimal("cow_0", animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	if !session.ActivateAnimal("cow_0", string(world.LocationForest)) {
		t.Fatal("ActivateAnimal cow_0 = false")
	}
	if !session.CaptureAnimal("deer_1", animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal deer_1 = false")
	}
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()

	if !session.AnimalHomed("cow_0") || !session.AnimalHomed("deer_1") {
		t.Fatal("HomeAtFarm did not home both captured records")
	}
	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != "cow_0" {
		t.Fatalf("roster with unknown record = %+v; want only cow_0", roster)
	}
	if _, found := ctx.ActorManager.Find("deer_1"); found {
		t.Error("unknown farm record deer_1 was spawned in ActorManager")
	}
	player := scene.Player()
	if player == nil {
		t.Fatal("hub player nil with fallback farm markers")
	}
	baseX, baseY := player.GetPositionMin()
	wantX, wantY := baseX+farmFallbackCowOffsetX, baseY
	if x, y := roster[0].GetPositionMin(); x != wantX || y != wantY {
		t.Errorf("fallback cow position = (%d,%d); want (%d,%d)", x, y, wantX, wantY)
	}
	if dm.ShowMessagesCalls != 1 {
		t.Errorf("homecoming dialogue calls = %d; want 1 with fallback marker", dm.ShowMessagesCalls)
	}
	if msg, ok := scene.runtime.tutorialBanner(); !ok || msg != cowHomecomingBanner {
		t.Errorf("homecoming banner = (%q,%v); want %q", msg, ok, cowHomecomingBanner)
	}
	scene.DrawOver(ebiten.NewImage(320, 224))
}

func TestFarmRosterSelectionReplacementAndForestReload(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	session := world.NewSession()
	session.SetCurrentLocation(world.LocationForest)
	if !session.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal dog_0 = false")
	}
	if !session.CaptureAnimal("cow_0", animals.UseMount, string(world.LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	if !session.ActivateAnimal("cow_0", string(world.LocationForest)) {
		t.Fatal("ActivateAnimal cow_0 = false")
	}
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}

	// Hold C before hub start: the held key must be latched by farm animals.
	cmds.CompanionAction = true
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	player := scene.Player()
	if player == nil {
		t.Fatal("hub player nil")
	}
	if playerMounted(player) {
		t.Error("player mounted on fresh hub arrival; want false")
	}
	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 2 {
		t.Fatalf("hub roster = %d; want dog_0 + cow_0", len(roster))
	}
	byID := map[string]*gamenpcs.FarmAnimalNPC{}
	for _, a := range roster {
		byID[a.ID()] = a
	}
	dog, okDog := byID[world.DogCompanionID]
	cow, okCow := byID["cow_0"]
	if !okDog || !okCow {
		t.Fatalf("hub roster IDs = %+v; want dog_0 and cow_0", byID)
	}
	if x, y := dog.GetPositionMin(); x != 8000 || y != 2500 {
		t.Errorf("dog farm position = (%d,%d); want farm_dog (8000,2500)", x, y)
	}
	if x, y := cow.GetPositionMin(); x != 8080 || y != 2400 {
		t.Errorf("cow farm position = (%d,%d); want farm_cow (8080,2400)", x, y)
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 0 {
		t.Errorf("hub DogCompanion = %d; want 0 (session roster only)", got)
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
		t.Errorf("hub WildDogNPC = %d; want 0", got)
	}
	if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
		t.Errorf("hub WildCowNPC = %d; want 0", got)
	}
	tasks := scene.runtime.tutorialTasks()
	if len(tasks) != 4 || !tasks[0].Done || !tasks[1].Done || tasks[2].Done || !tasks[3].Done {
		t.Fatalf("tutorial tasks after homing unactivated dog = %+v; want activation pending", tasks)
	}

	// Held C near the farm dog does not activate it.
	placePlayerOnFarmAnimal(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update held C near farm dog: %v", err)
	}
	if session.AnimalActive(world.DogCompanionID) {
		t.Fatal("held C activated farm dog; want ignored")
	}
	if got := len(bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)); got != 2 {
		t.Fatalf("roster after held C = %d; want 2", got)
	}

	// Release, then press C: farm dog becomes the single following companion.
	cmds.CompanionAction = false
	if err := scene.Update(); err != nil {
		t.Fatalf("Update C release: %v", err)
	}
	cmds.CompanionAction = true
	placePlayerOnFarmAnimal(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update C activate dog: %v", err)
	}
	if !session.AnimalActive(world.DogCompanionID) || session.Companion().Kind != world.CompanionDog {
		t.Fatalf("dog activation failed: active=%v companion=%+v",
			session.AnimalActive(world.DogCompanionID), session.Companion())
	}
	if record, ok := session.AnimalRecord(world.DogCompanionID); !ok || !record.Homed || !record.Captured || !record.Activated {
		t.Errorf("dog record after activation = %+v ok=%v; want homed/captured/activated", record, ok)
	}
	dogs := bodiesOf[*gamenpcs.DogCompanion](ctx)
	if len(dogs) != 1 {
		t.Fatalf("DogCompanion after dog activation = %d; want 1", len(dogs))
	}
	roster = bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != "cow_0" {
		t.Errorf("roster after selecting dog = %+v; want cow only", roster)
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 0 {
		t.Errorf("tutorial tasks after farm dog activation = %+v; want complete/empty", tasks)
	}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update held C after dog activation: %v", err)
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 1 {
		t.Errorf("DogCompanion after held C = %d; want 1", got)
	}

	// Release, then select cow: dog companion is replaced by a mounted player
	// and the inactive dog returns to the farm roster.
	cmds.CompanionAction = false
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release before cow: %v", err)
	}
	placePlayerOnFarmAnimal(player, roster[0])
	cmds.CompanionAction = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update C activate cow: %v", err)
	}
	if !session.AnimalActive("cow_0") || session.AnimalActive(world.DogCompanionID) {
		t.Fatalf("active after cow selection = cow:%v dog:%v; want true/false",
			session.AnimalActive("cow_0"), session.AnimalActive(world.DogCompanionID))
	}
	if !playerMounted(player) {
		t.Error("player Mounted() = false after selecting farm cow; want true")
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 0 {
		t.Errorf("DogCompanion after selecting cow = %d; want 0", got)
	}
	roster = bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != world.DogCompanionID {
		t.Fatalf("roster after selecting cow = %+v; want dog only", roster)
	}
	if x, y := roster[0].GetPositionMin(); x != 8000 || y != 2500 {
		t.Errorf("restored farm dog position = (%d,%d); want farm_dog (8000,2500)", x, y)
	}
	if record, ok := session.AnimalRecord(world.DogCompanionID); !ok || !record.Homed || !record.Captured || !record.Activated {
		t.Errorf("dog record after replacement = %+v ok=%v; want retained homed/captured/activated", record, ok)
	}
	if actor, found := ctx.ActorManager.Find(world.DogCompanionID); !found || actor != roster[0] {
		t.Errorf("ActorManager dog after cow selection = %v found=%v; want farm roster dog", actor, found)
	}
	if _, found := ctx.ActorManager.Find("cow_0"); found {
		t.Error("active cow still in ActorManager; want removed before mount")
	}

	// Active cow persists across forest and ark swaps; forest cow marker is
	// suppressed because the cow is homed, and no hub roster exists outside hub.
	cmds = input.PlayerCommands{}
	for _, tc := range []struct {
		phase int
		loc   world.Location
	}{
		{phase: world.PhaseForest, loc: world.LocationForest},
		{phase: world.PhaseArkSite, loc: world.LocationArkSite},
	} {
		if err := pm.SetCurrentPhase(tc.phase); err != nil {
			t.Fatalf("SetCurrentPhase(%d): %v", tc.phase, err)
		}
		away := NewIsometricPhaseSceneWithSession(ctx, session)
		away.OnStart()
		if got := session.CurrentLocation(); got != tc.loc {
			t.Errorf("location = %q; want %q", got, tc.loc)
		}
		if !session.AnimalActive("cow_0") || !playerMounted(away.Player()) {
			t.Errorf("location %q lost active cow mount: active=%v mounted=%v",
				tc.loc, session.AnimalActive("cow_0"), playerMounted(away.Player()))
		}
		if got := len(bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)); got != 0 {
			t.Errorf("location %q farm roster = %d; want 0", tc.loc, got)
		}
		if got := len(bodiesOf[*gamenpcs.WildCowNPC](ctx)); got != 0 {
			t.Errorf("location %q wild cow = %d; want 0 after homing", tc.loc, got)
		}
		if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
			t.Errorf("location %q wild dog = %d; want 0 after homing", tc.loc, got)
		}
		if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 0 {
			t.Errorf("location %q DogCompanion = %d; want 0 (cow mounted)", tc.loc, got)
		}
		away.DrawOver(ebiten.NewImage(320, 224))
	}

	// Re-entering hub clears active and shows both owned animals once each,
	// without repeating homing feedback.
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub reentry): %v", err)
	}
	dmCalls := dm.ShowMessagesCalls
	hub2 := NewIsometricPhaseSceneWithSession(ctx, session)
	hub2.OnStart()
	if dm.ShowMessagesCalls != dmCalls {
		t.Errorf("hub reentry dialogue calls = %d; want unchanged %d", dm.ShowMessagesCalls, dmCalls)
	}
	if msg, ok := hub2.runtime.tutorialBanner(); ok || msg != "" {
		t.Errorf("hub reentry banner = (%q,%v); want none", msg, ok)
	}
	if session.AnimalActive("cow_0") || session.AnimalActive(world.DogCompanionID) ||
		session.ActiveAnimalID() != "" || session.Companion().Kind != world.CompanionNone {
		t.Errorf("hub reentry did not clear active: cow=%v dog=%v id=%q companion=%+v",
			session.AnimalActive("cow_0"), session.AnimalActive(world.DogCompanionID),
			session.ActiveAnimalID(), session.Companion())
	}
	if playerMounted(hub2.Player()) {
		t.Error("hub reentry player mounted = true; want false")
	}
	roster = bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 2 {
		t.Fatalf("hub reentry roster = %d; want dog_0 + cow_0", len(roster))
	}
	seen := map[string]int{}
	for _, a := range roster {
		seen[a.ID()]++
	}
	if seen[world.DogCompanionID] != 1 || seen["cow_0"] != 1 {
		t.Errorf("hub reentry roster counts = %v; want dog_0:1 cow_0:1", seen)
	}
	for _, id := range []string{world.DogCompanionID, "cow_0"} {
		actor, found := ctx.ActorManager.Find(id)
		if !found {
			t.Errorf("hub reentry ActorManager missing %q", id)
			continue
		}
		if _, ok := actor.(*gamenpcs.FarmAnimalNPC); !ok {
			t.Errorf("hub reentry ActorManager %q = %T; want FarmAnimalNPC", id, actor)
		}
	}
	hub2.DrawOver(ebiten.NewImage(320, 224))
}
