package gameisometricphase

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gamehud "github.com/boilerplate/ebiten-template/internal/game/ui/hud"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

type overrideFS struct {
	base      fs.FS
	overrides map[string][]byte
}

func (f overrideFS) Open(name string) (fs.File, error) {
	if data, ok := f.overrides[name]; ok {
		return fstest.MapFS{name: &fstest.MapFile{Data: data}}.Open(name)
	}
	return f.base.Open(name)
}

func playerFoot(p isometricphasescene.Player) (int, int) {
	x, y := p.GetPositionMin()
	shape := p.GetShape()
	return x + shape.Width()/2, y + shape.Height()
}

func wildDogFoot(d *gamenpcs.WildDogNPC) (int, int) {
	x, y := d.GetPositionMin()
	shape := d.GetShape()
	return x + shape.Width()/2, y + shape.Height()
}

func companionFoot(d *gamenpcs.DogCompanion) (int, int) {
	x, y := d.GetPositionMin()
	shape := d.GetShape()
	return x + shape.Width()/2, y + shape.Height()
}

func placePlayerFoot(p isometricphasescene.Player, tx, ty int) {
	shape := p.GetShape()
	p.SetPosition(tx-shape.Width()/2, ty-shape.Height())
}

func placePlayerNearDog(p isometricphasescene.Player, d *gamenpcs.WildDogNPC) {
	x, y := wildDogFoot(d)
	placePlayerFoot(p, x, y)
}

func hasStatusText(labels []gamehud.AnimalStatusLabel, text string) bool {
	for _, label := range labels {
		if label.Text == text {
			return true
		}
	}
	return false
}

func installCommands(t *testing.T, cmds *input.PlayerCommands) {
	t.Helper()
	oldReader := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = oldReader })
	input.CommandsReader = func() input.PlayerCommands { return *cmds }
}

