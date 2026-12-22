package items

import "fmt"

type ItemFactory[T Item] struct {
	itemMap ItemMap[T]
	areaMap ItemAreaMap[T]
}

func NewItemFactory[T Item](itemMap ItemMap[T]) *ItemFactory[T] {
	return &ItemFactory[T]{itemMap: itemMap}
}

// NewItemAreaFactory builds a factory that also expands Tiled rectangle item
// types into spawned items.
func NewItemAreaFactory[T Item](itemMap ItemMap[T], areaMap ItemAreaMap[T]) *ItemFactory[T] {
	return &ItemFactory[T]{itemMap: itemMap, areaMap: areaMap}
}

func (f *ItemFactory[T]) Create(itemType ItemType, x, y int, id string) (Item, error) {
	itemFunc, ok := f.itemMap[itemType]
	if !ok {
		return nil, fmt.Errorf("unknown item type: %s", itemType)
	}

	item := itemFunc(x, y, id)

	return item, nil
}

// CreateArea expands a Tiled rectangle object into items. A registered area
// type supplies its spawned items; any other type falls back to Create and
// returns one item.
func (f *ItemFactory[T]) CreateArea(itemType ItemType, x, y, width, height int, id string) ([]Item, error) {
	if areaFunc, ok := f.areaMap[itemType]; ok {
		spawned := areaFunc(x, y, width, height, id)
		result := make([]Item, 0, len(spawned))
		for _, item := range spawned {
			result = append(result, item)
		}
		return result, nil
	}

	item, err := f.Create(itemType, x, y, id)
	if err != nil {
		return nil, err
	}
	return []Item{item}, nil
}
