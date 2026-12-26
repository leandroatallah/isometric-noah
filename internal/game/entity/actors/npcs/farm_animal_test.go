package gamenpcs

import (
	"image"
	"math"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	bodycontract "github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func newFarmTestContext(t *testing.T) *app.AppContext {
	t.Helper()
	return &app.AppContext{
		Assets:       os.DirFS(repoRoot(t)),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
}

func newFarmTestPlayer(t *testing.T, ctx *app.AppContext, cfg isometrickit.IsoConfig, x, y int) *DogCompanion {
	t.Helper()
	player, err := NewDogNPC(ctx, cfg, x, y, "player")
	if err != nil {
		t.Fatalf("NewDogNPC(player): %v", err)
	}
	ctx.ActorManager.RegisterPrimary(player)
	return player
}

func TestNewFarmAnimalNPCConfigAndPrompts(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	tests := []struct {
		name       string
		kind       string
		id         string
		use        animals.UseKind
		wantPrompt string
		wantFrame  int
	}{
		{name: "dog companion", kind: "dog", id: "dog_0", use: animals.UseCompanion, wantPrompt: "Activate companion", wantFrame: 32},
		{name: "cow mount", kind: "cow", id: "cow_0", use: animals.UseMount, wantPrompt: "Ride mount", wantFrame: 32},
		{name: "capture-only cow", kind: "cow", id: "cow_1", use: animals.UseNone, wantPrompt: "", wantFrame: 32},
		{name: "capture-only wolf", kind: "wolf", id: "wolf_0", use: animals.UseNone, wantPrompt: "", wantFrame: 32},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := newFarmTestContext(t)
			player := newFarmTestPlayer(t, ctx, cfg, 320, 320)
			store := newCowTestStore()
			store.captured[tc.id] = true
			spec := FarmAnimalConfig{
				ID:       tc.id,
				Name:     tc.kind,
				Kind:     tc.kind,
				Use:      tc.use,
				Location: "hub",
				X:        320,
				Y:        320,
			}
			npc, err := NewFarmAnimalNPC(ctx, cfg, spec, store)
			if err != nil {
				t.Fatalf("NewFarmAnimalNPC: %v", err)
			}
			if npc.ID() != tc.id {
				t.Errorf("ID = %q; want %q", npc.ID(), tc.id)
			}
			if x, y := npc.GetPositionMin(); x != 320 || y != 320 {
				t.Errorf("position = (%d,%d); want (320,320)", x, y)
			}
			a := npc.Animal()
			if a == nil || npc.Interaction() == nil {
				t.Fatal("Animal/Interaction = nil; want both wired")
			}
			if got := a.ID(); got != tc.id {
				t.Errorf("animal ID = %q; want %q", got, tc.id)
			}
			if got := a.Name(); got != tc.kind {
				t.Errorf("animal name = %q; want %q", got, tc.kind)
			}
			if a.Lifecycle() != animals.LifecycleCaptured {
				t.Errorf("lifecycle = %q; want captured", a.Lifecycle())
			}
			if a.Mood() != animals.MoodDocile || a.Behaviour() != animals.BehaviourDocile {
				t.Errorf("mood/behaviour = %q/%q; want docile/docile", a.Mood(), a.Behaviour())
			}
			if got := a.Use(); got != tc.use {
				t.Errorf("use = %q; want %q", got, tc.use)
			}
			if rule := a.Rule(); rule == nil || rule.Kind() != "automatic" || !rule.Report().Complete {
				t.Errorf("rule = %v; want complete automatic rule", rule)
			}
			if got := a.StatusLabel(); got != "At farm" {
				t.Errorf("status label = %q; want At farm", got)
			}
			if got := npc.WanderRadius(); got != FarmWanderRadius {
				t.Errorf("wander radius = %v; want %v", got, FarmWanderRadius)
			}
			if npc.Moving() || npc.Activated() {
				t.Errorf("fresh Moving/Activated = %v/%v; want false/false", npc.Moving(), npc.Activated())
			}
			if got := len(npc.Skills()); got != 0 {
				t.Errorf("skills = %d; want 0", got)
			}
			if got := npc.MaxSpeed(); got != 0 {
				t.Errorf("max speed = %d; want 0", got)
			}
			img := npc.Image()
			if img == nil {
				t.Fatal("Image() = nil; want idle sprite")
			}
			if b := img.Bounds(); b.Dx() != tc.wantFrame || b.Dy() != tc.wantFrame {
				t.Errorf("frame = %dx%d; want %dx%d", b.Dx(), b.Dy(), tc.wantFrame, tc.wantFrame)
			}
			if got := npc.CallPrompt(player); got != "" {
				t.Errorf("CallPrompt = %q; want empty", got)
			}
			if got := npc.Hint(player); got != "" {
				t.Errorf("Hint = %q; want empty", got)
			}
			if got := npc.Interaction().CompanionPrompt(player); got != tc.wantPrompt {
				t.Errorf("CompanionPrompt = %q; want %q", got, tc.wantPrompt)
			}
			// Captured farm animals have no capture prompt or approach/capture hooks.
			npc.SetOnApproach(func() { t.Error("SetOnApproach invoked") })
			npc.SetOnCapture(func() { t.Error("SetOnCapture invoked") })
			if got := npc.Interaction().CapturePrompt(player); got != "" {
				t.Errorf("CapturePrompt = %q; want empty", got)
			}
		})
	}
}

