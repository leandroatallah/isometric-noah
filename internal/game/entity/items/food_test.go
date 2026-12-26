package gameitems

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
)

func newProbeBody(x, y int) *mocks.MockActor {
	body := &mocks.MockActor{Id: "probe"}
	body.SetPosition(x, y)
	return body
}

type foodTestStore struct{ food int }

func (s *foodTestStore) AddFood(n int) int {
	if n <= 0 {
		return 0
	}
	s.food += n
	return n
}

func TestFoodPickupItemInteract(t *testing.T) {
	ctx := newTestCtx()
	store := &foodTestStore{}
	pickup, err := NewFoodPickupItem(ctx, 100, 100, "food-1", store)
	if err != nil {
		t.Fatalf("NewFoodPickupItem: %v", err)
	}
	if pickup.ID() != "food-1" || pickup.State() != items.Idle {
		t.Errorf("pickup ID/state = %q/%v", pickup.ID(), pickup.State())
	}
	if pickup.IsObstructive() {
		t.Error("food pickup must not block the path")
	}
	if pickup.IsRemoved() {
		t.Error("new food pickup must not be removed")
	}
	if got := pickup.InteractionPrompt(); got != "Take food" {
		t.Errorf("InteractionPrompt = %q; want Take food", got)
	}
	if pickup.CanInteract(nil) {
		t.Error("CanInteract(nil) = true; want false")
	}
	pickup.Interact(nil)
	if store.food != 0 || pickup.IsRemoved() {
		t.Error("Interact(nil) must not consume the pickup")
	}
	pickup.Interact(nil)
	far := newProbeBody(0, 0)
	if pickup.CanInteract(far) {
		t.Fatal("far body reported in range")
	}
	near := newProbeBody(100, 100)
	if !pickup.CanInteract(near) {
		t.Fatal("near body not in range")
	}
	pickup.Interact(near)
	if store.food != FoodPickupGain {
		t.Errorf("food after interact = %d; want %d", store.food, FoodPickupGain)
	}
	if !pickup.IsRemoved() {
		t.Error("food pickup must be removed after interact")
	}
	pickup.Interact(near)
	if store.food != FoodPickupGain {
		t.Errorf("repeated interact added food: %d", store.food)
	}
}

func TestFoodPickupItemWithoutStoreStillRemoves(t *testing.T) {
	ctx := newTestCtx()
	pickup, err := NewFoodPickupItem(ctx, 100, 100, "food-2", nil)
	if err != nil {
		t.Fatalf("NewFoodPickupItem: %v", err)
	}
	pickup.Interact(newProbeBody(100, 100))
	if !pickup.IsRemoved() {
		t.Error("pickup without store must still be removed")
	}
}

func TestFoodPickupItemSpriteBounds(t *testing.T) {
	ctx := newTestCtx()
	pickup, err := NewFoodPickupItem(ctx, 0, 0, "food-3", nil)
	if err != nil {
		t.Fatalf("NewFoodPickupItem: %v", err)
	}
	sprite := pickup.GetSpriteByState(items.Idle)
	if sprite == nil || sprite.Image == nil {
		t.Fatal("food idle sprite not loaded")
	}
	if got := sprite.Image.Bounds().Dx(); got%pickup.Position().Dx() != 0 {
		t.Errorf("sheet width %d not a multiple of frame width %d", got, pickup.Position().Dx())
	}
	if got := sprite.Image.Bounds().Dy(); got != pickup.Position().Dy() {
		t.Errorf("sheet height %d; want %d", got, pickup.Position().Dy())
	}
}