func TestForestTutorialDogCaptureActivationAndFollow(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()

	if got := session.Companion(); got.Kind != world.CompanionNone || got.AnimalID != "" {
		t.Fatalf("fresh session companion = %+v; want none", got)
	}
	if got := len(session.CapturedAnimals()); got != 0 {
		t.Fatalf("fresh session captured animals = %d; want 0", got)
	}
	if dogs := bodiesOf[*gamenpcs.DogCompanion](ctx); len(dogs) != 0 {
		t.Fatalf("forest companion dogs = %d; want 0 before activation", len(dogs))
	}
	wildDogs := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(wildDogs) != 1 {
		t.Fatalf("forest wild dogs = %d; want 1", len(wildDogs))
	}
	dog := wildDogs[0]
	if dog.ID() != world.DogCompanionID {
		t.Errorf("wild dog ID = %q; want %q", dog.ID(), world.DogCompanionID)
	}
	if x, y := dog.GetPositionMin(); x != 6400 || y != 704 {
		t.Errorf("wild dog spawn = (%d,%d); want authored (6400,704)", x, y)
	}
	if got := dog.WanderRadius(); got != 96 {
		t.Errorf("wild dog radius = %v; want 96", got)
	}
	if got := dog.Animal().StatusLabel(); got != "Docile" {
		t.Errorf("wild dog status = %q; want Docile", got)
	}
	if got := dog.Animal().Behaviour(); got != animals.BehaviourDocile {
		t.Errorf("wild dog behaviour = %q; want docile", got)
	}
	if got := dog.Animal().Use(); got != animals.UseCompanion {
		t.Errorf("wild dog use = %q; want companion", got)
	}
	if rule := dog.Animal().Rule(); rule == nil || rule.Kind() != "automatic" || !rule.Report().Complete {
		t.Errorf("wild dog rule = %v; want complete automatic rule", rule)
	}
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}

	// E out of range is a no-op.
	dx, dy := wildDogFoot(dog)
	placePlayerFoot(player, dx+400, dy)
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update out-of-range E: %v", err)
	}
	if session.AnimalCaptured(world.DogCompanionID) {
		t.Fatal("out-of-range E captured the dog")
	}
	cmds = input.PlayerCommands{}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release E: %v", err)
	}

	// Approaching shows the Docile status label and capture prompt without capturing.
	placePlayerNearDog(player, dog)
	if prompt, ok := scene.runtime.capturePrompt(); !ok || prompt != "Capture animal" {
		t.Errorf("capturePrompt near = (%q,%v); want (Capture animal,true)", prompt, ok)
	}
	if prompt, ok := scene.runtime.companionPrompt(); ok || prompt != "" {
		t.Errorf("companionPrompt wild = (%q,%v); want empty,false", prompt, ok)
	}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update approach: %v", err)
	}
	labels := scene.runtime.statusLabels()
	if !hasStatusText(labels, "Docile") {
		t.Fatalf("approach status labels = %+v; want dog Docile label", labels)
	}
	if session.AnimalCaptured(world.DogCompanionID) || session.AnimalActive(world.DogCompanionID) {
		t.Fatal("proximity alone captured or activated the dog")
	}

	// Explicit E edge captures through the automatic rule and records session.
	placePlayerNearDog(player, dog)
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update capture E: %v", err)
	}
	if !session.AnimalCaptured(world.DogCompanionID) {
		t.Fatal("E near dog did not record capture in session")
	}
	record, ok := session.AnimalRecord(world.DogCompanionID)
	if !ok || record.Location != world.LocationForest || record.Use != animals.UseCompanion ||
		!record.Captured || record.Active {
		t.Errorf("capture record = %+v ok=%v; want forest companion captured inactive", record, ok)
	}
	if session.AnimalActive(world.DogCompanionID) {
		t.Error("E capture activated the dog; want captured only")
	}
	if got := session.Companion(); got.Kind != world.CompanionNone {
		t.Errorf("companion after capture = %+v; want none until activation", got)
	}
	if got := dog.Animal().StatusLabel(); got != "Captured (Docile)" {
		t.Errorf("dog status after capture = %q; want Captured (Docile)", got)
	}
	if prompt, ok := scene.runtime.capturePrompt(); ok || prompt != "" {
		t.Errorf("capturePrompt after capture = (%q,%v); want empty", prompt, ok)
	}
	if prompt, ok := scene.runtime.companionPrompt(); !ok || prompt != "Activate companion" {
		t.Errorf("companionPrompt after capture = (%q,%v); want Activate companion", prompt, ok)
	}
	labels = scene.runtime.statusLabels()
	if !hasStatusText(labels, "Captured (Docile)") {
		t.Errorf("captured status labels = %+v; want Captured (Docile)", labels)
	}

	// Held E does not capture again; release then C activates once.
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update held E: %v", err)
	}
	cmds = input.PlayerCommands{}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release E: %v", err)
	}

	placePlayerNearDog(player, dog)
	cmds = input.PlayerCommands{CompanionAction: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update activation C: %v", err)
	}
	if !session.AnimalActive(world.DogCompanionID) || session.ActiveAnimalID() != world.DogCompanionID {
		t.Errorf("session active after C = active %v id %q; want true dog_0",
			session.AnimalActive(world.DogCompanionID), session.ActiveAnimalID())
	}
	if got := session.Companion(); got.Kind != world.CompanionDog || got.AnimalID != "" {
		t.Errorf("session companion after C = %+v; want default dog", got)
	}
	if wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx); len(wilds) != 0 {
		t.Errorf("wild map dog after activation = %d; want 0", len(wilds))
	}
	companions := bodiesOf[*gamenpcs.DogCompanion](ctx)
	if len(companions) != 1 {
		t.Fatalf("companion dogs after activation = %d; want 1", len(companions))
	}
	companion := companions[0]
	if companion.ID() != world.DogCompanionID {
		t.Errorf("companion ID = %q; want %q", companion.ID(), world.DogCompanionID)
	}
	if actor, found := ctx.ActorManager.Find(world.DogCompanionID); !found || actor != companion {
		t.Errorf("ActorManager dog = %v found=%v; want spawned companion", actor, found)
	}
	px, py := playerFoot(player)
	cx, cy := companionFoot(companion)
	if dx, dy := px-cx, py-cy; dx*dx+dy*dy > gamenpcs.DogFollowStartRange*gamenpcs.DogFollowStartRange {
		t.Errorf("companion spawn gap from Noah = (%d,%d); want within follow start range", dx, dy)
	}
	if prompt, ok := scene.runtime.capturePrompt(); ok || prompt != "" {
		t.Errorf("capturePrompt after activation = (%q,%v); want empty", prompt, ok)
	}
	if prompt, ok := scene.runtime.companionPrompt(); ok || prompt != "" {
		t.Errorf("companionPrompt after activation = (%q,%v); want empty", prompt, ok)
	}
	for _, entry := range scene.runtime.entries {
		if entry != nil && entry.id == world.DogCompanionID {
			t.Errorf("dog entry still tracked after activation: %+v", entry)
		}
	}

	// Held C and further updates do not spawn duplicates.
	if err := scene.Update(); err != nil {
		t.Fatalf("Update held C: %v", err)
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 1 {
		t.Errorf("companion dogs after held C = %d; want 1", got)
	}

	// Moving Noah away starts the existing follow steering.
	cmds = input.PlayerCommands{}
	startX, startY := companionFoot(companion)
	placePlayerFoot(player, startX+260, startY)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update follow start: %v", err)
	}
	if !companion.Following() {
		t.Error("companion Following() = false after Noah moved away; want true")
	}
	for range 30 {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update follow: %v", err)
		}
	}
	endX, endY := companionFoot(companion)
	if endX == startX && endY == startY {
		t.Error("companion did not move toward Noah after follow started")
	}

	scene.DrawOver(ebiten.NewImage(320, 224))
}