func TestNewFarmAnimalNPCUnknownKindErrors(t *testing.T) {
	ctx := newFarmTestContext(t)
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	for _, kind := range []string{"", "deer"} {
		npc, err := NewFarmAnimalNPC(ctx, cfg, FarmAnimalConfig{
			ID: "deer_0", Kind: kind, Use: animals.UseMount, Location: "hub", X: 10, Y: 10,
		}, nil)
		if err == nil || npc != nil {
			t.Errorf("NewFarmAnimalNPC(kind=%q) = (%v,%v); want nil,error", kind, npc, err)
		}
	}
}

func TestFarmAnimalNPCWandersDeterministicallyInsideRadius(t *testing.T) {
	ctx := newFarmTestContext(t)
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	spec := FarmAnimalConfig{
		ID: "cow_0", Name: "cow", Kind: "cow", Use: animals.UseMount, Location: "hub", X: 600, Y: 600,
	}
	first, err := NewFarmAnimalNPC(ctx, cfg, spec, nil)
	if err != nil {
		t.Fatalf("NewFarmAnimalNPC(first): %v", err)
	}
	second, err := NewFarmAnimalNPC(ctx, cfg, spec, nil)
	if err != nil {
		t.Fatalf("NewFarmAnimalNPC(second): %v", err)
	}
	homeX, homeY := footAnchor(first)
	world := space.NewSpace()
	world.SetTilemapDimensionsProvider(stubDimensions{w: 4096, h: 4096})

	startX, startY := first.GetPositionMin()
	var moved, walked, rested, walkingState bool
	for frame := range 600 {
		if err := first.Update(world); err != nil {
			t.Fatalf("first.Update frame %d: %v", frame, err)
		}
		if err := second.Update(world); err != nil {
			t.Fatalf("second.Update frame %d: %v", frame, err)
		}
		fx, fy := first.GetPositionMin()
		sx, sy := second.GetPositionMin()
		if fx != sx || fy != sy || first.Moving() != second.Moving() || first.timer != second.timer {
			t.Fatalf("frame %d diverged: first (%d,%d moving=%v timer=%d) second (%d,%d moving=%v timer=%d)",
				frame, fx, fy, first.Moving(), first.timer, sx, sy, second.Moving(), second.timer)
		}
		if fx != startX || fy != startY {
			moved = true
		}
		if first.Moving() {
			walked = true
		} else {
			rested = true
		}
		if first.State() == actors.Walking {
			walkingState = true
		}
		ax, ay := footAnchor(first)
		if dist := math.Hypot(float64(ax-homeX), float64(ay-homeY)); dist > FarmWanderRadius+2 {
			t.Fatalf("frame %d distance from home = %.1f; want <= %v", frame, dist, FarmWanderRadius+2)
		}
	}
	if !moved || !walked || !rested {
		t.Errorf("moved/walked/rested = %v/%v/%v; want all true", moved, walked, rested)
	}
	if !walkingState {
		t.Error("state never became Walking; motion must drive the walk animation")
	}
}

type farmBoundsDimensions struct {
	width, height int
}

func (d farmBoundsDimensions) GetTilemapWidth() int  { return d.width }
func (d farmBoundsDimensions) GetTilemapHeight() int { return d.height }
func (d farmBoundsDimensions) GetCameraBounds() (image.Rectangle, bool) {
	return image.Rectangle{}, false
}

func TestFarmAnimalNPCClampsToTilemapBounds(t *testing.T) {
	ctx := newFarmTestContext(t)
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	npc, err := NewFarmAnimalNPC(ctx, cfg, FarmAnimalConfig{
		ID: "cow_0", Name: "cow", Kind: "cow", Use: animals.UseMount, Location: "hub", X: 10, Y: 10,
	}, nil)
	if err != nil {
		t.Fatalf("NewFarmAnimalNPC: %v", err)
	}
	world := space.NewSpace()
	world.SetTilemapDimensionsProvider(farmBoundsDimensions{width: 400, height: 400})
	npc.SetPosition(-100, -100)
	npc.clampInSpace(world)
	x, y := npc.GetPositionMin()
	if x != 0 || y != 0 {
		t.Errorf("low clamp position = (%d,%d); want (0,0)", x, y)
	}
	shape := npc.GetShape()
	npc.SetPosition(1000, 1000)
	npc.clampInSpace(world)
	x, y = npc.GetPositionMin()
	if wantX, wantY := 400-shape.Width(), 400-shape.Height(); x != wantX || y != wantY {
		t.Errorf("high clamp position = (%d,%d); want (%d,%d)", x, y, wantX, wantY)
	}
}

