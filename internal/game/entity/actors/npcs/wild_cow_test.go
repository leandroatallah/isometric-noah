package gamenpcs

import (
	"math"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	bodycontract "github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	"github.com/boilerplate/ebiten-template/internal/game/puzzles"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	kitstates "github.com/boilerplate/ebiten-template/internal/kit/states"
)

type cowTestStore struct {
	captured map[string]bool
	active   map[string]bool
	progress map[string]int
}

func newCowTestStore() *cowTestStore {
	return &cowTestStore{
		captured: make(map[string]bool),
		active:   make(map[string]bool),
		progress: make(map[string]int),
	}
}

func (s *cowTestStore) AnimalCaptured(id string) bool { return s.captured[id] }
func (s *cowTestStore) AnimalActive(id string) bool   { return s.active[id] }
func (s *cowTestStore) CaptureAnimal(id string, _ animals.UseKind, _ string) bool {
	if id == "" || s.captured[id] {
		return false
	}
	s.captured[id] = true
	delete(s.progress, id)
	return true
}
func (s *cowTestStore) ActivateAnimal(id, _ string) bool {
	if !s.captured[id] || s.active[id] {
		return false
	}
	s.active[id] = true
	return true
}
func (s *cowTestStore) AnimalProgress(id string) int { return s.progress[id] }
func (s *cowTestStore) SetAnimalProgress(id string, p int) bool {
	if id == "" || p < 0 {
		return false
	}
	s.progress[id] = p
	return true
}
func (s *cowTestStore) ClearAnimalProgress(id string) { delete(s.progress, id) }

// cowDashPlayer wraps the wild dog actor as a controllable player body with a
// fake dash state.
type cowDashPlayer struct {
	*WildDogNPC
	dashing bool
}

func (p *cowDashPlayer) State() actors.ActorStateEnum {
	if p.dashing {
		return kitstates.StateDashing
	}
	return actors.Idle
}

const (
	testCowAwareness = 192
	testCowInteract  = 128
	testCowSpook     = 48
)

func newCowTestEnv(t *testing.T, store *cowTestStore) (*WildCowNPC, *cowDashPlayer, bodycontract.BodiesSpace, *input.PlayerCommands) {
	t.Helper()
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	if store == nil {
		store = newCowTestStore()
	}
	cow, err := NewWildCowNPC(ctx, cfg, WildCowConfig{
		ID:              "cow_0",
		Location:        "forest",
		Name:            "cow",
		Behaviour:       animals.BehaviourSkittish,
		Use:             animals.UseMount,
		Rule:            puzzles.NewStepRule("call", "call_1", "call_2", "call_3"),
		InteractRadius:  testCowInteract,
		AwarenessRadius: testCowAwareness,
		SpookRadius:     testCowSpook,
		ResetX:          400,
		ResetY:          400,
		X:               400,
		Y:               400,
	}, store)
	if err != nil {
		t.Fatalf("NewWildCowNPC: %v", err)
	}
	dog, err := NewWildDogNPC(ctx, cfg, WildDogConfig{
		ID:           "player",
		Location:     "forest",
		Behaviour:    animals.BehaviourDocile,
		Use:          animals.UseCompanion,
		Rule:         animals.NewAutomaticRule(),
		WanderRadius: 96,
		X:            900,
		Y:            400,
	}, nil)
	if err != nil {
		t.Fatalf("NewWildDogNPC(player): %v", err)
	}
	player := &cowDashPlayer{WildDogNPC: dog}
	ctx.ActorManager.RegisterPrimary(player)

	cmds := input.PlayerCommands{}
	oldReader := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = oldReader })
	input.CommandsReader = func() input.PlayerCommands { return cmds }

	world := space.NewSpace()
	world.SetTilemapDimensionsProvider(stubDimensions{w: 7680, h: 2048})
	return cow, player, world, &cmds
}

func cowFoot(c *WildCowNPC) (x, y int) {
	minX, minY := c.GetPositionMin()
	shape := c.GetShape()
	return minX + shape.Width()/2, minY + shape.Height()
}