func TestForestTutorialDogPersistenceAndPostActivationReentry(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	// Fresh re-entry before capture restores a fresh wild docile dog.
	first := NewIsometricPhaseSceneWithSession(ctx, session)
	first.OnStart()
	if wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx); len(wilds) != 1 {
		t.Fatalf("first forest wild dogs = %d; want 1", len(wilds))
	}
	second := NewIsometricPhaseSceneWithSession(ctx, session)
	second.OnStart()
	if dogs := bodiesOf[*gamenpcs.DogCompanion](ctx); len(dogs) != 0 {
		t.Fatalf("fresh reentry companion dogs = %d; want 0", len(dogs))
	}
	secondWild := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(secondWild) != 1 || secondWild[0].ID() != world.DogCompanionID {
		t.Fatalf("fresh reentry wild dogs = %+v; want one dog_0", secondWild)
	}
	if got := secondWild[0].Animal().Lifecycle(); got != animals.LifecycleWild {
		t.Errorf("fresh reentry lifecycle = %q; want wild", got)
	}
	if got := secondWild[0].Animal().StatusLabel(); got != "Docile" {
		t.Errorf("fresh reentry status = %q; want Docile", got)
	}
	if x, y := secondWild[0].GetPositionMin(); x != 6400 || y != 704 {
		t.Errorf("fresh reentry dog position = (%d,%d); want map spot (6400,704)", x, y)
	}

	// Captured-but-unactivated re-entry restores the captured dog at the map spot.
	session.SetCurrentLocation(world.LocationForest)
	if !session.CaptureAnimal(world.DogCompanionID, animals.UseCompanion, string(world.LocationForest)) {
		t.Fatal("setup session capture dog_0 failed")
	}
	third := NewIsometricPhaseSceneWithSession(ctx, session)
	third.OnStart()
	if dogs := bodiesOf[*gamenpcs.DogCompanion](ctx); len(dogs) != 0 {
		t.Fatalf("captured reentry companion dogs = %d; want 0 before activation", len(dogs))
	}
	wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(wilds) != 1 {
		t.Fatalf("captured reentry wild dogs = %d; want 1 restored map dog", len(wilds))
	}
	restored := wilds[0]
	if restored.ID() != world.DogCompanionID {
		t.Errorf("restored dog ID = %q; want %q", restored.ID(), world.DogCompanionID)
	}
	if got := restored.Animal().Lifecycle(); got != animals.LifecycleCaptured {
		t.Errorf("restored lifecycle = %q; want captured", got)
	}
	if got := restored.Animal().StatusLabel(); got != "Captured (Docile)" {
		t.Errorf("restored status = %q; want Captured (Docile)", got)
	}
	if x, y := restored.GetPositionMin(); x != 6400 || y != 704 {
		t.Errorf("restored dog position = (%d,%d); want map spot (6400,704)", x, y)
	}
	if got := session.Companion(); got.Kind != world.CompanionNone {
		t.Errorf("captured unactivated companion = %+v; want none", got)
	}

	// Activate the restored captured dog from the map.
	player := third.Player()
	if player == nil {
		t.Fatal("third scene player is nil")
	}
	placePlayerNearDog(player, restored)
	cmds = input.PlayerCommands{CompanionAction: true}
	if err := third.Update(); err != nil {
		t.Fatalf("Update activate restored dog: %v", err)
	}
	if !session.AnimalActive(world.DogCompanionID) || session.Companion().Kind != world.CompanionDog {
		t.Fatalf("activation after reentry failed: active=%v companion=%+v",
			session.AnimalActive(world.DogCompanionID), session.Companion())
	}
	cmds = input.PlayerCommands{}

	// After activation the wild marker is suppressed and the active companion
	// follows outside the hub. Returning to the hub clears active and puts the
	// dog on the farm roster.
	locations := []struct {
		phase     int
		loc       world.Location
		roster    int
		companion int
	}{
		{phase: world.PhaseForest, loc: world.LocationForest, companion: 1},
		{phase: world.PhaseArkSite, loc: world.LocationArkSite, companion: 1},
		{phase: world.PhaseHub, loc: world.LocationHub, roster: 1},
	}
	for _, tc := range locations {
		if err := pm.SetCurrentPhase(tc.phase); err != nil {
			t.Fatalf("SetCurrentPhase(%d): %v", tc.phase, err)
		}
		locationScene := NewIsometricPhaseSceneWithSession(ctx, session)
		locationScene.OnStart()
		if got := session.CurrentLocation(); got != tc.loc {
			t.Errorf("location %v session location = %q; want %q", tc.phase, got, tc.loc)
		}
		if got := bodiesOf[*gamenpcs.WildDogNPC](ctx); len(got) != 0 {
			t.Errorf("location %v wild map dogs = %d; want 0 after activation", tc.loc, len(got))
		}
		companions := bodiesOf[*gamenpcs.DogCompanion](ctx)
		if len(companions) != tc.companion {
			t.Fatalf("location %v companion dogs = %d; want %d", tc.loc, len(companions), tc.companion)
		}
		roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
		if len(roster) != tc.roster {
			t.Fatalf("location %v farm roster = %d; want %d", tc.loc, len(roster), tc.roster)
		}
		if tc.loc == world.LocationHub {
			if roster[0].ID() != world.DogCompanionID {
				t.Errorf("hub roster ID = %q; want %q", roster[0].ID(), world.DogCompanionID)
			}
			if !session.AnimalHomed(world.DogCompanionID) ||
				session.AnimalActive(world.DogCompanionID) {
				t.Errorf("hub dog homed=%v active=%v; want true/false",
					session.AnimalHomed(world.DogCompanionID),
					session.AnimalActive(world.DogCompanionID))
			}
			if actor, found := ctx.ActorManager.Find(world.DogCompanionID); !found || actor != roster[0] {
				t.Errorf("location %v ActorManager dog = %v found=%v; want farm roster", tc.loc, actor, found)
			}
			locationScene.DrawOver(ebiten.NewImage(320, 224))
			continue
		}
		if companions[0].ID() != world.DogCompanionID {
			t.Errorf("location %v companion ID = %q; want %q", tc.loc, companions[0].ID(), world.DogCompanionID)
		}
		if actor, found := ctx.ActorManager.Find(world.DogCompanionID); !found || actor != companions[0] {
			t.Errorf("location %v ActorManager dog = %v found=%v; want companion", tc.loc, actor, found)
		}
		if player := locationScene.Player(); player != nil {
			px, py := playerFoot(player)
			cx, cy := companionFoot(companions[0])
			if dx, dy := px-cx, py-cy; dx*dx+dy*dy > gamenpcs.DogFollowStartRange*gamenpcs.DogFollowStartRange {
				t.Errorf("location %v companion gap from Noah = (%d,%d); want near spawn", tc.loc, dx, dy)
			}
		}
		locationScene.DrawOver(ebiten.NewImage(320, 224))
	}
}

