package gameitems

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
)

func TestCollectibleCollectedWhenPlayerWalksOnIt(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()
	drop, err := NewWoodCollectible(ctx, 100, 100, "wood-drop", materials)
	if err != nil {
		t.Fatalf("NewWoodCollectible: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(100, 100)
	ctx.ActorManager.RegisterPrimary(player)

	if err := drop.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !drop.IsRemoved() {
		t.Error("pickup must be removed after the player walks onto it")
	}
	if got := materials.Wood(); got != TreeWoodPerLog {
		t.Errorf("wood = %d; want %d", got, TreeWoodPerLog)
	}
}

func TestCollectibleRequiresPlayerMovementWhenDroppedAtFeet(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()
	drop, err := NewWoodCollectible(ctx, 100, 100, "wood-feet", materials)
	if err != nil {
		t.Fatalf("NewWoodCollectible: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(100, 100)
	ctx.ActorManager.RegisterPrimary(player)
	drop.SetPlayerStart(player)

	// Player overlaps the drop but has not moved yet.
	if err := drop.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if drop.IsRemoved() || materials.Wood() != 0 {
		t.Fatal("pickup at the player's feet must wait for the player to move")
	}

	// A small move under the threshold still does not collect.
	player.SetPosition(105, 100)
	if err := drop.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if drop.IsRemoved() || materials.Wood() != 0 {
		t.Fatalf("pickup collected after only 5 px of movement (threshold %v)", CollectibleMoveThreshold)
	}

	// Moving at least the threshold while still overlapping collects.
	player.SetPosition(100+int(CollectibleMoveThreshold), 100)
	if err := drop.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !drop.IsRemoved() {
		t.Error("pickup must collect after the player moves past the threshold on it")
	}
	if got := materials.Wood(); got != TreeWoodPerLog {
		t.Errorf("wood = %d; want %d", got, TreeWoodPerLog)
	}
}

func TestCollectibleNotCollectedWithoutOverlap(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()
	drop, err := NewStoneCollectible(ctx, 100, 100, "stone-far", materials)
	if err != nil {
		t.Fatalf("NewStoneCollectible: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(100, 100)
	ctx.ActorManager.RegisterPrimary(player)
	drop.SetPlayerStart(player)

	player.SetPosition(500, 500)
	if err := drop.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if drop.IsRemoved() || materials.Stone() != 0 {
		t.Error("pickup must not collect while the player is not on it")
	}
}

func TestCollectibleStonePickupGrantsStone(t *testing.T) {
	ctx := newTestCtx()
	materials := NewMaterials()
	drop, err := NewStoneCollectible(ctx, 0, 0, "stone-drop", materials)
	if err != nil {
		t.Fatalf("NewStoneCollectible: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(0, 0)
	ctx.ActorManager.RegisterPrimary(player)

	if err := drop.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !drop.IsRemoved() {
		t.Error("stone pickup must be removed when collected")
	}
	if got := materials.Stone(); got != RockStoneReward {
		t.Errorf("stone = %d; want %d", got, RockStoneReward)
	}
}

func TestCollectibleBounceAnimation(t *testing.T) {
	ctx := newTestCtx()
	drop, err := NewWoodCollectible(ctx, 100, 100, "wood-bounce", NewMaterials())
	if err != nil {
		t.Fatalf("NewWoodCollectible: %v", err)
	}
	if got := drop.Altitude(); got != CollectibleDropAltitude {
		t.Fatalf("initial altitude = %d; want %d", got, CollectibleDropAltitude)
	}

	sawGround := false
	sawBounce := false
	prev := drop.Altitude()
	for i := 0; i < CollectibleBounceFrames; i++ {
		if err := drop.Update(nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
		alt := drop.Altitude()
		if alt == 0 {
			sawGround = true
		}
		if sawGround && alt > 0 {
			sawBounce = true
		}
		if alt > prev+1 {
			// Bounces rise smoothly, never jump above the previous peak.
			if alt > CollectibleDropAltitude {
				t.Errorf("altitude %d exceeded start altitude", alt)
			}
		}
		prev = alt
	}
	if !sawGround {
		t.Error("pickup never reached the ground")
	}
	if !sawBounce {
		t.Error("pickup must bounce back up after hitting the ground")
	}
	if got := drop.Altitude(); got != 0 {
		t.Errorf("altitude after bounce = %d; want 0", got)
	}
}

func TestResourceDropCountIsOneOrTwo(t *testing.T) {
	seen := map[int]bool{}
	for seed := int64(0); seed < 32; seed++ {
		count := ResourceDropCount(seed)
		if count < 1 || count > 2 {
			t.Fatalf("ResourceDropCount(%d) = %d; want 1 or 2", seed, count)
		}
		seen[count] = true
	}
	if !seen[1] || !seen[2] {
		t.Errorf("counts seen = %v; want both 1 and 2 across seeds", seen)
	}
}

func TestBrokenNodesSpawnCollectiblesIntoSpace(t *testing.T) {
	ctx := newTestCtx()
	ctx.Space = space.NewSpace()
	materials := NewMaterials()
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)
	ctx.ActorManager.RegisterPrimary(player)

	tree, err := NewTreeItem(ctx, 100, 100, "tree-drop", materials)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}
	for i := 0; i < TreeChopsNeeded; i++ {
		tree.cooldown = 0
		tree.Interact(player)
	}
	// Keep the player away while drops land.
	player.SetPosition(2000, 2000)
	treeDrops := tree.Drops()
	if len(treeDrops) < 1 || len(treeDrops) > 2 {
		t.Fatalf("tree drops = %d; want 1 or 2", len(treeDrops))
	}
	if materials.Wood() != 0 {
		t.Errorf("wood = %d right after felling; want 0 until pickup", materials.Wood())
	}
	for _, drop := range treeDrops {
		if ctx.Space.Find(drop.ID()) == nil {
			t.Errorf("tree drop %q was not added to the physics space", drop.ID())
		}
		landDrop(t, drop)
		player.SetPosition(drop.Position().Min.X, drop.Position().Min.Y)
		if err := drop.Update(ctx.Space); err != nil {
			t.Fatalf("drop Update: %v", err)
		}
	}
	if got, want := materials.Wood(), len(treeDrops)*TreeWoodPerLog; got != want {
		t.Errorf("wood after pickup = %d; want %d", got, want)
	}

	rock, err := NewRockItem(ctx, 100, 100, "rock-drop", materials)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}
	player.SetPosition(110, 110)
	for i := 0; i < RockHitsNeeded; i++ {
		rock.cooldown = 0
		rock.Interact(player)
	}
	player.SetPosition(2000, 2000)
	rockDrops := rock.Drops()
	if len(rockDrops) < 1 || len(rockDrops) > 2 {
		t.Fatalf("rock drops = %d; want 1 or 2", len(rockDrops))
	}
	if materials.Stone() != 0 {
		t.Errorf("stone = %d right after break; want 0 until pickup", materials.Stone())
	}
	for _, drop := range rockDrops {
		if ctx.Space.Find(drop.ID()) == nil {
			t.Errorf("rock drop %q was not added to the physics space", drop.ID())
		}
		landDrop(t, drop)
		player.SetPosition(drop.Position().Min.X, drop.Position().Min.Y)
		if err := drop.Update(ctx.Space); err != nil {
			t.Fatalf("drop Update: %v", err)
		}
	}
	if got, want := materials.Stone(), len(rockDrops)*RockStoneReward; got != want {
		t.Errorf("stone after pickup = %d; want %d", got, want)
	}
}

func landDrop(t *testing.T, drop *CollectibleItem) {
	t.Helper()
	for i := 0; i < CollectibleBounceFrames; i++ {
		if err := drop.Update(nil); err != nil {
			t.Fatalf("land Drop Update: %v", err)
		}
	}
}