func placeCowPlayer(c *WildCowNPC, player *cowDashPlayer, dx int) {
	cx, cy := cowFoot(c)
	shape := player.GetShape()
	player.SetPosition(cx+dx-shape.Width()/2, cy-shape.Height())
	player.RefreshCollisions()
}

// callableAgain waits until the cow finishes walking away, then puts the player
// near it so it is stressed and can be called again.
func callableAgain(
	t *testing.T,
	cow *WildCowNPC,
	player *cowDashPlayer,
	world bodycontract.BodiesSpace,
	cmds *input.PlayerCommands,
) {
	t.Helper()
	*cmds = input.PlayerCommands{}
	for range 2 * CowRetreatFrames {
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update after retreat: %v", err)
		}
	}
	if cow.Animal().Mood() != animals.MoodDocile || cow.mode != cowModeNormal {
		t.Fatalf("after retreat mood/mode = %q/%d; want docile/normal", cow.Animal().Mood(), cow.mode)
	}
	placeCowPlayer(cow, player, 100)
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update approach: %v", err)
	}
	if got := cow.Animal().Mood(); got != animals.MoodStressed {
		t.Fatalf("mood after approach = %q; want stressed", got)
	}
}

func TestWildCowNPCConstructionAndMoodCallCycle(t *testing.T) {
	store := newCowTestStore()
	cow, player, world, cmds := newCowTestEnv(t, store)
	approaches, captures := 0, 0
	cow.SetOnApproach(func() { approaches++ })
	cow.SetOnCapture(func() { captures++ })

	if cow.ID() != "cow_0" {
		t.Errorf("ID = %q; want cow_0", cow.ID())
	}
	if x, y := cow.GetPositionMin(); x != 400 || y != 400 {
		t.Errorf("spawn = (%d,%d); want (400,400)", x, y)
	}
	if x, y := cow.ResetPoint(); x != 400 || y != 400 {
		t.Errorf("ResetPoint = (%d,%d); want (400,400)", x, y)
	}
	a := cow.Animal()
	if a.Behaviour() != animals.BehaviourSkittish || a.Use() != animals.UseMount || a.Name() != "cow" {
		t.Errorf("animal = behaviour %q use %q name %q; want skittish/mount/cow",
			a.Behaviour(), a.Use(), a.Name())
	}
	if a.Mood() != animals.MoodDocile {
		t.Errorf("initial mood = %q; want docile", a.Mood())
	}
	if a.Rule() == nil || a.Rule().Kind() != "call" || a.Rule().Report().Required != 3 {
		t.Errorf("rule = %v; want call rule with 3 steps", a.Rule())
	}
	if got, want := a.StatusLabel(), "Calm"; got != want {
		t.Errorf("initial label = %q; want %q", got, want)
	}
	if got := cow.CallPrompt(player); got != "" {
		t.Errorf("far CallPrompt = %q; want empty", got)
	}

	// Far away the cow stays docile.
	placeCowPlayer(cow, player, 400)
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update far: %v", err)
	}
	if a.Mood() != animals.MoodDocile || approaches != 0 {
		t.Errorf("far mood/approaches = %q/%d; want docile/0", a.Mood(), approaches)
	}

	// Entering awareness stresses the cow and shows the call prompt.
	placeCowPlayer(cow, player, 100)
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update near: %v", err)
	}
	if a.Mood() != animals.MoodStressed {
		t.Fatalf("near mood = %q; want stressed", a.Mood())
	}
	if approaches != 1 {
		t.Errorf("approach callbacks = %d; want 1", approaches)
	}
	if got, want := a.StatusLabel(), "Stressed"; got != want {
		t.Errorf("stressed label = %q; want %q", got, want)
	}
	if got := cow.CallPrompt(player); got != "Call cow" {
		t.Errorf("CallPrompt stressed = %q; want Call cow", got)
	}
	if got := cow.Hint(player); got != "" {
		t.Errorf("Hint stressed = %q; want empty", got)
	}

	// First call: progress 1, cow calms, player roots, cow moves away.
	cmds.Call = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update call 1: %v", err)
	}
	if report := a.Progress(); report.Progress != 1 || report.Complete {
		t.Errorf("progress after call 1 = %+v; want 1/3", report)
	}
	if got := store.AnimalProgress("cow_0"); got != 1 {
		t.Errorf("saved progress = %d; want 1", got)
	}
	if a.Mood() != animals.MoodDocile {
		t.Errorf("mood after call 1 = %q; want docile", a.Mood())
	}
	if got, want := a.StatusLabel(), "Calm"; got != want {
		t.Errorf("label after call 1 = %q; want %q", got, want)
	}
	if got := cow.CallPrompt(player); got != "" {
		t.Errorf("CallPrompt docile = %q; want empty", got)
	}
	if !player.GetCharacter().Freeze() {
		t.Error("player freeze after call = false; want true for 1 second")
	}
	startX, startY := cow.GetPositionMin()
	for range 10 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update retreat: %v", err)
		}
	}
	if x, y := cow.GetPositionMin(); x == startX && y == startY {
		t.Error("cow did not move away after call")
	}
	if report := a.Progress(); report.Progress != 1 {
		t.Errorf("progress with held F = %d; want 1", report.Progress)
	}

	// Release F; the cow stays far away until Noah approaches it again.
	callableAgain(t, cow, player, world, cmds)
	if player.GetCharacter().Freeze() {
		t.Error("player freeze after root ended = true; want false")
	}
	if approaches != 1 {
		t.Errorf("approach callbacks after retreat = %d; want 1", approaches)
	}
	cmds.Call = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update call 2: %v", err)
	}
	if report := a.Progress(); report.Progress != 2 || report.Complete {
		t.Errorf("progress after call 2 = %+v; want 2/3", report)
	}
	callableAgain(t, cow, player, world, cmds)
	cmds.Call = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update call 3: %v", err)
	}
	if report := a.Progress(); !report.Complete || report.Progress != 3 {
		t.Fatalf("progress after call 3 = %+v; want complete 3/3", report)
	}
	if got := store.AnimalProgress("cow_0"); got != 3 {
		t.Errorf("saved progress after completion = %d; want 3", got)
	}
	if got, want := a.StatusLabel(), "Tame"; got != want {
		t.Errorf("complete label = %q; want %q", got, want)
	}
	if got := cow.CallPrompt(player); got != "" {
		t.Errorf("CallPrompt complete = %q; want empty", got)
	}
	if player.GetCharacter().Freeze() {
		t.Error("player freeze after completing call = true; want false (no retreat on tame)")
	}

	// A call after completion does nothing.
	cmds.Call = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update call after complete: %v", err)
	}
	if report := a.Progress(); report.Progress != 3 {
		t.Errorf("post-complete call changed progress to %d", report.Progress)
	}
	cmds.Call = false

	// Capture needs touching the cow; the interaction radius is not enough.
	placeCowPlayer(cow, player, testCowInteract)
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update capture range: %v", err)
	}
	if got := cow.Interaction().CapturePrompt(player); got != "" {
		t.Errorf("CapturePrompt at radius = %q; want empty", got)
	}
	cmds.Interact = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update capture far E: %v", err)
	}
	if store.captured["cow_0"] || captures != 0 {
		t.Fatal("E at interaction radius captured the cow; capture needs touch")
	}
	cmds.Interact = false

	// Touching the tame cow shows the prompt and captures on E.
	placeCowPlayer(cow, player, 0)
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update capture touch: %v", err)
	}
	if got := cow.Interaction().CapturePrompt(player); got != "Capture cow" {
		t.Errorf("CapturePrompt touching = %q; want Capture cow", got)
	}
	cmds.Interact = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update capture: %v", err)
	}
	if !store.captured["cow_0"] || captures != 1 {
		t.Fatalf("capture = captured %v callbacks %d; want true/1", store.captured["cow_0"], captures)
	}
	if a.Lifecycle() != animals.LifecycleCaptured {
		t.Errorf("lifecycle = %q; want captured", a.Lifecycle())
	}
	if got, want := a.StatusLabel(), "Captured"; got != want {
		t.Errorf("captured label = %q; want %q", got, want)
	}
	if got := store.AnimalProgress("cow_0"); got != 0 {
		t.Errorf("progress after capture = %d; want 0", got)
	}
	if got := cow.Interaction().CapturePrompt(player); got != "" {
		t.Errorf("CapturePrompt after capture = %q; want empty", got)
	}

	// Held E, shout, dash, and spook do nothing after capture.
	cmds.Shout = true
	player.dashing = true
	placeCowPlayer(cow, player, 100)
	for range 5 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update captured frames: %v", err)
		}
	}
	if a.Mood() != animals.MoodDocile || a.Lifecycle() != animals.LifecycleCaptured {
		t.Errorf("captured state changed: mood %q lifecycle %q", a.Mood(), a.Lifecycle())
	}
	if captures != 1 {
		t.Errorf("capture callbacks = %d; want 1", captures)
	}
}

