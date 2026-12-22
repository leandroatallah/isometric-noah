package tilemap

import (
	"image"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
)

func TestExtractGIDAndFlags(t *testing.T) {
	raw := int(flippedHorizontallyFlag | flippedDiagonallyFlag | 123)
	gid, h, v, d := extractGIDAndFlags(raw)
	if gid != 123 || !h || v || !d {
		t.Fatalf("unexpected gid/flags: %d %v %v %v", gid, h, v, d)
	}
}

func TestFindLayerByNameAndPlayerStart(t *testing.T) {
	tm := &Tilemap{
		Width:      10,
		Height:     10,
		Tilewidth:  16,
		Tileheight: 16,
		Layers: []*Layer{
			{Name: "Background", Visible: true, Type: "tilelayer", Width: 10, Height: 10},
			{Name: "PlayerStart", Visible: true, Type: "objectgroup", Objects: []*Obstacle{
				{X: 32, Y: 48, Width: 16, Height: 16},
			}},
		},
		Tilesets: []*Tileset{{Firstgid: 1, Columns: 1, Tilewidth: 16, Tileheight: 16}},
	}

	layer, ok := tm.FindLayerByName("PlayerStart")
	if !ok || layer == nil {
		t.Fatalf("expected PlayerStart layer")
	}

	x, y, found := tm.GetPlayerStartPosition()
	if !found || x != 32 || y != 48 {
		t.Fatalf("GetPlayerStartPosition got (%d,%d,%v)", x, y, found)
	}
}

func TestIsometricObjectCoordsConvertToWorld(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Tilesets:    []*Tileset{{Firstgid: 1}},
		Layers: []*Layer{
			{
				Name: "PlayerStart", Visible: true, Type: "objectgroup",
				Objects: []*Obstacle{{X: 4024, Y: 2112}},
			},
			{
				Name: "NPCs", Visible: true, Type: "objectgroup",
				Objects: []*Obstacle{{
					X: 4156, Y: 1984,
					Properties: []Property{{Name: "npc_type", Value: "DOG"}, {Name: "body_id", Value: "dog_0"}},
				}},
			},
		},
	}

	x, y, found := tm.GetPlayerStartPosition()
	if !found || x != 8048 || y != 2112 {
		t.Fatalf("PlayerStart = (%d,%d,%v); want (8048,2112,true)", x, y, found)
	}

	npcs := tm.GetNpcsPositionID()
	if len(npcs) != 1 {
		t.Fatalf("NPCs = %d; want 1", len(npcs))
	}
	if npcs[0].X != 8312 || npcs[0].Y != 1984 {
		t.Fatalf("npc spawn = (%d,%d); want (8312,1984)", npcs[0].X, npcs[0].Y)
	}
}

func TestIsometricObstacleRectConvertsToWorld(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{{
			Name: "Obstacles", Type: "objectgroup", Visible: true,
			Objects: []*Obstacle{{
				Id: 5, X: 4352, Y: 1920, Width: 128, Height: 128,
			}},
		}},
	}

	sp := space.NewSpace()
	tm.CreateCollisionBodies(sp, nil)

	bodies := sp.Bodies()
	if len(bodies) != 1 {
		t.Fatalf("bodies = %d; want 1", len(bodies))
	}
	// Tiled pixel rect (4352,1920,128,128) is tile (34,15). In world space a
	// tile is 256x128, so the converted rect must be the full cell.
	want := image.Rect(8704, 1920, 8960, 2048)
	if got := bodies[0].Position(); got != want {
		t.Fatalf("obstacle rect = %v; want %v", got, want)
	}
}

func TestObjectObstaclesKeepUniqueBodyIDs(t *testing.T) {
	tm := &Tilemap{
		Width:      4,
		Height:     4,
		Tilewidth:  8,
		Tileheight: 8,
		Layers: []*Layer{{
			Name: "Obstacles", Type: "objectgroup", Visible: true,
			Objects: []*Obstacle{
				{Id: 1, X: 8, Y: 8, Width: 8, Height: 8},
				{Id: 2, X: 16, Y: 16, Width: 8, Height: 8},
			},
		}},
	}

	sp := space.NewSpace()
	tm.CreateCollisionBodies(sp, nil)

	// Space keys bodies by ID, so Tiled objects without a body_id property
	// must still receive distinct IDs or all but one rectangle disappears.
	if got := len(sp.Bodies()); got != 2 {
		t.Fatalf("bodies = %d; want 2", got)
	}
}