func TestForestTutorialDogHeldKeysAndWildActivationNoOp(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	session := world.NewSession()
	cmds := input.PlayerCommands{Interact: true, CompanionAction: true}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(wilds) != 1 {
		t.Fatalf("forest wild dogs = %d; want 1", len(wilds))
	}
	dog := wilds[0]
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}
	placePlayerNearDog(player, dog)

	// Keys already held at scene start do not trigger capture or activation.
	if err := scene.Update(); err != nil {
		t.Fatalf("Update held at start: %v", err)
	}
	if session.AnimalCaptured(world.DogCompanionID) || session.AnimalActive(world.DogCompanionID) {
		t.Fatal("keys held at scene start captured/activated the dog")
	}

	// Release, then companion-action on a wild dog is a no-op.
	cmds = input.PlayerCommands{}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release: %v", err)
	}
	cmds = input.PlayerCommands{CompanionAction: true}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update wild C: %v", err)
	}
	if session.AnimalActive(world.DogCompanionID) || session.Companion().Kind != world.CompanionNone {
		t.Fatal("companion action on wild dog activated it")
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 1 {
		t.Fatalf("wild dog after wild C = %d; want 1", got)
	}

	// Capture with E, release, then C activates; holding C cannot reactivate.
	cmds = input.PlayerCommands{}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release C: %v", err)
	}
	cmds = input.PlayerCommands{Interact: true}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update capture E: %v", err)
	}
	if !session.AnimalCaptured(world.DogCompanionID) {
		t.Fatal("E did not capture wild dog")
	}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update held E: %v", err)
	}
	cmds = input.PlayerCommands{}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release E: %v", err)
	}
	cmds = input.PlayerCommands{CompanionAction: true}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update activation C: %v", err)
	}
	if !session.AnimalActive(world.DogCompanionID) || session.Companion().Kind != world.CompanionDog {
		t.Fatal("C did not activate the captured dog")
	}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update held activation C: %v", err)
	}
	if got := len(bodiesOf[*gamenpcs.DogCompanion](ctx)); got != 1 {
		t.Errorf("companion dogs after held C = %d; want 1", got)
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
		t.Errorf("wild dogs after activation = %d; want 0", got)
	}
}

