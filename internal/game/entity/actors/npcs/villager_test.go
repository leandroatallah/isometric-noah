package gamenpcs

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func newTestVillager(t *testing.T, dx *mocks.MockDialogueManager) *VillagerNPC {
	t.Helper()
	ctx := &app.AppContext{
		Assets:          os.DirFS(repoRoot(t)),
		ActorManager:    actors.NewManager(),
		Space:           space.NewSpace(),
		DialogueManager: dx,
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	v, err := NewVillagerNPC(ctx, cfg, VillagerConfig{
		ID:    "villager_0",
		X:     120,
		Y:     240,
		Lines: []string{"Hello.", "Keep going."},
	})
	if err != nil {
		t.Fatalf("NewVillagerNPC: %v", err)
	}
	return v
}

func TestLoadVillagerDataAssets(t *testing.T) {
	data, err := LoadVillagerData(os.DirFS(repoRoot(t)), VillagerDataPath)
	if err != nil {
		t.Fatalf("LoadVillagerData: %v", err)
	}
	if len(data.Lines) == 0 {
		t.Fatal("Lines = empty; want default talk lines")
	}
	for _, location := range []string{"hub", "ark_site"} {
		cfg, ok := data.LocationConfig(location)
		if !ok {
			t.Fatalf("location %q missing from data", location)
		}
		if cfg.Min != 0 || cfg.Max != 2 {
			t.Errorf("%s count = %d..%d; want 0..2", location, cfg.Min, cfg.Max)
		}
	}
	if _, ok := data.LocationConfig("forest"); ok {
		t.Error("forest has a villager location config; want none")
	}
}

func TestLoadVillagerDataRejectsMalformed(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{"bad json", "{"},
		{"empty lines", `{"lines":[],"locations":{}}`},
		{"negative min", `{"lines":["hi"],"locations":{"hub":{"min":-1,"max":1}}}`},
		{"min above max", `{"lines":["hi"],"locations":{"hub":{"min":2,"max":1}}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{
				VillagerDataPath: &fstest.MapFile{Data: []byte(tt.raw)},
			}
			if _, err := LoadVillagerData(fsys, VillagerDataPath); err == nil {
				t.Errorf("LoadVillagerData(%s) error = nil; want error", tt.name)
			}
		})
	}
	if _, err := LoadVillagerData(fstest.MapFS{}, VillagerDataPath); err == nil {
		t.Error("LoadVillagerData(missing) error = nil; want error")
	}
}

func TestPickVillagerSpawnsDeterministicAndBounded(t *testing.T) {
	data, err := LoadVillagerData(os.DirFS(repoRoot(t)), VillagerDataPath)
	if err != nil {
		t.Fatalf("LoadVillagerData: %v", err)
	}
	markers := []VillagerSpawnPoint{{X: 10, Y: 20}, {X: 30, Y: 40}, {X: 50, Y: 60}}
	if got := PickVillagerSpawns(data, "forest", markers, 1); got != nil {
		t.Errorf("forest picks = %+v; want nil", got)
	}
	if got := PickVillagerSpawns(data, "hub", nil, 1); got != nil {
		t.Errorf("no-marker picks = %+v; want nil", got)
	}
	// One marker caps the count even when the data allows two.
	if got := PickVillagerSpawns(data, "hub", markers[:1], 1); len(got) > 1 {
		t.Errorf("single-marker picks = %+v; want at most 1", got)
	}

	seenCounts := map[int]bool{}
	for _, location := range []string{"hub", "ark_site"} {
		cfg, _ := data.LocationConfig(location)
		for seed := int64(0); seed < 200; seed++ {
			first := PickVillagerSpawns(data, location, markers, seed)
			second := PickVillagerSpawns(data, location, markers, seed)
			if len(first) != len(second) {
				t.Fatalf("%s seed %d count varies: %d vs %d", location, seed, len(first), len(second))
			}
			if len(first) < cfg.Min || len(first) > cfg.Max {
				t.Fatalf("%s seed %d count = %d; want %d..%d", location, seed, len(first), cfg.Min, cfg.Max)
			}
			seenCounts[len(first)] = true
			unique := map[VillagerSpawnPoint]bool{}
			for i, sp := range first {
				if sp != second[i] {
					t.Errorf("%s seed %d pick %d differs between calls", location, seed, i)
				}
				if unique[sp] {
					t.Errorf("%s seed %d duplicate spawn point %+v", location, seed, sp)
				}
				unique[sp] = true
			}
		}
	}
	if !seenCounts[0] || !seenCounts[2] {
		t.Errorf("counts seen across seeds = %v; want 0 and 2 reachable", seenCounts)
	}
}

func TestNewVillagerNPC(t *testing.T) {
	v := newTestVillager(t, &mocks.MockDialogueManager{})

	if got := v.ID(); got != "villager_0" {
		t.Errorf("ID = %q; want villager_0", got)
	}
	if x, y := v.GetPositionMin(); x != 120 || y != 240 {
		t.Errorf("position = (%d,%d); want (120,240)", x, y)
	}
	if got := v.State(); got != actors.Idle {
		t.Errorf("state = %v; want Idle", got)
	}
	if v.IsObstructive() {
		t.Error("IsObstructive() = true; villager must not block movement")
	}
	if v.MovementModel() == nil {
		t.Error("movement model is nil; wander steering needs it")
	}
	if got := len(v.Skills()); got != 0 {
		t.Errorf("skills = %d; want 0", got)
	}
	if v.Image() == nil {
		t.Error("Image() = nil; want placeholder sprite")
	} else if b := v.Image().Bounds(); b.Dx() != 32 || b.Dy() != 32 {
		t.Errorf("frame = %dx%d; want 32x32", b.Dx(), b.Dy())
	}
	if got := v.InteractionPrompt(); got != VillagerPrompt {
		t.Errorf("prompt = %q; want %q", got, VillagerPrompt)
	}
	if got := v.InteractionPriority(); got <= 0 {
		t.Errorf("priority = %d; want > 0 so exits win", got)
	}
	if got := v.Lines(); len(got) != 2 || got[0] != "Hello." {
		t.Errorf("Lines() = %+v; want configured lines", got)
	}
}

func TestNewVillagerNPCMissingSpriteFails(t *testing.T) {
	ctx := &app.AppContext{
		Assets:       fstest.MapFS{},
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	_, err := NewVillagerNPC(ctx, isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}, VillagerConfig{
		ID: "villager_0",
	})
	if err == nil {
		t.Error("NewVillagerNPC with missing sprite error = nil; want error")
	}
}

func TestVillagerWandersAndRespectsImmobile(t *testing.T) {
	v := newTestVillager(t, &mocks.MockDialogueManager{})
	v.SetRandomSeed(1)
	world := newTestWorld()
	startX, startY := v.GetPositionMin()

	var walked, rested bool
	for range 600 {
		if err := v.Update(world); err != nil {
			t.Fatalf("villager.Update: %v", err)
		}
		if v.Moving() {
			walked = true
		} else {
			rested = true
		}
	}
	if !walked {
		t.Error("villager never walked in 600 frames")
	}
	if !rested {
		t.Error("villager never rested in 600 frames")
	}
	x, y := v.GetPositionMin()
	if x == startX && y == startY {
		t.Error("villager did not move from its spawn point")
	}

	v.SetImmobile(true)
	frozenX, frozenY := v.GetPositionMin()
	for range 60 {
		if err := v.Update(world); err != nil {
			t.Fatalf("villager.Update frozen: %v", err)
		}
	}
	if x, y := v.GetPositionMin(); x != frozenX || y != frozenY {
		t.Errorf("immobile villager moved (%d,%d) -> (%d,%d)", frozenX, frozenY, x, y)
	}
	if v.Moving() {
		t.Error("Moving() = true while immobile")
	}
}

func TestVillagerInteractRangeAndDialogue(t *testing.T) {
	dm := &mocks.MockDialogueManager{}
	v := newTestVillager(t, dm)
	v.SetPosition(120, 240)
	v.RefreshCollisions()

	player := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 32, 32))
	player.SetPosition(120, 240)
	if !v.CanInteract(player) {
		t.Fatal("CanInteract(touching player) = false; want true")
	}
	far := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 32, 32))
	far.SetPosition(2000, 2000)
	if v.CanInteract(far) {
		t.Error("CanInteract(far player) = true; want false")
	}
	if v.CanInteract(nil) {
		t.Error("CanInteract(nil) = true; want false")
	}

	var talked string
	v.onTalk = func(id string) { talked = id }

	v.Interact(far)
	if dm.ShowMessagesCalls != 0 || talked != "" {
		t.Errorf("out-of-range talk called dialogue %d or OnTalk %q; want none", dm.ShowMessagesCalls, talked)
	}

	v.Interact(player)
	if dm.ShowMessagesCalls != 1 {
		t.Fatalf("ShowMessagesCalls = %d; want 1", dm.ShowMessagesCalls)
	}
	if dm.LastPosition != "bottom" {
		t.Errorf("dialogue position = %q; want bottom", dm.LastPosition)
	}
	if len(dm.LastLines) != 2 || dm.LastLines[0] != "Hello." || dm.LastLines[1] != "Keep going." {
		t.Errorf("dialogue lines = %+v; want configured lines", dm.LastLines)
	}
	if talked != "villager_0" {
		t.Errorf("OnTalk id = %q; want villager_0", talked)
	}

	// A basic villager repeats the same lines on every talk.
	v.Interact(player)
	if dm.ShowMessagesCalls != 2 {
		t.Errorf("repeat ShowMessagesCalls = %d; want 2", dm.ShowMessagesCalls)
	}
	if len(dm.LastLines) != 2 || dm.LastLines[0] != "Hello." {
		t.Errorf("repeat lines = %+v; want same lines", dm.LastLines)
	}
}

func TestInitIsometricNpcMapHasVillager(t *testing.T) {
	ctx := &app.AppContext{
		Assets:       os.DirFS(repoRoot(t)),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	npcMap := InitIsometricNpcMap(ctx, isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25})
	factory, ok := npcMap[VillagerNpcType]
	if !ok {
		t.Fatalf("npc map has no factory for %q", VillagerNpcType)
	}
	npc := factory(120, 240, "villager_0")
	if npc == nil {
		t.Fatal("VILLAGER factory returned nil")
	}
	if _, ok := npc.(*VillagerNPC); !ok {
		t.Errorf("VILLAGER factory type = %T; want *VillagerNPC", npc)
	}
}
