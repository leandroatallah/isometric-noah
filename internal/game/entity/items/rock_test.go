package gameitems

import (
	"os"
	"testing"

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
	if got := rock.InteractionPrompt(); got != "Mine rock" {
		t.Errorf("InteractionPrompt() = %q; want %q", got, "Mine rock")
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

func TestRockItemInteractHitsDropStoneCollectibleOnBreak(t *testing.T) {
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
	player.SetPosition(110, 110)
	ctx.ActorManager.Register(player)

	// Collision contact alone must not mine: harvesting uses the interact key.
	rock.OnTouch(player)
	if rock.Hits() != 0 {
		t.Fatalf("hits = %d after collision touch; want 0", rock.Hits())
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d after collision touch; want 0", materials.Stone())
	}

	// First interact cracks the rock without granting stone.
	rock.Interact(player)
	if rock.Hits() != 1 {
		t.Fatalf("hits = %d after one interact; want 1", rock.Hits())
	}
	if rock.State() != RockCracked {
		t.Errorf("state = %v; want cracked", rock.State())
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d after first hit; want 0", materials.Stone())
	}

	// Interacting again during the cooldown must not hit.
	rock.Interact(player)
	if rock.Hits() != 1 {
		t.Errorf("hits = %d during cooldown; want 1", rock.Hits())
	}

	// The second hit reduces the rock to its small stage; still no stone.
	rock.cooldown = 0
	rock.Interact(player)
	if rock.Hits() != 2 {
		t.Fatalf("hits = %d after two interacts; want 2", rock.Hits())
	}
	if rock.State() != RockReduced {
		t.Errorf("state = %v; want reduced", rock.State())
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d after second hit; want 0", materials.Stone())
	}

	// The last hit breaks the rock and drops a stone collectible, but stone
	// waits until the player picks it up.
	rock.cooldown = 0
	rock.Interact(player)
	if rock.Hits() != RockHitsNeeded {
		t.Fatalf("hits = %d; want %d", rock.Hits(), RockHitsNeeded)
	}
	if rock.State() != RockBroken {
		t.Errorf("state = %v; want broken", rock.State())
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d on break; want 0 until pickup", materials.Stone())
	}
	drops := rock.Drops()
	if len(drops) < 1 || len(drops) > 2 {
		t.Fatalf("drops = %d; want 1 or 2 stone collectibles", len(drops))
	}
	for _, drop := range drops {
		if drop.Kind() != CollectibleStone {
			t.Errorf("drop kind = %v; want stone", drop.Kind())
		}
		if drop.Materials() != materials {
			t.Error("drop must grant to the shared materials counter")
		}
	}

	// A broken rock ignores interact even after the cooldown ends.
	rock.cooldown = 0
	rock.Interact(player)
	if rock.Hits() != RockHitsNeeded {
		t.Errorf("hits = %d on a broken rock; want %d", rock.Hits(), RockHitsNeeded)
	}

	// The break sheet is 6 frames at frame rate 4, so 24 updates finish it.
	for i := 0; i < 23; i++ {
		if err := rock.Update(nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	if rock.IsRemoved() {
		t.Fatal("rock must stay during its break animation")
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d during break animation; want 0", materials.Stone())
	}

	if err := rock.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !rock.IsRemoved() {
		t.Error("broken rock must remove itself after the break animation")
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d on removal; want 0 until pickup", materials.Stone())
	}

	// Further updates must not create another drop.
	before := len(rock.Drops())
	if err := rock.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := len(rock.Drops()); got != before {
		t.Errorf("drops after extra update = %d; want %d", got, before)
	}
}

func TestRockItemInteractRequiresProximityAndLiveRock(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()
	rock, err := NewRockItem(ctx, 100, 100, "rock-other", materials)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}

	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)
	if !rock.CanInteract(player) {
		t.Error("rock must be interactable when the player is adjacent")
	}

	far := &mocks.MockActor{Id: "far"}
	far.SetPosition(2000, 2000)
	if rock.CanInteract(far) {
		t.Error("rock must not be interactable from far away")
	}
	rock.Interact(far)
	if rock.Hits() != 0 {
		t.Errorf("hits = %d after out-of-range interact; want 0", rock.Hits())
	}

	if rock.CanInteract(nil) {
		t.Error("rock must not be interactable with a nil player")
	}
	rock.Interact(nil)

	// A broken rock ignores interaction.
	rock.setState(RockBroken)
	if rock.CanInteract(player) {
		t.Error("broken rock must not be interactable")
	}
	rock.cooldown = 0
	rock.Interact(player)
	if rock.Hits() != 0 {
		t.Errorf("hits = %d on a broken rock; want 0", rock.Hits())
	}

	// A removed rock ignores interaction even if its state is reset.
	rock.setState(items.Idle)
	rock.SetRemoved(true)
	if rock.CanInteract(player) {
		t.Error("removed rock must not be interactable")
	}
	rock.cooldown = 0
	rock.Interact(player)
	if rock.Hits() != 0 {
		t.Errorf("hits = %d after removal; want 0", rock.Hits())
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d from ignored interactions; want 0", materials.Stone())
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

func TestRockCanStillBeMinedWhenStoneRequirementIsMet(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()
	materials.SetLimits(-1, 0)
	rock, err := NewRockItem(ctx, 100, 100, "rock-full", materials)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)

	if got := rock.InteractionPrompt(); got != "Mine rock" {
		t.Errorf("prompt = %q; want Mine rock", got)
	}
	if !rock.CanInteract(player) {
		t.Error("rock must stay interactable in range when stone is full")
	}
	for i := 0; i < RockHitsNeeded; i++ {
		rock.cooldown = 0
		rock.Interact(player)
	}
	if rock.Hits() != RockHitsNeeded {
		t.Errorf("hits = %d when stone is full; want %d", rock.Hits(), RockHitsNeeded)
	}
	if rock.State() != RockBroken {
		t.Errorf("state = %v when stone is full; want broken", rock.State())
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d when stone is full; want 0 (cap blocks the grant)", materials.Stone())
	}
}