func TestForestTutorialDogMalformedAndMissingMarkerSkipsSafely(t *testing.T) {
	root := repoRoot()
	raw, err := os.ReadFile(filepath.Join(root, forestTilemapPath))
	if err != nil {
		t.Fatalf("read forest map: %v", err)
	}
	malformed := strings.Replace(string(raw), `"value":"automatic"`, `"value":"puzzle"`, 1)
	if malformed == string(raw) {
		t.Fatal("could not mutate taming_rule in forest map fixture")
	}
	missing := strings.Replace(string(raw), `"name":"Animals"`, `"name":"AnimalsRemoved"`, 1)
	if missing == string(raw) {
		t.Fatal("could not remove Animals layer in forest map fixture")
	}

	tests := []struct {
		name string
		data []byte
	}{
		{name: "malformed animal properties", data: []byte(malformed)},
		{name: "missing dog marker", data: []byte(missing)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _, pm := newSessionTestContext(t)
			ctx.Assets = overrideFS{
				base:      os.DirFS(root),
				overrides: map[string][]byte{forestTilemapPath: tt.data},
			}
			if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
				t.Fatalf("SetCurrentPhase(forest): %v", err)
			}
			session := world.NewSession()
			scene := NewIsometricPhaseSceneWithSession(ctx, session)
			scene.OnStart()
			if scene.Player() == nil {
				t.Fatal("forest scene failed to start player with skipped marker")
			}
			if wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx); len(wilds) != 0 {
				t.Errorf("wild dogs = %d; want 0 when marker skipped", len(wilds))
			}
			if dogs := bodiesOf[*gamenpcs.DogCompanion](ctx); len(dogs) != 0 {
				t.Errorf("companion dogs = %d; want 0 for fresh session", len(dogs))
			}
			if exits := bodiesOf[*world.Exit](ctx); len(exits) == 0 {
				t.Error("forest return exit missing after skipped marker")
			}
		})
	}
}

