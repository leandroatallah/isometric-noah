package items

import (
	"testing"
)

// mockConcreteItem implements Item for testing
type mockConcreteItem struct {
	*BaseItem
}

func TestNewItemFactory(t *testing.T) {
	itemMap := ItemMap[*mockConcreteItem]{
		"test": func(x, y int, id string) *mockConcreteItem {
			return &mockConcreteItem{}
		},
	}

	factory := NewItemFactory(itemMap)
	if factory == nil {
		t.Fatal("NewItemFactory() returned nil")
	}
	if factory.itemMap == nil {
		t.Error("NewItemFactory() did not initialize itemMap")
	}
}

func TestItemFactory_Create_Success(t *testing.T) {
	created := false
	itemMap := ItemMap[*mockConcreteItem]{
		"test": func(x, y int, id string) *mockConcreteItem {
			created = true
			if x != 100 {
				t.Errorf("Create() x = %d, want 100", x)
			}
			if y != 200 {
				t.Errorf("Create() y = %d, want 200", y)
			}
			if id != "test-id" {
				t.Errorf("Create() id = %q, want %q", id, "test-id")
			}
			return &mockConcreteItem{}
		},
	}

	factory := NewItemFactory(itemMap)
	_, err := factory.Create("test", 100, 200, "test-id")

	if err != nil {
		t.Errorf("Create() returned error: %v", err)
	}
	if !created {
		t.Error("Create() did not call item constructor")
	}
}

func TestItemFactory_Create_UnknownType(t *testing.T) {
	itemMap := ItemMap[*mockConcreteItem]{
		"test": func(x, y int, id string) *mockConcreteItem {
			return &mockConcreteItem{}
		},
	}

	factory := NewItemFactory(itemMap)
	item, err := factory.Create("unknown_type", 0, 0, "id")

	if err == nil {
		t.Error("Create() with unknown type should return error")
	}
	if item != nil {
		t.Error("Create() with unknown type should return nil item")
	}
}

func TestItemFactory_Create_MultipleTypes(t *testing.T) {
	itemMap := ItemMap[*mockConcreteItem]{
		"type1": func(x, y int, id string) *mockConcreteItem {
			return &mockConcreteItem{}
		},
		"type2": func(x, y int, id string) *mockConcreteItem {
			return &mockConcreteItem{}
		},
	}

	factory := NewItemFactory(itemMap)

	_, err := factory.Create("type1", 0, 0, "id1")
	if err != nil {
		t.Errorf("Create() type1 returned error: %v", err)
	}

	_, err = factory.Create("type2", 0, 0, "id2")
	if err != nil {
		t.Errorf("Create() type2 returned error: %v", err)
	}
}

func TestItemFactory_Create_EmptyMap(t *testing.T) {
	itemMap := ItemMap[*mockConcreteItem]{}

	factory := NewItemFactory(itemMap)
	item, err := factory.Create("any", 0, 0, "id")

	if err == nil {
		t.Error("Create() with empty map should return error")
	}
	if item != nil {
		t.Error("Create() with empty map should return nil item")
	}
}

func TestItemFactory_CreateArea_ExpandsItems(t *testing.T) {
	var gotX, gotY, gotW, gotH int
	var gotID string
	itemMap := ItemMap[*mockConcreteItem]{}
	areaMap := ItemAreaMap[*mockConcreteItem]{
		"area": func(x, y, width, height int, id string) []*mockConcreteItem {
			gotX, gotY, gotW, gotH, gotID = x, y, width, height, id
			return []*mockConcreteItem{{}, {}, {}}
		},
	}

	factory := NewItemAreaFactory(itemMap, areaMap)
	created, err := factory.CreateArea("area", 10, 20, 300, 400, "patch")
	if err != nil {
		t.Fatalf("CreateArea() returned error: %v", err)
	}
	if len(created) != 3 {
		t.Fatalf("CreateArea() returned %d items; want 3", len(created))
	}
	if gotX != 10 || gotY != 20 || gotW != 300 || gotH != 400 || gotID != "patch" {
		t.Errorf("area args = (%d,%d,%d,%d,%q); want (10,20,300,400,patch)", gotX, gotY, gotW, gotH, gotID)
	}
}

func TestItemFactory_CreateArea_FallsBackToPointItem(t *testing.T) {
	itemMap := ItemMap[*mockConcreteItem]{
		"point": func(x, y int, id string) *mockConcreteItem {
			return &mockConcreteItem{}
		},
	}

	factory := NewItemAreaFactory(itemMap, nil)
	created, err := factory.CreateArea("point", 0, 0, 0, 0, "id")
	if err != nil {
		t.Fatalf("CreateArea() returned error: %v", err)
	}
	if len(created) != 1 {
		t.Fatalf("CreateArea() returned %d items; want 1", len(created))
	}

	if _, err := factory.CreateArea("missing", 0, 0, 0, 0, "id"); err == nil {
		t.Error("CreateArea() with unknown type should return error")
	}
}
