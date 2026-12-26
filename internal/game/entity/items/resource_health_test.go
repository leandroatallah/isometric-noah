package gameitems

import (
	"math"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
)

func TestTreeHealthBarAppearsOnHitAndHidesAfterDelay(t *testing.T) {
	ctx := newTestCtx()
	tree, err := NewTreeItem(ctx, 100, 100, "tree-health", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)

	if ratio, visible := tree.ResourceHealth(); visible || ratio != 0 {
		t.Fatalf("before any hit: ratio=%v visible=%v; want hidden", ratio, visible)
	}

	tree.Interact(player)
	ratio, visible := tree.ResourceHealth()
	if !visible {
		t.Fatal("health bar must appear after the first chop")
	}
	if math.Abs(ratio-2.0/3.0) > 1e-6 {
		t.Errorf("ratio after one chop = %v; want 2/3", ratio)
	}

	for i := 0; i < ResourceHealthVisibleFrames-1; i++ {
		if err := tree.Update(nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	if _, visible := tree.ResourceHealth(); !visible {
		t.Fatal("health bar hid before the delay ended")
	}
	if err := tree.Update(nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, visible := tree.ResourceHealth(); visible {
		t.Fatal("health bar must hide after the delay without another hit")
	}

	// A fresh hit shows the bar again with the lower ratio.
	tree.cooldown = 0
	tree.Interact(player)
	ratio, visible = tree.ResourceHealth()
	if !visible || math.Abs(ratio-1.0/3.0) > 1e-6 {
		t.Errorf("after second chop: ratio=%v visible=%v; want 1/3 visible", ratio, visible)
	}

	// Felling the tree hides the bar.
	tree.cooldown = 0
	tree.Interact(player)
	if _, visible := tree.ResourceHealth(); visible {
		t.Error("felled tree must hide its health bar")
	}
}

func TestRockHealthBarAppearsOnHitAndHidesAfterDelay(t *testing.T) {
	ctx := newTestCtx()
	rock, err := NewRockItem(ctx, 100, 100, "rock-health", nil)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}
	player := &mocks.MockActor{Id: "player"}
	player.SetPosition(110, 110)

	if ratio, visible := rock.ResourceHealth(); visible || ratio != 0 {
		t.Fatalf("before any hit: ratio=%v visible=%v; want hidden", ratio, visible)
	}

	rock.Interact(player)
	ratio, visible := rock.ResourceHealth()
	if !visible {
		t.Fatal("health bar must appear after the first hit")
	}
	if math.Abs(ratio-2.0/3.0) > 1e-6 {
		t.Errorf("ratio after one hit = %v; want 2/3", ratio)
	}

	for i := 0; i < ResourceHealthVisibleFrames; i++ {
		if err := rock.Update(nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	if _, visible := rock.ResourceHealth(); visible {
		t.Fatal("health bar must hide after the delay without another hit")
	}

	// A fresh hit shows the bar again with the lower ratio.
	rock.cooldown = 0
	rock.Interact(player)
	ratio, visible = rock.ResourceHealth()
	if !visible || math.Abs(ratio-1.0/3.0) > 1e-6 {
		t.Errorf("after second hit: ratio=%v visible=%v; want 1/3 visible", ratio, visible)
	}

	// Breaking the rock hides the bar.
	rock.cooldown = 0
	rock.Interact(player)
	if _, visible := rock.ResourceHealth(); visible {
		t.Error("broken rock must hide its health bar")
	}
}