func TestFarmAnimalNPCActivationHeldKeyAndCallbackOnce(t *testing.T) {
	ctx := newFarmTestContext(t)
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	_ = newFarmTestPlayer(t, ctx, cfg, 200, 200)
	store := newCowTestStore()
	store.captured["dog_0"] = true

	held := true
	oldReader := input.CommandsReader
	input.CommandsReader = func() input.PlayerCommands {
		return input.PlayerCommands{CompanionAction: held}
	}
	t.Cleanup(func() { input.CommandsReader = oldReader })

	npc, err := NewFarmAnimalNPC(ctx, cfg, FarmAnimalConfig{
		ID: "dog_0", Name: "dog", Kind: "dog", Use: animals.UseCompanion,
		Location: "hub", X: 200, Y: 200,
	}, store)
	if err != nil {
		t.Fatalf("NewFarmAnimalNPC: %v", err)
	}
	activated, frames := 0, 0
	npc.SetOnActivated(func() { activated++ })
	npc.SetOnFrame(func(bodycontract.Collidable) { frames++ })
	world := newTestWorld()

	// C held at construction is latched by SyncInputState and must not activate.
	if err := npc.Update(world); err != nil {
		t.Fatalf("Update held C: %v", err)
	}
	if npc.Activated() || activated != 0 || store.active["dog_0"] {
		t.Fatalf("held C activated farm animal: activated=%v callback=%d active=%v",
			npc.Activated(), activated, store.active["dog_0"])
	}
	if frames != 1 {
		t.Errorf("onFrame count after held C = %d; want 1", frames)
	}

	// Release, then press C: one activation callback and the body stops.
	held = false
	if err := npc.Update(world); err != nil {
		t.Fatalf("Update release C: %v", err)
	}
	startX, startY := npc.GetPosition16()
	held = true
	if err := npc.Update(world); err != nil {
		t.Fatalf("Update press C: %v", err)
	}
	if !npc.Activated() || activated != 1 || !store.active["dog_0"] {
		t.Fatalf("press C activation: activated=%v callback=%d active=%v; want true/1/true",
			npc.Activated(), activated, store.active["dog_0"])
	}
	if npc.Moving() {
		t.Error("activated farm animal Moving() = true; want false")
	}
	if vx, vy := npc.Velocity(); vx != 0 || vy != 0 {
		t.Errorf("activated velocity = (%d,%d); want zero", vx, vy)
	}
	if x, y := npc.GetPosition16(); x != startX || y != startY {
		t.Errorf("activated farm animal moved from (%d,%d) to (%d,%d); want halted",
			startX, startY, x, y)
	}
	if got := npc.Interaction().CompanionPrompt(nil); got != "" {
		t.Errorf("CompanionPrompt(nil) = %q; want empty", got)
	}

	// Held and repeated presses never fire the callback again.
	for range 3 {
		if err := npc.Update(world); err != nil {
			t.Fatalf("Update after activation: %v", err)
		}
	}
	if activated != 1 {
		t.Errorf("activation callback count = %d; want 1", activated)
	}
}

func TestFarmAnimalNPCUseNoneIgnoresCompanionAction(t *testing.T) {
	ctx := newFarmTestContext(t)
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	_ = newFarmTestPlayer(t, ctx, cfg, 200, 200)
	store := newCowTestStore()
	store.captured["cow_0"] = true
	cmds := input.PlayerCommands{}
	oldReader := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = oldReader })
	input.CommandsReader = func() input.PlayerCommands { return cmds }

	npc, err := NewFarmAnimalNPC(ctx, cfg, FarmAnimalConfig{
		ID: "cow_0", Name: "cow", Kind: "cow", Use: animals.UseNone,
		Location: "hub", X: 200, Y: 200,
	}, store)
	if err != nil {
		t.Fatalf("NewFarmAnimalNPC: %v", err)
	}
	activated := 0
	npc.SetOnActivated(func() { activated++ })
	world := newTestWorld()
	if err := npc.Update(world); err != nil {
		t.Fatalf("Update release: %v", err)
	}
	cmds.CompanionAction = true
	for range 3 {
		if err := npc.Update(world); err != nil {
			t.Fatalf("Update C UseNone: %v", err)
		}
	}
	if npc.Activated() || activated != 0 || store.active["cow_0"] {
		t.Errorf("UseNone farm animal activated: activated=%v callback=%d active=%v",
			npc.Activated(), activated, store.active["cow_0"])
	}
}

func TestFarmAnimalNPCNilSafety(t *testing.T) {
	var npc *FarmAnimalNPC
	if npc.Animal() != nil || npc.Interaction() != nil {
		t.Error("nil farm animal Animal/Interaction not nil")
	}
	npc.SetOnActivated(func() {})
	npc.SetOnFrame(func(bodycontract.Collidable) {})
	npc.SetOnApproach(func() {})
	npc.SetOnCapture(func() {})
	if npc.CallPrompt(nil) != "" || npc.Hint(nil) != "" {
		t.Error("nil farm animal prompts should be empty")
	}
	if npc.WanderRadius() != 0 || npc.Moving() || npc.Activated() {
		t.Error("nil farm animal state queries should be zero/false")
	}
	if err := npc.Update(nil); err != nil {
		t.Errorf("nil farm animal Update: %v", err)
	}
}