func TestWildCowNPCRejectedCallsDoNothing(t *testing.T) {
	store := newCowTestStore()
	cow, player, world, cmds := newCowTestEnv(t, store)

	// Call out of range does nothing.
	placeCowPlayer(cow, player, 400)
	cmds.Call = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update far call: %v", err)
	}
	if report := cow.Animal().Progress(); report.Progress != 0 {
		t.Errorf("far call progress = %d; want 0", report.Progress)
	}
	cmds.Call = false

	// Build one valid call, then call again while the cow is still away.
	placeCowPlayer(cow, player, 100)
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update near: %v", err)
	}
	cmds.Call = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update first call: %v", err)
	}
	cmds.Call = false
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update release: %v", err)
	}
	cmds.Call = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update call while away: %v", err)
	}
	if report := cow.Animal().Progress(); report.Progress != 1 {
		t.Errorf("call while cow away progress = %d; want 1", report.Progress)
	}
}

func TestWildCowNPCFailurePathsResetKnockbackAndRetry(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "shout"},
		{name: "dash"},
		{name: "spook"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newCowTestStore()
			cow, player, world, cmds := newCowTestEnv(t, store)
			captures := 0
			cow.SetOnCapture(func() { captures++ })
			a := cow.Animal()

			// Build one saved call step, then stress the cow near its reset point.
			placeCowPlayer(cow, player, 100)
			if err := cow.Update(world); err != nil {
				t.Fatalf("Update near: %v", err)
			}
			cmds.Call = true
			if err := cow.Update(world); err != nil {
				t.Fatalf("Update call: %v", err)
			}
			callableAgain(t, cow, player, world, cmds)
			cow.SetPosition(400, 400)
			cow.RefreshCollisions()
			placeCowPlayer(cow, player, 100)
			if got := a.Progress().Progress; got != 1 {
				t.Fatalf("setup progress = %d; want 1", got)
			}

			switch tt.name {
			case "shout":
				cmds.Shout = true
			case "dash":
				player.dashing = true
			case "spook":
				placeCowPlayer(cow, player, 30)
			}
			if err := cow.Update(world); err != nil {
				t.Fatalf("Update fail: %v", err)
			}

			if a.Mood() != animals.MoodHostile {
				t.Fatalf("mood after failure = %q; want hostile", a.Mood())
			}
			if report := a.Progress(); report.Progress != 0 || report.Complete {
				t.Errorf("progress after failure = %+v; want 0/3", report)
			}
			if got := store.AnimalProgress("cow_0"); got != 0 {
				t.Errorf("saved progress after failure = %d; want 0", got)
			}
			if x, y := cow.GetPositionMin(); x != 400 || y != 400 {
				t.Errorf("cow position after failure = (%d,%d); want reset point (400,400)", x, y)
			}
			if captures != 0 || store.captured["cow_0"] || a.Lifecycle() != animals.LifecycleWild {
				t.Errorf("failure captured the cow: callbacks %d stored %v lifecycle %q",
					captures, store.captured["cow_0"], a.Lifecycle())
			}
			if got, want := a.StatusLabel(), "Hostile"; got != want {
				t.Errorf("hostile label = %q; want %q", got, want)
			}
			if got := cow.Hint(player); got != "Back away from the cow!" {
				t.Errorf("Hint hostile = %q; want back-away hint", got)
			}
			if got := cow.CallPrompt(player); got != "" {
				t.Errorf("CallPrompt hostile = %q; want empty", got)
			}
			if !player.GetCharacter().Freeze() {
				t.Error("player freeze after failure = false; want true")
			}
			startX, startY := player.GetPositionMin()
			cmds.Shout = false
			cmds.Call = true
			for range CowKnockbackFrames {
				if err := cow.Update(world); err != nil {
					t.Fatalf("Update knockback: %v", err)
				}
			}
			endX, endY := player.GetPositionMin()
			if endX == startX && endY == startY {
				t.Error("knockback did not move the player away from the cow")
			}
			if player.GetCharacter().Freeze() {
				t.Error("player freeze after knockback = true; want false")
			}
			if a.Mood() != animals.MoodHostile || a.Progress().Progress != 0 {
				t.Errorf("hostile call changed state: mood %q progress %d",
					a.Mood(), a.Progress().Progress)
			}
			cmds.Call = false
			player.dashing = false

			// Leaving awareness calms the cow; the attempt can repeat.
			placeCowPlayer(cow, player, 500)
			if err := cow.Update(world); err != nil {
				t.Fatalf("Update leave: %v", err)
			}
			if a.Mood() != animals.MoodDocile {
				t.Fatalf("mood after leaving = %q; want docile", a.Mood())
			}
			if got, want := a.StatusLabel(), "Calm"; got != want {
				t.Errorf("retry label = %q; want %q", got, want)
			}
			placeCowPlayer(cow, player, 100)
			if err := cow.Update(world); err != nil {
				t.Fatalf("Update retry approach: %v", err)
			}
			cmds.Call = true
			if err := cow.Update(world); err != nil {
				t.Fatalf("Update retry call: %v", err)
			}
			if got := a.Progress().Progress; got != 1 {
				t.Errorf("retry call progress = %d; want 1", got)
			}
		})
	}
}

