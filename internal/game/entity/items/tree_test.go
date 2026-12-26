package gameitems

import (
	"image"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
)

func TestNewTreeItem(t *testing.T) {
	ctx := newTestCtx()

	tree, err := NewTreeItem(ctx, 100, 100, "tree-1", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}

	if tree.ID() != "tree-1" {
		t.Errorf("ID = %q; want tree-1", tree.ID())
	}
	if tree.State() != items.Idle {
		t.Errorf("state = %v; want idle", tree.State())
	}
	if !tree.IsObstructive() {
		t.Error("tree must block the path")
	}
	if tree.IsRemoved() {
		t.Error("a new tree must not be removed")
	}
	if tree.Materials() == nil {
		t.Error("tree must get a material counter")
	}
	if got := tree.InteractionPrompt(); got != "Chop tree" {
		t.Errorf("InteractionPrompt() = %q; want %q", got, "Chop tree")
	}
}

func TestTreeItemSpriteSheetsMatchBodyRect(t *testing.T) {
	ctx := newTestCtx()

	tree, err := NewTreeItem(ctx, 0, 0, "tree-sheets", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}

	width := tree.Position().Dx()
	for name, state := range map[string]items.ItemStateEnum{
		"idle": items.Idle,
		"chop": Chopping,
		"fall": Felled,
	} {
		sprite := tree.GetSpriteByState(state)
		if sprite == nil || sprite.Image == nil {
			t.Fatalf("%s sprite not loaded", name)
		}
		if got := sprite.Image.Bounds().Dx(); got%width != 0 {
			t.Errorf("%s sheet width %d is not a multiple of the frame width %d", name, got, width)
		}
	}
}

func TestTreeItemInteractChopsFallsAndGrantsWood(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()

	tree, err := NewTreeItem(ctx, 100, 100, "tree-chop", materials)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}

	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)
	ctx.ActorManager.Register(player)

	// Collision contact alone must not chop: harvesting uses the interact key.
	tree.OnTouch(player)
	if tree.Chops() != 0 {
		t.Fatalf("chops = %d after collision touch; want 0", tree.Chops())
	}

	// First interact chops once and starts the shake.
	tree.Interact(player)
	if tree.Chops() != 1 {
		t.Fatalf("chops = %d after one interact; want 1", tree.Chops())
	}
	if tree.State() != Chopping {
		t.Errorf("state = %v; want chopping", tree.State())
	}
	if materials.Wood() != 0 {
		t.Errorf("wood = %d after one chop; want 0", materials.Wood())
	}

	// Interacting again during the cooldown must not chop.
	tree.Interact(player)
	if tree.Chops() != 1 {
		t.Errorf("chops = %d during cooldown; want 1", tree.Chops())
	}

	// Wait out the cooldown, then land the remaining chops.
	for i := 1; i < TreeChopsNeeded; i++ {
		tree.cooldown = 0
		tree.Interact(player)
	}

	if tree.Chops() != TreeChopsNeeded {
		t.Fatalf("chops = %d; want %d", tree.Chops(), TreeChopsNeeded)
	}
	if tree.State() != Felled {
		t.Errorf("state = %v; want felled", tree.State())
	}
	if materials.Wood() != 0 {
		t.Errorf("wood = %d before pickup; want 0", materials.Wood())
	}
	drops := tree.Drops()
	if len(drops) < 1 || len(drops) > 2 {
		t.Fatalf("drops = %d; want 1 or 2 wood collectibles", len(drops))
	}
	for _, drop := range drops {
		if drop.Kind() != CollectibleWood {
			t.Errorf("drop kind = %v; want wood", drop.Kind())
		}
		if drop.Materials() != materials {
			t.Error("drop must grant to the shared materials counter")
		}
	}
}

func TestTreeItemInteractRequiresProximityAndLiveTree(t *testing.T) {
	ctx := newTestCtx()
	tree, err := NewTreeItem(ctx, 100, 100, "tree-other", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}

	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)
	if !tree.CanInteract(player) {
		t.Error("tree must be interactable when the player is adjacent")
	}

	far := &mocks.MockActor{Id: "far"}
	far.SetPosition(2000, 2000)
	if tree.CanInteract(far) {
		t.Error("tree must not be interactable from far away")
	}
	tree.Interact(far)
	if tree.Chops() != 0 {
		t.Errorf("chops = %d after out-of-range interact; want 0", tree.Chops())
	}

	if tree.CanInteract(nil) {
		t.Error("tree must not be interactable with a nil player")
	}
	tree.Interact(nil)

	// A removed tree ignores interaction.
	tree.SetRemoved(true)
	if tree.CanInteract(player) {
		t.Error("removed tree must not be interactable")
	}
	tree.Interact(player)
	if tree.Chops() != 0 {
		t.Errorf("chops = %d after removal; want 0", tree.Chops())
	}
}

