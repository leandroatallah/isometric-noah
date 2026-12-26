package gameitems

import (
	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
)

const (
	// FoodType is the Tiled item_type of a food pickup.
	FoodType items.ItemType = "food"
	// FoodSpritePath is the food pickup sprite definition.
	FoodSpritePath = "assets/entities/items/food.json"
	// FoodPickupGain is how much food one pickup grants.
	FoodPickupGain = 1
)

// FoodStore is the session food counter the pickup adds to.
type FoodStore interface {
	AddFood(n int) int
}

// FoodPickupItem is a non-obstructive pickup that gives food on E and removes
// itself from the map.
type FoodPickupItem struct {
	items.BaseItem

	food FoodStore
}

// NewFoodPickupItem builds a food pickup at a Tiled Items point. A nil store
// still allows the item to be removed on interact.
func NewFoodPickupItem(
	ctx *app.AppContext,
	x, y int,
	id string,
	food FoodStore,
) (*FoodPickupItem, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[items.StatData](ctx.Assets, FoodSpritePath)
	if err != nil {
		return nil, err
	}
	base, err := CreateAnimatedItem(ctx.Assets, id, spriteData, nil)
	if err != nil {
		return nil, err
	}
	pickup := &FoodPickupItem{BaseItem: *base, food: food}
	pickup.SetPosition(x, y)
	pickup.SetAppContext(ctx)
	pickup.SetOwner(pickup)
	pickup.SetIsObstructive(false)
	if err = SetItemBodies(pickup, spriteData, nil); err != nil {
		return nil, err
	}
	if err = SetItemStats(pickup, statData); err != nil {
		return nil, err
	}
	pickup.RefreshCollisions()
	return pickup, nil
}

// CanInteract reports whether the player is close enough to take the food.
func (f *FoodPickupItem) CanInteract(player body.Collidable) bool {
	if f == nil || f.IsRemoved() {
		return false
	}
	return inInteractRange(f, player)
}

// Interact grants one food and removes the pickup from the map.
func (f *FoodPickupItem) Interact(player body.Collidable) {
	if !f.CanInteract(player) {
		return
	}
	if f.food != nil {
		f.food.AddFood(FoodPickupGain)
	}
	f.SetRemoved(true)
}

// InteractionPrompt returns the pickup prompt.
func (f *FoodPickupItem) InteractionPrompt() string {
	return "Take food"
}