func TestWildCowNPCRestoresProgressAndCapturedState(t *testing.T) {
	t.Run("restores progress", func(t *testing.T) {
		store := newCowTestStore()
		store.progress["cow_0"] = 2
		cow, player, world, cmds := newCowTestEnv(t, store)
		a := cow.Animal()
		if got := a.Progress(); got.Progress != 2 || got.Required != 3 || got.Complete {
			t.Fatalf("restored progress = %+v; want 2/3", got)
		}
		if got, want := a.StatusLabel(), "Calm"; got != want {
			t.Errorf("restored label = %q; want %q", got, want)
		}
		placeCowPlayer(cow, player, 100)
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update near: %v", err)
		}
		cmds.Call = true
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update call: %v", err)
		}
		if got := a.Progress(); !got.Complete || got.Progress != 3 {
			t.Errorf("progress after restored call = %+v; want complete", got)
		}
	})

	t.Run("captured spawns calm and complete", func(t *testing.T) {
		store := newCowTestStore()
		store.captured["cow_0"] = true
		store.progress["cow_0"] = 1
		cow, player, world, cmds := newCowTestEnv(t, store)
		a := cow.Animal()
		if a.Lifecycle() != animals.LifecycleCaptured {
			t.Fatalf("restored lifecycle = %q; want captured", a.Lifecycle())
		}
		if a.Mood() != animals.MoodDocile {
			t.Errorf("restored mood = %q; want docile", a.Mood())
		}
		if !a.Progress().Complete {
			t.Errorf("restored progress = %+v; want complete", a.Progress())
		}
		if got, want := a.StatusLabel(), "Captured"; got != want {
			t.Errorf("restored label = %q; want %q", got, want)
		}
		captures := 0
		cow.SetOnCapture(func() { captures++ })
		placeCowPlayer(cow, player, 100)
		cmds.Interact = true
		cmds.Call = true
		cmds.Shout = true
		player.dashing = true
		for range 4 {
			if err := cow.Update(world); err != nil {
				t.Fatalf("Update restored captured: %v", err)
			}
		}
		if captures != 0 || a.Mood() != animals.MoodDocile || a.Lifecycle() != animals.LifecycleCaptured {
			t.Errorf("restored captured changed: callbacks %d mood %q lifecycle %q",
				captures, a.Mood(), a.Lifecycle())
		}
		if x, y := cow.GetPositionMin(); x != 400 || y != 400 {
			t.Errorf("restored captured position = (%d,%d); want reset point", x, y)
		}
	})
}

