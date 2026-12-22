package gamenpcs

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

type wildDogTestStore struct {
	captured map[string]bool
	active   map[string]bool
}

func newWildDogTestStore() *wildDogTestStore {
	return &wildDogTestStore{
		captured: make(map[string]bool),
		active:   make(map[string]bool),
	}
}

func (s *wildDogTestStore) AnimalCaptured(id string) bool { return s.captured[id] }
func (s *wildDogTestStore) AnimalActive(id string) bool   { return s.active[id] }
func (s *wildDogTestStore) CaptureAnimal(id string, _ animals.UseKind, _ string) bool {
	if id == "" || s.captured[id] {
		return false
	}
	s.captured[id] = true
	return true
}
func (s *wildDogTestStore) ActivateAnimal(id, _ string) bool {
	if !s.captured[id] || s.active[id] {
		return false
	}
	s.active[id] = true
	return true
}

func newTestWildDog(t *testing.T, spec WildDogConfig, store animals.Store) *WildDogNPC {
	t.Helper()
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	if spec.ID == "" {
		spec.ID = "dog_0"
	}
	if spec.Location == "" {
		spec.Location = "forest"
	}
	if spec.Behaviour == "" {
		spec.Behaviour = animals.BehaviourDocile
	}
	if spec.Use == "" {
		spec.Use = animals.UseCompanion
	}
	if spec.Rule == nil {
		spec.Rule = animals.NewAutomaticRule()
	}
	if spec.WanderRadius == 0 {
		spec.WanderRadius = 96
	}
	if spec.X == 0 && spec.Y == 0 {
		spec.X, spec.Y = 160, 160
	}
	dog, err := NewWildDogNPC(ctx, cfg, spec, store)
	if err != nil {
		t.Fatalf("NewWildDogNPC: %v", err)
	}
	return dog
}

func installWildDogCommands(t *testing.T, cmds *input.PlayerCommands) {
	t.Helper()
	oldReader := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = oldReader })
	input.CommandsReader = func() input.PlayerCommands { return *cmds }
}

func TestNewWildDogNPC(t *testing.T) {
	store := newWildDogTestStore()
	dog := newTestWildDog(t, WildDogConfig{
		ID:           "dog_0",
		Location:     "forest",
		Behaviour:    animals.BehaviourDocile,
		Use:          animals.UseCompanion,
		Rule:         animals.NewAutomaticRule(),
		WanderRadius: 96,
		X:            160,
		Y:            160,
	}, store)

	if got := dog.ID(); got != "dog_0" {
		t.Errorf("ID = %q; want dog_0", got)
	}
	if x, y := dog.GetPositionMin(); x != 160 || y != 160 {
		t.Errorf("position = (%d,%d); want (160,160)", x, y)
	}
	if dog.Animal() == nil || dog.Interaction() == nil {
		t.Fatal("dog animal/interaction = nil; want both wired")
	}
	if got := dog.Animal().Behaviour(); got != animals.BehaviourDocile {
		t.Errorf("behaviour = %q; want docile", got)
	}
	if got := dog.Animal().Use(); got != animals.UseCompanion {
		t.Errorf("use = %q; want companion", got)
	}
	if got := dog.Animal().StatusLabel(); got != "Docile" {
		t.Errorf("status = %q; want Docile", got)
	}
	if got := dog.WanderRadius(); got != 96 {
		t.Errorf("radius = %v; want 96", got)
	}
	if got := dog.Animal().Rule(); got == nil || got.Kind() != "automatic" || !got.Report().Complete {
		t.Errorf("rule = %v; want complete automatic rule", got)
	}
	if dog.Image() == nil {
		t.Error("Image() = nil; want idle sprite")
	}
	if dog.Activated() {
		t.Error("Activated() = true at spawn; want false")
	}
	if dog.Moving() {
		t.Error("Moving() = true at spawn; want fixed dog")
	}

	hostile := newTestWildDog(t, WildDogConfig{
		ID:        "dog_1",
		Location:  "forest",
		Behaviour: animals.BehaviourHostile,
		Use:       animals.UseCompanion,
		Rule:      animals.NewAutomaticRule(),
	}, store)
	if got := hostile.Animal().Behaviour(); got != animals.BehaviourDocile {
		t.Errorf("hostile-configured wild dog behaviour = %q; want forced docile", got)
	}
}

func TestWildDogNPCRestoresCapturedStateFromStore(t *testing.T) {
	store := newWildDogTestStore()
	store.captured["dog_0"] = true
	dog := newTestWildDog(t, WildDogConfig{ID: "dog_0", Location: "forest"}, store)

	if got := dog.Animal().Lifecycle(); got != animals.LifecycleCaptured {
		t.Errorf("restored lifecycle = %q; want captured", got)
	}
	if got := dog.Animal().StatusLabel(); got != "Captured (Docile)" {
		t.Errorf("restored status = %q; want Captured (Docile)", got)
	}
}

