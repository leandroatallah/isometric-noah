package gameitems

import (
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
)

const (
	FallingPlatformType items.ItemType = "FALL_PLATFORM"
	WeaponCannonType    items.ItemType = "ITEM_WEAPON_CANNON"
	GrowPowerUpType     items.ItemType = "GROW_POWER_UP"
	// TreeType is the Tiled item_type of a harvestable tree.
	TreeType items.ItemType = "TREE"
	// RockType is the Tiled item_type of a harvestable rock.
	RockType items.ItemType = "ROCK"
	// TreeAreaType is the Tiled item_type of a rectangle that spawns trees.
	TreeAreaType items.ItemType = "TREE_AREA"
)

func itemFactoryOrFatal(item items.Item, err error) items.Item {
	if err != nil {
		log.Fatal(err)
	}
	return item
}

// InitItemMap builds the item factories with a counter private to this map.
func InitItemMap(ctx *app.AppContext) items.ItemMap[items.Item] {
	return InitItemMapWithMaterials(ctx, NewMaterials())
}

// InitItemMapWithMaterials builds the item factories so every resource node
// grants material to the same shared counter.
func InitItemMapWithMaterials(ctx *app.AppContext, materials *Materials) items.ItemMap[items.Item] {
	return InitItemMapWithSession(ctx, materials, nil)
}

// InitItemMapWithSession builds the item factories with shared session
// counters, including food pickups.
func InitItemMapWithSession(ctx *app.AppContext, materials *Materials, food FoodStore) items.ItemMap[items.Item] {
	if materials == nil {
		materials = NewMaterials()
	}
	itemMap := map[items.ItemType]func(x, y int, id string) items.Item{
		FallingPlatformType: func(x, y int, id string) items.Item {
			return itemFactoryOrFatal(NewFallingPlatformItem(ctx, x, y, id))
		},
		WeaponCannonType: func(x, y int, id string) items.Item {
			return itemFactoryOrFatal(NewWeaponCannonItem(ctx, x, y, id))
		},
		GrowPowerUpType: func(x, y int, id string) items.Item {
			return itemFactoryOrFatal(NewPowerUpItem(ctx, x, y, id, "assets/entities/items/item-power-grow.json", func() {
			}))
		},
		TreeType: func(x, y int, id string) items.Item {
			return itemFactoryOrFatal(NewTreeItem(ctx, x, y, id, materials))
		},
		RockType: func(x, y int, id string) items.Item {
			return itemFactoryOrFatal(NewRockItem(ctx, x, y, id, materials))
		},
		FoodType: func(x, y int, id string) items.Item {
			return itemFactoryOrFatal(NewFoodPickupItem(ctx, x, y, id, food))
		},
	}
	return itemMap
}

// InitItemAreaMapWithMaterials builds factories for Tiled rectangle item types.
// Each factory expands one rectangle into its spawned items, sharing the same
// materials counter as the point resource nodes.
func InitItemAreaMapWithMaterials(ctx *app.AppContext, materials *Materials) items.ItemAreaMap[items.Item] {
	if materials == nil {
		materials = NewMaterials()
	}
	return items.ItemAreaMap[items.Item]{
		TreeAreaType: func(x, y, width, height int, id string) []items.Item {
			area, err := NewTreeAreaItem(ctx, x, y, width, height, id, materials)
			if err != nil {
				log.Fatal(err)
			}
			return area.Items()
		},
	}
}