func TestWildCowNPCMovementByStatus(t *testing.T) {
	cow, player, world, cmds := newCowTestEnv(t, nil)
	a := cow.Animal()

	// Calm: the cow wanders near its reset point while Noah is far.
	placeCowPlayer(cow, player, 400)
	startX, startY := cow.GetPositionMin()
	moved := false
	for range 120 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update calmo wander: %v", err)
		}
		if a.Mood() != animals.MoodDocile {
			t.Fatalf("far mood = %q; want docile", a.Mood())
		}
		x, y := cow.GetPositionMin()
		if math.Hypot(float64(x-400), float64(y-400)) > wildCowWanderRadius+2 {
			t.Fatalf("calm cow wandered outside radius: (%d,%d)", x, y)
		}
		if x != startX || y != startY {
			moved = true
		}
	}
	if !moved {
		t.Error("calm cow did not wander")
	}

	// Stressed: the cow stays still.
	placeCowPlayer(cow, player, 100)
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update stress: %v", err)
	}
	if a.Mood() != animals.MoodStressed {
		t.Fatalf("near mood = %q; want stressed", a.Mood())
	}
	sx, sy := cow.GetPositionMin()
	for range 10 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update stressed wait: %v", err)
		}
	}
	if x, y := cow.GetPositionMin(); x != sx || y != sy {
		t.Errorf("stressed cow moved from (%d,%d) to (%d,%d); want still", sx, sy, x, y)
	}

	// Hostile: the cow runs away from Noah.
	cmds.Shout = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update shout: %v", err)
	}
	if a.Mood() != animals.MoodHostile {
		t.Fatalf("shout mood = %q; want hostile", a.Mood())
	}
	fx, fy := cow.GetPositionMin()
	cmds.Shout = false
	for range 10 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update flee: %v", err)
		}
	}
	gap := cow.gapDistance(player)
	if x, y := cow.GetPositionMin(); x >= fx && y >= fy {
		t.Errorf("hostile cow did not run away: (%d,%d) -> (%d,%d)", fx, fy, x, y)
	}
	if gap < 100 {
		t.Errorf("hostile cow gap = %.0f; want farther from Noah", gap)
	}
}

