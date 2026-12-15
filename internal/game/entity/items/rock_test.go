package gameitems

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
)

func TestNewRockItem(t *testing.T) {
	ctx := newTestCtx()

	rock, err := NewRockItem(ctx, 100, 100, "rock-1", nil)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}

	if rock.ID() != "rock-1" {
		t.Errorf("ID = %q; want rock-1", rock.ID())
	}
	if rock.State() != items.Idle {
		t.Errorf("state = %v; want idle", rock.State())
	}
	if !rock.IsObstructive() {
		t.Error("rock must block the path")
	}
	if rock.IsRemoved() {
		t.Error("a new rock must not be removed")
	}
	if rock.Hits() != 0 {
		t.Errorf("hits = %d; want 0", rock.Hits())
	}
	if rock.Materials() == nil {
		t.Error("rock must get a material counter")
	}
}

func TestRockItemSpriteSheetsMatchBodyRect(t *testing.T) {
	ctx := newTestCtx()

	rock, err := NewRockItem(ctx, 0, 0, "rock-sheets", nil)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}

	width := rock.Position().Dx()
	height := rock.Position().Dy()
	for name, state := range map[string]items.ItemStateEnum{
		"idle":    items.Idle,
		"cracked": RockCracked,
		"reduced": RockReduced,
		"broken":  RockBroken,
	} {
		sprite := rock.GetSpriteByState(state)
		if sprite == nil || sprite.Image == nil {
			t.Fatalf("%s sprite not loaded", name)
		}
		if got := sprite.Image.Bounds().Dx(); got%width != 0 {
			t.Errorf("%s sheet width %d is not a multiple of the frame width %d", name, got, width)
		}
		if got := sprite.Image.Bounds().Dy(); got != height {
			t.Errorf("%s sheet height %d; want %d", name, got, height)
		}
	}
}

func TestRockItemHitsChangeAspectAndGrantStone(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()

	rock, err := NewRockItem(ctx, 100, 100, "rock-hit", materials)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}
	if rock.Materials() != materials {
		t.Error("rock must grant stone to the shared materials counter")
	}

	player := &mocks.MockActor{Id: "player"}
	ctx.ActorManager.Register(player)

	// First contact cracks the rock and collects one stone.
	rock.OnTouch(player)
	if rock.Hits() != 1 {
		t.Fatalf("hits = %d after one touch; want 1", rock.Hits())
	}
	if rock.State() != RockCracked {
		t.Errorf("state = %v; want cracked", rock.State())
	}
	if materials.Stone() != RockStonePerHit {
		t.Errorf("stone = %d after one hit; want %d", materials.Stone(), RockStonePerHit)
	}

	// Touching again during the cooldown must not hit.
	rock.OnTouch(player)
	if rock.Hits() != 1 {
		t.Errorf("hits = %d during cooldown; want 1", rock.Hits())
	}
	if materials.Stone() != RockStonePerHit {
		t.Errorf("stone = %d during cooldown; want %d", materials.Stone(), RockStonePerHit)
	}

	// The second hit reduces the rock to its small stage.
	rock.cooldown = 0
	rock.OnTouch(player)
	if rock.Hits() != 2 {
		t.Fatalf("hits = %d after two touches; want 2", rock.Hits())
	}
	if rock.State() != RockReduced {
		t.Errorf("state = %v; want reduced", rock.State())
	}
	if materials.Stone() != 2*RockStonePerHit {
		t.Errorf("stone = %d after two hits; want %d", materials.Stone(), 2*RockStonePerHit)
	}

	// The last hit breaks the rock and collects the final stone.
	rock.cooldown = 0
	rock.OnTouch(player)
	if rock.Hits() != RockHitsNeeded {
		t.Fatalf("hits = %d; want %d", rock.Hits(), RockHitsNeeded)
	}
	if rock.State() != RockBroken {
		t.Errorf("state = %v; want broken", rock.State())
	}
	if materials.Stone() != RockHitsNeeded*RockStonePerHit {
		t.Errorf("stone = %d; want %d", materials.Stone(), RockHitsNeeded*RockStonePerHit)
	}
}

func TestRockItemIgnoresOtherBodiesAndBrokenRocks(t *testing.T) {
	ctx := newTestCtx()
	rock, err := NewRockItem(ctx, 100, 100, "rock-other", nil)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}

	player := &mocks.MockActor{Id: "player"}
	ctx.ActorManager.Register(player)
	other := &mocks.MockActor{Id: "cow"}

	rock.OnTouch(other)
	if rock.Hits() != 0 {
		t.Errorf("hits = %d after a non-player touch; want 0", rock.Hits())
	}

	// A context without an actor manager must not panic.
	bareCtx := &app.AppContext{Assets: os.DirFS(".")}
	bare, err := NewRockItem(bareCtx, 0, 0, "rock-bare", nil)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}
	bare.OnTouch(player)
	if bare.Hits() != 0 {
		t.Errorf("hits = %d without an actor manager; want 0", bare.Hits())
	}

	// A broken rock ignores contacts even after the cooldown ends.
	rock.setState(RockBroken)
	rock.cooldown = 0
	rock.OnTouch(player)
	if rock.Hits() != 0 {
		t.Errorf("hits = %d on a broken rock; want 0", rock.Hits())
	}

	// A removed rock ignores contacts.
	rock.SetRemoved(true)
	rock.setState(items.Idle)
	rock.OnTouch(player)
	if rock.Hits() != 0 {
		t.Errorf("hits = %d after removal; want 0", rock.Hits())
	}
}

func TestRockItemRemovesItselfWhenBroken(t *testing.T) {
	ctx := newTestCtx()
	rock, err := NewRockItem(ctx, 100, 100, "rock-break", nil)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}

	rock.setState(RockBroken)

	// The break sheet is 6 frames at frame rate 4, so 24 updates finish it.
	for i := 0; i < 23; i++ {
		if err := rock.Update(nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	if rock.IsRemoved() {
		t.Fatal("rock must stay during its break animation")
	}
	if err := rock.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !rock.IsRemoved() {
		t.Error("broken rock must remove itself after the break animation")
	}
}

func TestMaterialsCountsStone(t *testing.T) {
	m := NewMaterials()
	m.AddStone(2)
	m.AddStone(0)
	m.AddStone(-3)
	if got := m.Stone(); got != 2 {
		t.Errorf("Stone() = %d; want 2", got)
	}

	var nilMaterials *Materials
	nilMaterials.AddStone(1)
	if got := nilMaterials.Stone(); got != 0 {
		t.Errorf("nil Stone() = %d; want 0", got)
	}
}

func TestInitItemMapHasRockAndSharesMaterials(t *testing.T) {
	ctx := newTestCtx()
	ctx.Assets = os.DirFS(".")

	m := InitItemMap(ctx)
	rockFactory, ok := m[RockType]
	if !ok {
		t.Fatal("RockType missing from ItemMap")
	}

	rock, ok := rockFactory(0, 0, "rock-map").(*RockItem)
	if !ok {
		t.Fatalf("rock factory returned %T; want *RockItem", rock)
	}
	treeFactory, ok := m[TreeType]
	if !ok {
		t.Fatal("TreeType missing from ItemMap")
	}
	tree, ok := treeFactory(0, 0, "tree-map").(*TreeItem)
	if !ok {
		t.Fatalf("tree factory returned %T; want *TreeItem", tree)
	}
	if rock.Materials() != tree.Materials() {
		t.Error("map resource nodes must share one materials counter")
	}
}