func TestCreateCollisionBodiesForEndpointAndObstacles(t *testing.T) {
	tm := &Tilemap{
		Width:      4,
		Height:     4,
		Tilewidth:  8,
		Tileheight: 8,
		Layers: []*Layer{
			{
				Name:    "Endpoint",
				Type:    "tilelayer",
				Visible: true,
				Width:   4,
				Height:  4,
				Data:    []int{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
			{
				Name:    "Obstacles",
				Type:    "tilelayer",
				Visible: true,
				Width:   4,
				Height:  4,
				Data:    []int{0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
		},
		Tilesets: []*Tileset{{Firstgid: 1, Columns: 1, Tilewidth: 8, Tileheight: 8}},
	}

	sp := space.NewSpace()
	var capturedID string
	tm.CreateCollisionBodies(sp, func(id string) body.Touchable {
		capturedID = id
		return nil
	})

	bs := sp.Bodies()
	if len(bs) == 0 {
		t.Fatalf("expected bodies created for endpoint/obstacles")
	}

	foundEndpoint := false
	foundObstacle := false
	for _, b := range bs {
		if b.IsObstructive() {
			foundObstacle = true
		} else {
			foundEndpoint = true
		}
	}
	if !foundEndpoint || !foundObstacle {
		t.Fatalf("expected both endpoint and obstacle bodies")
	}
	if capturedID == "" {
		t.Fatalf("expected endpoint factory to receive id")
	}
}

func TestGetItemsEnemiesNpcsPositions(t *testing.T) {
	tm := &Tilemap{
		Tilewidth:  16,
		Tileheight: 16,
		Layers: []*Layer{
			{
				Name:    "Items",
				Visible: true,
				Type:    "objectgroup",
				Objects: []*Obstacle{{
					Gid: 1, X: 10, Y: 20, Width: 16, Height: 16,
					Properties: []Property{{Name: "item_type", Value: "coin"}},
				}},
			},
			{
				Name:    "Enemies",
				Visible: true,
				Type:    "objectgroup",
				Objects: []*Obstacle{{
					Gid: 1, X: 30, Y: 40, Width: 16, Height: 16,
					Properties: []Property{{Name: "enemy_type", Value: "bat"}, {Name: "body_id", Value: "E1"}},
				}},
			},
			{
				Name:    "NPCs",
				Visible: true,
				Type:    "objectgroup",
				Objects: []*Obstacle{{
					Gid: 1, X: 50, Y: 60, Width: 16, Height: 16,
					Properties: []Property{{Name: "npc_type", Value: "guide"}, {Name: "body_id", Value: "N1"}},
				}},
			},
		},
		Tilesets: []*Tileset{{Firstgid: 1, Columns: 1, Tilewidth: 16, Tileheight: 16}},
	}

	items := tm.GetItemsPositionID()
	enemies := tm.GetEnemiesPositionID()
	npcs := tm.GetNpcsPositionID()

	if len(items) != 1 || items[0].ItemType != "coin" {
		t.Fatalf("unexpected items: %#v", items)
	}
	autoID := "ITEM_coin_0" // auto generated id
	if items[0].ID != autoID {
		t.Fatalf("unexpected item id: %s", items[0].ID)
	}
	if len(enemies) != 1 || enemies[0].ID != "E1" || enemies[0].EnemyType != "bat" {
		t.Fatalf("unexpected enemies: %#v", enemies)
	}
	if len(npcs) != 1 || npcs[0].ID != "N1" || npcs[0].NpcType != "guide" {
		t.Fatalf("unexpected npcs: %#v", npcs)
	}
}

func TestGetItemsPositionParsesAreaRectInWorldSpace(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Tilesets:    []*Tileset{{Firstgid: 1}},
		Layers: []*Layer{{
			Name: "Items", Visible: true, Type: "objectgroup",
			Objects: []*Obstacle{{
				Name: "TreeArea", X: 500, Y: 500, Width: 550, Height: 450,
				Properties: []Property{{Name: "item_type", Value: "TREE_AREA"}},
			}},
		}},
	}

	items := tm.GetItemsPositionID()
	if len(items) != 1 {
		t.Fatalf("items = %d; want 1", len(items))
	}
	got := items[0]
	if got.X != 1000 || got.Y != 500 || got.Width != 1100 || got.Height != 450 {
		t.Fatalf("item area = (%d,%d,%d,%d); want (1000,500,1100,450)", got.X, got.Y, got.Width, got.Height)
	}
}

func TestCreateCollisionBodiesRecognizesCollisionLayers(t *testing.T) {
	tests := []struct {
		name    string
		layer   *Layer
		wantLen int
	}{
		{
			name: "visible collision tilelayer",
			layer: &Layer{
				Name: "Collision", Type: "tilelayer", Visible: true,
				Width: 4, Height: 4,
				Data: []int{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
			wantLen: 1,
		},
		{
			name: "hidden collision tilelayer",
			layer: &Layer{
				Name: "collision", Type: "tilelayer", Visible: false,
				Width: 4, Height: 4,
				Data: []int{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
			wantLen: 1,
		},
		{
			name: "hidden collision objectgroup",
			layer: &Layer{
				Name: "Collision", Type: "objectgroup", Visible: false,
				Objects: []*Obstacle{{Id: 1, X: 8, Y: 8, Width: 16, Height: 16}},
			},
			wantLen: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tm := &Tilemap{
				Width:      4,
				Height:     4,
				Tilewidth:  8,
				Tileheight: 8,
				Layers:     []*Layer{tc.layer},
			}

			sp := space.NewSpace()
			tm.CreateCollisionBodies(sp, func(string) body.Touchable { return nil })

			bodies := sp.Bodies()
			if len(bodies) != tc.wantLen {
				t.Fatalf("bodies = %d; want %d", len(bodies), tc.wantLen)
			}
			for _, b := range bodies {
				if !b.IsObstructive() {
					t.Errorf("body %q must be obstructive", b.ID())
				}
			}
		})
	}
}