func TestWildCowNPCCapturedActivationEdgeAndCallbackOnce(t *testing.T) {
	store := newCowTestStore()
	store.captured["cow_0"] = true

	// Hold C before construction: SyncInputState must latch the held key.
	held := input.PlayerCommands{CompanionAction: true}
	oldReader := input.CommandsReader
	input.CommandsReader = func() input.PlayerCommands { return held }
	t.Cleanup(func() { input.CommandsReader = oldReader })

	cow, player, world, cmds := newCowTestEnv(t, store)
	activated := 0
	cow.SetOnActivated(func() { activated++ })
	if cow.Animal().Lifecycle() != animals.LifecycleCaptured {
		t.Fatalf("lifecycle = %q; want captured", cow.Animal().Lifecycle())
	}
	if got := cow.Animal().Use(); got != animals.UseMount {
		t.Fatalf("use = %q; want mount", got)
	}

	placeCowPlayer(cow, player, 0)
	cmds.CompanionAction = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update held C: %v", err)
	}
	if cow.activated || activated != 0 || store.active["cow_0"] {
		t.Fatalf("held C activated captured cow: activated=%v callback=%d active=%v",
			cow.activated, activated, store.active["cow_0"])
	}
	if cow.Immobile() {
		t.Error("captured cow became Immobile at spawn")
	}

	// Release, then press C: activation fires once and the cow halts.
	cmds.CompanionAction = false
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update release C: %v", err)
	}
	startX, startY := cow.GetPosition16()
	cmds.CompanionAction = true
	if err := cow.Update(world); err != nil {
		t.Fatalf("Update press C: %v", err)
	}
	if !cow.activated || activated != 1 || !store.active["cow_0"] {
		t.Fatalf("press C activation: activated=%v callback=%d active=%v; want all true/1",
			cow.activated, activated, store.active["cow_0"])
	}
	if vx, vy := cow.Velocity(); vx != 0 || vy != 0 {
		t.Errorf("activated cow velocity = (%d,%d); want zero", vx, vy)
	}
	if x, y := cow.GetPosition16(); x != startX || y != startY {
		t.Errorf("activated cow moved from (%d,%d) to (%d,%d); want halted", startX, startY, x, y)
	}

	// Held and repeated presses do not fire the callback again.
	for range 3 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("Update after activation: %v", err)
		}
	}
	if activated != 1 {
		t.Errorf("activation callback count = %d; want 1", activated)
	}
}