func TestWildDogNPCStaysFixedAtSpawn(t *testing.T) {
	dog := newTestWildDog(t, WildDogConfig{
		ID:           "dog_0",
		Location:     "forest",
		Behaviour:    animals.BehaviourDocile,
		Use:          animals.UseCompanion,
		Rule:         animals.NewAutomaticRule(),
		WanderRadius: 96,
		X:            6400,
		Y:            704,
	}, nil)
	world := space.NewSpace()
	world.SetTilemapDimensionsProvider(stubDimensions{w: 7680, h: 2048})

	startX, startY := dog.GetPositionMin()
	for frame := range 300 {
		if err := dog.Update(world); err != nil {
			t.Fatalf("Update frame %d: %v", frame, err)
		}
		if dog.Moving() {
			t.Fatalf("frame %d Moving() = true; want fixed", frame)
		}
		if dog.State() == actors.Walking {
			t.Fatalf("frame %d State() = Walking; want fixed", frame)
		}
		if x, y := dog.GetPositionMin(); x != startX || y != startY {
			t.Fatalf("frame %d position = (%d,%d); want fixed (%d,%d)", frame, x, y, startX, startY)
		}
	}
	if got := dog.Animal().Lifecycle(); got != animals.LifecycleWild {
		t.Errorf("lifecycle = %q; want wild without input", got)
	}
	if report := dog.Animal().Progress(); !report.Complete || report.Reset {
		t.Errorf("rule report = %+v; want complete without reset", report)
	}
}

