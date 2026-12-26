package gameisometricphase

import (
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

const cowNearDx = 150

func forestCowFoot(c *gamenpcs.WildCowNPC) (int, int) {
	x, y := c.GetPositionMin()
	shape := c.GetShape()
	return x + shape.Width()/2, y + shape.Height()
}

func placePlayerNearCow(p isometricphasescene.Player, c *gamenpcs.WildCowNPC) {
	cx, cy := forestCowFoot(c)
	shape := p.GetShape()
	p.SetPosition(cx+cowNearDx-shape.Width()/2, cy-shape.Height())
}

func placePlayerTouchingCow(p isometricphasescene.Player, c *gamenpcs.WildCowNPC) {
	cx, cy := forestCowFoot(c)
	shape := p.GetShape()
	p.SetPosition(cx-shape.Width()/2, cy-shape.Height())
}

// advanceSceneUntilCowStressed runs the scene with no input until the cow
// finishes retreating/returning and stresses again from the nearby player.
func advanceSceneUntilCowStressed(t *testing.T, scene *Scene, cow *gamenpcs.WildCowNPC) {
	t.Helper()
	for frame := 0; frame < 500; frame++ {
		if err := scene.Update(); err != nil {
			t.Fatalf("Update wait frame %d: %v", frame, err)
		}
		if cow.Animal().Mood() == animals.MoodStressed {
			return
		}
	}
	cx, cy := cow.GetPositionMin()
	px, py := 0, 0
	if p := scene.Player(); p != nil {
		px, py = p.GetPositionMin()
	}
	frozen := false
	if p := scene.Player(); p != nil && p.GetCharacter() != nil {
		frozen = p.GetCharacter().Freeze()
	}
	t.Fatalf("cow did not return and stress within 500 frames (mood %q cow (%d,%d) player (%d,%d) frozen %v)", cow.Animal().Mood(), cx, cy, px, py, frozen)
}

func TestForestCowTutorialCallFailureCapturePersistence(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	dm := &mocks.MockDialogueManager{}
	ctx.DialogueManager = dm
	session := world.NewSession()
	completeDogTutorialForTest(t, session)
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	scene := NewIsometricPhaseSceneWithSession(ctx, session)
	scene.OnStart()

	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 {
		t.Fatalf("forest wild cows = %d; want 1", len(cows))
	}
	cow := cows[0]
	if cow.ID() != "cow_0" {
		t.Errorf("cow ID = %q; want cow_0", cow.ID())
	}
	if x, y := cow.GetPositionMin(); x != 3600 || y != 704 {
		t.Errorf("cow spawn = (%d,%d); want (3600,704)", x, y)
	}
	if x, y := cow.ResetPoint(); x != 3600 || y != 704 {
		t.Errorf("cow reset = (%d,%d); want (3600,704)", x, y)
	}
	a := cow.Animal()
	if a.Behaviour() != animals.BehaviourSkittish || a.Use() != animals.UseMount || a.Name() != "cow" {
		t.Errorf("cow animal = %q/%q/%q; want skittish/mount/cow", a.Behaviour(), a.Use(), a.Name())
	}
	if a.Rule() == nil || a.Rule().Kind() != "call" || a.Rule().Report().Required != 3 {
		t.Errorf("cow rule = %v; want 3-step call rule", a.Rule())
	}
	if got, want := a.StatusLabel(), "Calm"; got != want {
		t.Errorf("initial cow label = %q; want %q", got, want)
	}
	if got := len(bodiesOf[*gamenpcs.WildDogNPC](ctx)); got != 0 {
		t.Fatalf("forest wild dogs = %d; want 0 (dog tutorial complete)", got)
	}
	player := scene.Player()
	if player == nil {
		t.Fatal("scene player is nil")
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 0 {
		t.Fatalf("initial tasks = %+v; want 0 after completed dog tutorial", tasks)
	}

	// Entering awareness shows the cow tutorial once and the call prompt.
	placePlayerNearCow(player, cow)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update cow approach: %v", err)
	}
	if dm.ShowMessagesCalls != 1 {
		t.Fatalf("ShowMessagesCalls after cow approach = %d; want 1", dm.ShowMessagesCalls)
	}
	joined := strings.Join(dm.LastLines, " ")
	if len(dm.LastLines) != 4 || !strings.Contains(joined, "F") || !strings.Contains(joined, "G") || !strings.Contains(joined, "E") {
		t.Errorf("cow dialogue = %+v; want mood, call/shout, and touch-capture instructions", dm.LastLines)
	}
	if strings.Contains(strings.ToLower(joined), "3") {
		t.Errorf("cow dialogue = %+v; must not mention the call count", dm.LastLines)
	}
	if a.Mood() != animals.MoodStressed {
		t.Fatalf("cow mood near = %q; want stressed", a.Mood())
	}
	if !hasStatusText(scene.runtime.statusLabels(), "Stressed") {
		t.Errorf("cow status labels = %+v; want Stressed", scene.runtime.statusLabels())
	}
	if hasStatusText(scene.runtime.statusLabels(), "Stressed · Calm 0/3") {
		t.Error("cow status label must not expose call progress")
	}
	if prompt, ok := scene.runtime.callPrompt(); !ok || prompt != "Call cow" {
		t.Errorf("callPrompt = (%q,%v); want Call cow,true", prompt, ok)
	}
	tasks := scene.runtime.tutorialTasks()
	if len(tasks) != 3 {
		t.Fatalf("tasks after cow approach = %+v; want 3 cow rows", tasks)
	}
	if tasks[0].Label != "Watch the cow's mood" || !tasks[0].Done ||
		tasks[1].Label != "Call the cow [F]" || tasks[1].Done ||
		tasks[2].Label != "Capture the cow [E]" || tasks[2].Done {
		t.Errorf("cow tutorial rows = %+v; want mood done, call, capture pending", tasks)
	}

	// Three calm calls: each call roots Noah briefly, the cow walks away and
	// returns home, then it is stressed and callable again.
	for step := 1; step <= 3; step++ {
		cmds.Call = true
		if err := scene.Update(); err != nil {
			t.Fatalf("Update call %d: %v", step, err)
		}
		if got := a.Progress().Progress; got != step {
			t.Fatalf("progress after call %d = %d; want %d", step, got, step)
		}
		if got := session.AnimalProgress("cow_0"); got != step {
			t.Errorf("session progress after call %d = %d; want %d", step, got, step)
		}
		if a.Mood() != animals.MoodDocile {
			t.Errorf("mood right after call %d = %q; want docile", step, a.Mood())
		}
		if step == 1 {
			cowTasks := scene.runtime.cowTutorialTasks()
			if len(cowTasks) != 3 || cowTasks[1].Label != "Call the cow [F]" || cowTasks[1].Done {
				t.Errorf("cow tasks after first call = %+v; want Call the cow [F] pending", cowTasks)
			}
			if msg := cow.Animal().StatusLabel(); msg != "Calm" {
				t.Errorf("label after first call = %q; want Calm without count", msg)
			}
		}
		cmds.Call = false
		if step < 3 {
			advanceSceneUntilCowStressed(t, scene, cow)
			if x, y := cow.GetPositionMin(); x != 3600 || y != 704 {
				t.Errorf("cow position after return (call %d) = (%d,%d); want reset point", step, x, y)
			}
		}
	}
	if !a.Progress().Complete {
		t.Fatal("cow rule not complete after 3 calls")
	}
	if dm.ShowMessagesCalls != 1 {
		t.Errorf("ShowMessagesCalls after loop = %d; want 1", dm.ShowMessagesCalls)
	}
	if prompt, ok := scene.runtime.callPrompt(); ok || prompt != "" {
		t.Errorf("callPrompt after complete = (%q,%v); want empty,false", prompt, ok)
	}
	if got, want := a.StatusLabel(), "Tame"; got != want {
		t.Errorf("tame cow label = %q; want %q", got, want)
	}

	// A completed tame cow ignores shout.
	placePlayerNearCow(player, cow)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update before tame shout: %v", err)
	}
	cmds.Shout = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update tame shout: %v", err)
	}
	if a.Mood() != animals.MoodDocile || !a.Progress().Complete {
		t.Fatalf("tame shout state = mood %q complete %v; want docile/complete",
			a.Mood(), a.Progress().Complete)
	}
	cmds.Shout = false

	// Capture needs touching the cow; the interaction radius is not enough.
	placePlayerNearCow(player, cow)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update capture range: %v", err)
	}
	if prompt, ok := scene.runtime.capturePrompt(); ok || prompt != "" {
		t.Errorf("capturePrompt at radius = (%q,%v); want empty,false", prompt, ok)
	}
	cmds.Interact = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update capture range E: %v", err)
	}
	if session.AnimalCaptured("cow_0") {
		t.Fatal("E at interaction radius captured the cow; capture needs touch")
	}
	cmds.Interact = false

	// Touching the tame cow shows the prompt and captures on E.
	placePlayerTouchingCow(player, cow)
	if err := scene.Update(); err != nil {
		t.Fatalf("Update capture touch: %v", err)
	}
	if prompt, ok := scene.runtime.capturePrompt(); !ok || prompt != "Capture cow" {
		t.Errorf("capturePrompt touching = (%q,%v); want Capture cow,true", prompt, ok)
	}
	cmds.Interact = true
	if err := scene.Update(); err != nil {
		t.Fatalf("Update capture: %v", err)
	}
	if !session.AnimalCaptured("cow_0") {
		t.Fatal("E touching cow did not record capture")
	}
	record, ok := session.AnimalRecord("cow_0")
	if !ok || record.Location != world.LocationForest || record.Use != animals.UseMount || !record.Captured {
		t.Errorf("cow record = %+v ok=%v; want forest mount captured", record, ok)
	}
	if got, want := a.StatusLabel(), "Captured"; got != want {
		t.Errorf("captured cow label = %q; want %q", got, want)
	}
	if msg, ok := scene.runtime.tutorialBanner(); !ok || msg != cowCaptureFeedback {
		t.Errorf("cow capture banner = (%q,%v); want %q", msg, ok, cowCaptureFeedback)
	}
	if dm.ShowMessagesCalls != 1 {
		t.Errorf("ShowMessagesCalls after capture = %d; want still 1", dm.ShowMessagesCalls)
	}
	if tasks := scene.runtime.tutorialTasks(); len(tasks) != 0 {
		t.Errorf("tasks after cow capture = %+v; want no rows", tasks)
	}
	scene.DrawOver(ebiten.NewImage(320, 224))

	// Re-entering the forest restores the captured cow calm and complete.
	reentry := NewIsometricPhaseSceneWithSession(ctx, session)
	reentry.OnStart()
	reentryCows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(reentryCows) != 1 {
		t.Fatalf("re-entry wild cows = %d; want 1 restored cow", len(reentryCows))
	}
	restored := reentryCows[0]
	if restored.Animal().Lifecycle() != animals.LifecycleCaptured {
		t.Errorf("re-entry cow lifecycle = %q; want captured", restored.Animal().Lifecycle())
	}
	if got, want := restored.Animal().StatusLabel(), "Captured"; got != want {
		t.Errorf("re-entry cow label = %q; want %q", got, want)
	}
	if x, y := restored.GetPositionMin(); x != 3600 || y != 704 {
		t.Errorf("re-entry cow position = (%d,%d); want reset point", x, y)
	}
}