func TestWildCowNPCCapturedUseNoneNeverActivates(t *testing.T) {
	store := newCowTestStore()
	store.captured["cow_0"] = true
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	cow, err := NewWildCowNPC(ctx, cfg, WildCowConfig{
		ID:        "cow_0",
		Location:  "forest",
		Name:      "cow",
		Behaviour: animals.BehaviourSkittish,
		Use:       animals.UseNone,
		Rule:      puzzles.NewStepRule("call", "call_1", "call_2", "call_3"),
		ResetX:    400,
		ResetY:    400,
		X:         400,
		Y:         400,
	}, store)
	if err != nil {
		t.Fatalf("NewWildCowNPC: %v", err)
	}
	player := &cowDashPlayer{WildDogNPC: newTestWildDog(t, WildDogConfig{
		ID: "player", Location: "forest", X: 900, Y: 400,
	}, nil)}
	ctx.ActorManager.RegisterPrimary(player)
	installWildDogCommands(t, &input.PlayerCommands{CompanionAction: true})

	placeCowPlayer(cow, player, 0)
	activated := 0
	cow.SetOnActivated(func() { activated++ })
	if err := cow.Update(newTestWorld()); err != nil {
		t.Fatalf("Update UseNone: %v", err)
	}
	cmds := input.PlayerCommands{CompanionAction: true}
	input.CommandsReader = func() input.PlayerCommands { return cmds }
	if err := cow.Update(newTestWorld()); err != nil {
		t.Fatalf("Update UseNone C: %v", err)
	}
	if cow.activated || activated != 0 || store.active["cow_0"] {
		t.Errorf("UseNone captured cow activated: activated=%v callback=%d active=%v",
			cow.activated, activated, store.active["cow_0"])
	}
}

func TestWildCowNPCNilSafety(t *testing.T) {
	var cow *WildCowNPC
	cow.SetOnApproach(func() {})
	cow.SetOnCapture(func() {})
	cow.SetOnFrame(nil)
	if cow.Animal() != nil || cow.Interaction() != nil {
		t.Error("nil cow Animal/Interaction not nil")
	}
	if x, y := cow.ResetPoint(); x != 0 || y != 0 {
		t.Errorf("nil cow ResetPoint = (%d,%d); want (0,0)", x, y)
	}
	if cow.CallPrompt(nil) != "" || cow.Hint(nil) != "" {
		t.Error("nil cow prompts should be empty")
	}
}