func TestWildDogNPCApproachOnceAndCaptureCallback(t *testing.T) {
	store := newWildDogTestStore()
	ctxDog := &app.AppContext{
		Assets:       os.DirFS(repoRoot(t)),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	sharedDog, err := NewWildDogNPC(ctxDog, cfg, WildDogConfig{
		ID:           "dog_0",
		Location:     "forest",
		WanderRadius: 96,
		X:            160,
		Y:            160,
		Use:          animals.UseCompanion,
		Rule:         animals.NewAutomaticRule(),
		Behaviour:    animals.BehaviourDocile,
	}, store)
	if err != nil {
		t.Fatalf("NewWildDogNPC(shared): %v", err)
	}
	sharedPlayer, err := NewWildDogNPC(ctxDog, cfg, WildDogConfig{
		ID:           "player",
		Location:     "forest",
		WanderRadius: 96,
		X:            1000,
		Y:            1000,
		Use:          animals.UseCompanion,
		Rule:         animals.NewAutomaticRule(),
		Behaviour:    animals.BehaviourDocile,
	}, nil)
	if err != nil {
		t.Fatalf("NewWildDogNPC(shared player): %v", err)
	}
	ctxDog.ActorManager.RegisterPrimary(sharedPlayer)

	cmds := input.PlayerCommands{}
	installWildDogCommands(t, &cmds)

	approaches, captures := 0, 0
	sharedDog.SetOnApproach(func() { approaches++ })
	sharedDog.SetOnCapture(func() { captures++ })

	world := space.NewSpace()
	if err := sharedDog.Update(world); err != nil {
		t.Fatalf("Update far: %v", err)
	}
	if approaches != 0 || captures != 0 {
		t.Fatalf("far callbacks = approach %d capture %d; want 0/0", approaches, captures)
	}

	// Approach triggers while far from the dog, outside capture range.
	dx, dy := sharedDog.GetPositionMin()
	sharedPlayer.SetPosition(dx+800, dy)
	sharedPlayer.RefreshCollisions()
	if err := sharedDog.Update(world); err != nil {
		t.Fatalf("Update approach far: %v", err)
	}
	if approaches != 1 {
		t.Fatalf("approach callbacks = %d; want 1", approaches)
	}
	if store.captured["dog_0"] || captures != 0 {
		t.Fatalf("far approach captured the dog; want no capture")
	}
	// Put the player on the dog: within capture range.
	sharedPlayer.SetPosition(dx, dy)
	sharedPlayer.RefreshCollisions()
	if err := sharedDog.Update(world); err != nil {
		t.Fatalf("Update near: %v", err)
	}
	if approaches != 1 {
		t.Fatalf("approach callbacks after near = %d; want still 1", approaches)
	}
	// Move far and return: the approach speech does not repeat.
	sharedPlayer.SetPosition(1000, 1000)
	sharedPlayer.RefreshCollisions()
	if err := sharedDog.Update(world); err != nil {
		t.Fatalf("Update away: %v", err)
	}
	sharedPlayer.SetPosition(dx, dy)
	sharedPlayer.RefreshCollisions()
	if err := sharedDog.Update(world); err != nil {
		t.Fatalf("Update near again: %v", err)
	}
	if approaches != 1 {
		t.Errorf("approach callbacks after return = %d; want 1", approaches)
	}

	cmds = input.PlayerCommands{Interact: true}
	if err := sharedDog.Update(world); err != nil {
		t.Fatalf("Update capture: %v", err)
	}
	if !store.captured["dog_0"] || captures != 1 {
		t.Errorf("capture state = stored %v callbacks %d; want true/1", store.captured["dog_0"], captures)
	}
	var _ body.Collidable = sharedPlayer
}

func TestWildDogNPCNilSafety(t *testing.T) {
	var dog *WildDogNPC
	dog.SetOnApproach(func() {})
	dog.SetOnCapture(func() {})
	dog.SetOnActivated(func() {})
	dog.SetOnFrame(func(body.Collidable) {})
	if dog.Animal() != nil || dog.Interaction() != nil {
		t.Error("nil dog Animal/Interaction not nil")
	}
	if dog.WanderRadius() != 0 || dog.Moving() || dog.Activated() {
		t.Error("nil dog getters not zero")
	}
	if x, y := dog.HomeFoot(); x != 0 || y != 0 {
		t.Errorf("nil dog HomeFoot = (%d,%d); want (0,0)", x, y)
	}
	if dog.InApproachRange(nil) {
		t.Error("nil dog InApproachRange = true; want false")
	}
}

func TestWildDogNPCUpdateCapturesThenActivatesWithCallbacks(t *testing.T) {
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	store := newWildDogTestStore()
	spec := WildDogConfig{
		ID:           "dog_0",
		Location:     "forest",
		Behaviour:    animals.BehaviourDocile,
		Use:          animals.UseCompanion,
		Rule:         animals.NewAutomaticRule(),
		WanderRadius: 96,
		X:            160,
		Y:            160,
	}
	dog, err := NewWildDogNPC(ctx, cfg, spec, store)
	if err != nil {
		t.Fatalf("NewWildDogNPC(dog): %v", err)
	}
	playerSpec := spec
	playerSpec.ID = "player"
	player, err := NewWildDogNPC(ctx, cfg, playerSpec, store)
	if err != nil {
		t.Fatalf("NewWildDogNPC(player): %v", err)
	}
	ctx.ActorManager.RegisterPrimary(player)

	cmds := input.PlayerCommands{}
	installWildDogCommands(t, &cmds)

	frames, activated, approaches, captures := 0, 0, 0, 0
	dog.SetOnFrame(func(body.Collidable) { frames++ })
	dog.SetOnApproach(func() { approaches++ })
	dog.SetOnCapture(func() { captures++ })
	dog.SetOnActivated(func() { activated++ })

	world := space.NewSpace()
	world.SetTilemapDimensionsProvider(stubDimensions{w: 7680, h: 2048})

	cmds = input.PlayerCommands{}
	if err := dog.Update(world); err != nil {
		t.Fatalf("approach Update: %v", err)
	}
	if approaches != 1 {
		t.Fatalf("approach callbacks = %d; want 1", approaches)
	}

	cmds = input.PlayerCommands{Interact: true}
	if err := dog.Update(world); err != nil {
		t.Fatalf("capture Update: %v", err)
	}
	if !store.captured["dog_0"] || captures != 1 {
		t.Fatalf("capture state = stored %v callback %d; want true/1", store.captured["dog_0"], captures)
	}
	if frames != 2 || activated != 0 {
		t.Errorf("capture frame callbacks = frame %d activate %d; want 2/0", frames, activated)
	}

	cmds = input.PlayerCommands{}
	if err := dog.Update(world); err != nil {
		t.Fatalf("release Update: %v", err)
	}
	cmds = input.PlayerCommands{CompanionAction: true}
	if err := dog.Update(world); err != nil {
		t.Fatalf("activate Update: %v", err)
	}
	if !store.active["dog_0"] || !dog.Activated() || activated != 1 {
		t.Errorf("activation state = store %v dog %v callback %d; want all active",
			store.active["dog_0"], dog.Activated(), activated)
	}
	if frames != 3 {
		t.Errorf("frame callbacks after activation = %d; want 3 (activation frame skips onFrame)", frames)
	}

	if err := dog.Update(world); err != nil {
		t.Fatalf("held activation Update: %v", err)
	}
	if activated != 1 {
		t.Errorf("activation callbacks after held frame = %d; want 1", activated)
	}
}