func TestForestCowPartialProgressPersistsAcrossScenes(t *testing.T) {
	ctx, _, pm := newSessionTestContext(t)
	if err := pm.SetCurrentPhase(world.PhaseForest); err != nil {
		t.Fatalf("SetCurrentPhase(forest): %v", err)
	}
	session := world.NewSession()
	completeDogTutorialForTest(t, session)
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	first := NewIsometricPhaseSceneWithSession(ctx, session)
	first.OnStart()
	cows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(cows) != 1 {
		t.Fatalf("first forest cows = %d; want 1", len(cows))
	}
	cow := cows[0]
	player := first.Player()
	if player == nil {
		t.Fatal("first scene player is nil")
	}
	if tasks := first.runtime.tutorialTasks(); len(tasks) != 0 {
		t.Fatalf("first tasks = %+v; want 0 after completed dog tutorial", tasks)
	}
	placePlayerNearCow(player, cow)
	if err := first.Update(); err != nil {
		t.Fatalf("Update approach: %v", err)
	}
	cmds.Call = true
	if err := first.Update(); err != nil {
		t.Fatalf("Update call: %v", err)
	}
	cmds.Call = false
	if got := session.AnimalProgress("cow_0"); got != 1 {
		t.Fatalf("saved progress = %d; want 1", got)
	}

	second := NewIsometricPhaseSceneWithSession(ctx, session)
	second.OnStart()
	secondCows := bodiesOf[*gamenpcs.WildCowNPC](ctx)
	if len(secondCows) != 1 {
		t.Fatalf("second forest cows = %d; want 1 restored cow", len(secondCows))
	}
	restored := secondCows[0]
	if got := restored.Animal().Progress(); got.Progress != 1 || got.Required != 3 || got.Complete {
		t.Errorf("restored progress = %+v; want 1/3", got)
	}
	if got, want := restored.Animal().StatusLabel(), "Calm"; got != want {
		t.Errorf("restored label = %q; want %q", got, want)
	}
	if restored.Animal().Mood() != animals.MoodDocile {
		t.Errorf("restored mood = %q; want docile (mood is runtime state)", restored.Animal().Mood())
	}
}