func TestForestDogDialogueFeedbackAndTutorialTasks(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(wilds) != 1 {
		t.Fatalf("forest wild dogs = %d; want 1", len(wilds))
	}
	dog := wilds[0]
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 4 {
		t.Fatalf("initial tutorial tasks = %+v; want 4", tasks)
	}
	if msg, ok := scene.runtime.tutorialBanner(); ok || msg != "" {
		t.Errorf("initial banner = (%q,%v); want none", msg, ok)
	}

	// Entering the approach area shows the capture tutorial once.
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update approach: %v", err)
	}
	if dm.ShowMessagesCalls != 1 {
		t.Fatalf("ShowMessagesCalls after approach = %d; want 1", dm.ShowMessagesCalls)
	}
	if len(dm.LastLines) != 2 || !strings.Contains(strings.Join(dm.LastLines, " "), "E") {
		t.Errorf("approach dialogue lines = %+v; want E capture instruction", dm.LastLines)
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 4 || !tasks[0].Done || tasks[1].Done || tasks[2].Done || tasks[3].Done {
		t.Errorf("tasks after approach = %+v; want approach done only", tasks)
	}

	// Capture shows feedback, reward banner, and the C companion dialogue.
	placePlayerNearDog(player, dog)
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update capture: %v", err)
	}
	if dm.ShowMessagesCalls != 2 {
		t.Fatalf("ShowMessagesCalls after capture = %d; want 2", dm.ShowMessagesCalls)
	}
	if len(dm.LastLines) != 2 || !strings.Contains(strings.Join(dm.LastLines, " "), "C") {
		t.Errorf("capture dialogue lines = %+v; want C companion instruction", dm.LastLines)
	}
	if msg, ok := scene.runtime.tutorialBanner(); !ok || msg != tutorialCaptureFeedback {
		t.Errorf("capture banner = (%q,%v); want %q", msg, ok, tutorialCaptureFeedback)
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 4 || !tasks[0].Done || !tasks[1].Done || tasks[2].Done || tasks[3].Done {
		t.Errorf("tasks after capture = %+v; want first two done", tasks)
	}

	// Release E, then C activates and clears the mission list.
	cmds = input.PlayerCommands{}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update release: %v", err)
	}
	cmds = input.PlayerCommands{CompanionAction: true}
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update activation: %v", err)
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 4 || !tasks[0].Done || !tasks[1].Done || !tasks[2].Done || tasks[3].Done {
		t.Errorf("tasks after activation = %+v; want return home pending", tasks)
	}
	if msg, ok := scene.runtime.tutorialBanner(); !ok || msg != tutorialActivateFeedback {
		t.Errorf("activation banner = (%q,%v); want %q", msg, ok, tutorialActivateFeedback)
	}

	// Feedback banner expires after its hold frames.
	for range tutorialFeedbackFrames {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update feedback decay: %v", err)
		}
	}
	if msg, ok := scene.runtime.tutorialBanner(); ok || msg != "" {
		t.Errorf("expired banner = (%q,%v); want none", msg, ok)
	}

	// Returning to the farm hub transfers the active dog and completes the list.
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}
	cmds = input.PlayerCommands{}
	hubScene := NewIsometricPhaseSceneWithSession(ctx, session)
	hubScene.OnStart()
	if tasks := hubScene.runtime.tutorialTasks(); len(tasks) != 0 {
		t.Errorf("tasks after returning home = %+v; want empty", tasks)
	}
	record, ok := session.AnimalRecord(world.DogCompanionID)
	if !ok || record.Location != world.LocationHub {
		t.Errorf("dog record after returning home = %+v ok=%v; want hub", record, ok)
	}
	if companions := bodiesOf[*gamenpcs.DogCompanion](ctx); len(companions) != 0 {
		t.Errorf("hub companion dogs after return = %d; want 0 (active cleared)", len(companions))
	}
	roster := bodiesOf[*gamenpcs.FarmAnimalNPC](ctx)
	if len(roster) != 1 || roster[0].ID() != world.DogCompanionID {
		t.Errorf("hub farm roster after return = %+v; want one dog_0", roster)
	}
}

