package gameitems

import (
	"testing"

	contractscombat "github.com/boilerplate/ebiten-template/internal/engine/contracts/combat"
)

func TestResourceItems_IgnoreProjectileDamage(t *testing.T) {
	ctx := newTestCtx()
	rock, err := NewRockItem(ctx, 100, 100, "rock-no-damage", nil)
	if err != nil {
		t.Fatalf("NewRockItem: %v", err)
	}
	tree, err := NewTreeItem(ctx, 100, 100, "tree-no-damage", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}

	for name, item := range map[string]interface{}{
		"rock": rock,
		"tree": tree,
	} {
		passthrough, ok := item.(interface{ IsPassthrough() bool })
		if !ok || !passthrough.IsPassthrough() {
			t.Errorf("%s must be passthrough so projectiles do not interact with it", name)
		}
		if _, ok := item.(contractscombat.Damageable); ok {
			t.Errorf("%s must not implement Damageable; only the player's interact key harvests it", name)
		}
	}
}