func TestTreeItemRemovesItselfWhenFallen(t *testing.T) {
	ctx := newTestCtx()
	tree, err := NewTreeItem(ctx, 100, 100, "tree-fall", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}

	tree.setState(Felled)

	// The fall sheet is 6 frames at frame rate 4, so 24 updates finish it.
	for i := 0; i < 24; i++ {
		if err := tree.Update(nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	if !tree.IsRemoved() {
		t.Error("fallen tree must remove itself")
	}
}

func TestMaterialsCountsWood(t *testing.T) {
	m := NewMaterials()
	m.AddWood(2)
	m.AddWood(0)
	m.AddWood(-3)
	if got := m.Wood(); got != 2 {
		t.Errorf("Wood() = %d; want 2", got)
	}

	var nilMaterials *Materials
	nilMaterials.AddWood(1)
	if got := nilMaterials.Wood(); got != 0 {
		t.Errorf("nil Wood() = %d; want 0", got)
	}
}

func TestInitItemMapHasTree(t *testing.T) {
	ctx := newTestCtx()
	ctx.Assets = os.DirFS(".")

	m := InitItemMap(ctx)
	if _, ok := m[TreeType]; !ok {
		t.Fatal("TreeType missing from ItemMap")
	}
}

func TestTreeChopShakeReturnsToIdle(t *testing.T) {
	ctx := newTestCtx()
	tree, err := NewTreeItem(ctx, 100, 100, "tree-shake", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)
	tree.Interact(player)
	if tree.State() != Chopping {
		t.Fatalf("state after chop = %v; want chopping", tree.State())
	}

	for i := 0; i < 15; i++ {
		if err := tree.Update(nil); err != nil {
			t.Fatalf("Update %d: %v", i, err)
		}
	}
	if tree.State() != Chopping {
		t.Fatalf("state at frame 15 = %v; want still chopping during shake", tree.State())
	}
	if err := tree.Update(nil); err != nil {
		t.Fatalf("Update 16: %v", err)
	}
	if tree.State() != items.Idle {
		t.Errorf("state after chop animation = %v; want idle (shake must stop)", tree.State())
	}
	if tree.IsRemoved() {
		t.Error("tree removed after a single chop; want alive")
	}
}

func TestTreeCanStillBeFelledWhenWoodRequirementIsMet(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()
	materials.SetLimits(0, -1)
	tree, err := NewTreeItem(ctx, 100, 100, "tree-full", materials)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)

	if got := tree.InteractionPrompt(); got != "Chop tree" {
		t.Errorf("prompt = %q; want Chop tree", got)
	}
	if !tree.CanInteract(player) {
		t.Error("tree must stay interactable in range when wood is full")
	}
	for i := 0; i < TreeChopsNeeded; i++ {
		tree.cooldown = 0
		tree.Interact(player)
	}
	if tree.Chops() != TreeChopsNeeded {
		t.Errorf("chops = %d when wood is full; want %d", tree.Chops(), TreeChopsNeeded)
	}
	if tree.State() != Felled {
		t.Errorf("state = %v when wood is full; want felled", tree.State())
	}
	if materials.Wood() != 0 {
		t.Errorf("wood = %d when wood is full; want 0 (cap blocks the grant)", materials.Wood())
	}
}

func TestNewTreeAreaItemSpawnsTreesInsideRect(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()

	area, err := NewTreeAreaItem(ctx, 100, 100, 600, 300, "patch", materials)
	if err != nil {
		t.Fatalf("NewTreeAreaItem: %v", err)
	}

	if got := len(area.Trees()); got <= 1 {
		t.Fatalf("trees = %d; want multiple trees", got)
	}
	if got := len(area.Items()); got != len(area.Trees()) {
		t.Errorf("Items() = %d; want %d", got, len(area.Trees()))
	}
	if got := area.Rect(); got != image.Rect(100, 100, 700, 400) {
		t.Errorf("Rect() = %v; want (100,100)-(700,400)", got)
	}

	seen := map[string]bool{}
	for _, tree := range area.Trees() {
		if !tree.Position().In(area.Rect()) {
			t.Errorf("tree %q position %v is outside area %v", tree.ID(), tree.Position(), area.Rect())
		}
		if tree.Materials() != materials {
			t.Errorf("tree %q does not share the materials counter", tree.ID())
		}
		if seen[tree.ID()] {
			t.Errorf("duplicate tree id %q", tree.ID())
		}
		seen[tree.ID()] = true
	}
}

func TestNewTreeAreaItemEmptyRectSpawnsNoTrees(t *testing.T) {
	ctx := newTestCtx()

	area, err := NewTreeAreaItem(ctx, 100, 100, 0, 0, "empty", nil)
	if err != nil {
		t.Fatalf("NewTreeAreaItem: %v", err)
	}
	if got := len(area.Trees()); got != 0 {
		t.Errorf("trees = %d; want 0", got)
	}
}

func TestNewTreeAreaItemReturnsAssetError(t *testing.T) {
	ctx := newTestCtx()
	ctx.Assets = os.DirFS("missing-assets-dir")

	if _, err := NewTreeAreaItem(ctx, 0, 0, 400, 400, "bad", nil); err == nil {
		t.Fatal("NewTreeAreaItem with missing assets should return an error")
	}
}

func TestInitItemAreaMapHasTreeArea(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()

	m := InitItemAreaMapWithMaterials(ctx, materials)
	areaFactory, ok := m[TreeAreaType]
	if !ok {
		t.Fatal("TreeAreaType missing from ItemAreaMap")
	}

	spawned := areaFactory(0, 0, 600, 300, "patch")
	if len(spawned) <= 1 {
		t.Fatalf("area factory spawned %d items; want multiple trees", len(spawned))
	}
	for _, item := range spawned {
		tree, ok := item.(*TreeItem)
		if !ok {
			t.Fatalf("area factory returned %T; want *TreeItem", item)
		}
		if tree.Materials() != materials {
			t.Error("area trees must share the supplied materials counter")
		}
	}
}