func TestForestDialogueFreezesMovementAndResumes(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	speaking := false
	dm := &mocks.MockDialogueManager{
		IsSpeakingFunc: func() bool { return speaking },
	}
	ctx.DialogueManager = dm
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}
	wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(wilds) != 1 {
		t.Fatalf("forest wild dogs = %d; want 1", len(wilds))
	}
	dx, dy := wildDogFoot(wilds[0])
	placePlayerFoot(player, dx-400, dy)

	// Dialogue active: movement input must not move the player.
	speaking = true
	cmds = input.PlayerCommands{Left: true}
	startX, startY := player.GetPositionMin()
	for range 10 {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update frozen: %v", err)
		}
	}
	if x, y := player.GetPositionMin(); x != startX || y != startY {
		t.Fatalf("player moved while dialogue active: (%d,%d) -> (%d,%d)", startX, startY, x, y)
	}

	// Dialogue closed: movement resumes.
	speaking = false
	for range 20 {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update resumed: %v", err)
		}
	}
	if x, y := player.GetPositionMin(); x == startX && y == startY {
		t.Fatal("player did not move after dialogue closed")
	}
}

func TestForestDogStatusLabelShowsOnlyOnScreen(t *testing.T) {
	oldCfg := *config.Get()
	config.Set(&config.AppConfig{ScreenWidth: 320, ScreenHeight: 224})
	t.Cleanup(func() { config.Set(&oldCfg) })

	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	session := world.NewSession()
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)
	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()
	wilds := bodiesOf[*gamenpcs.WildDogNPC](ctx)
	if len(wilds) != 1 {
		t.Fatalf("forest wild dogs = %d; want 1", len(wilds))
	}
	dog := wilds[0]
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}

	// Far from the dog: camera follows the player, so the dog label is off screen.
	dx, dy := wildDogFoot(dog)
	placePlayerFoot(player, dx+2400, dy)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update far: %v", err)
	}
	if labels := scene.runtime.statusLabels(); len(labels) != 0 {
		t.Errorf("far status labels = %+v; want off-screen label hidden", labels)
	}

	// Near the dog: camera views the dog and the label becomes visible.
	placePlayerNearDog(player, dog)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update near: %v", err)
	}
	labels := scene.runtime.statusLabels()
	if len(labels) != 1 || labels[0].Text != "Docile" {
		t.Errorf("near status labels = %+v; want one Docile", labels)
	}
	if screenPointVisible(-100, -100, 320, 224) || !screenPointVisible(10, 10, 320, 224) {
		t.Error("screenPointVisible bounds check failed")
	}
	if !screenPointVisible(-1000, -1000, 0, 0) {
		t.Error("screenPointVisible with zero viewport must show labels")
	}
}

func TestAnimalRuntimeNilSafety(t *testing.T) {
	var runtime *animalRuntime
	if prompt, ok := runtime.capturePrompt(); ok || prompt != "" {
		t.Errorf("nil runtime capturePrompt = (%q,%v); want empty", prompt, ok)
	}
	if prompt, ok := runtime.companionPrompt(); ok || prompt != "" {
		t.Errorf("nil runtime companionPrompt = (%q,%v); want empty", prompt, ok)
	}
	if labels := runtime.statusLabels(); len(labels) != 0 {
		t.Errorf("nil runtime statusLabels = %+v; want nil", labels)
	}
	runtime.initAnimals(nil, nil)
	runtime.activate(nil, nil, nil)
}
