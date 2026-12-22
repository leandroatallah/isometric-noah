package scene

import (
	"image"
	"strings"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/audio"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
)

func TestTilemapScene_Basics(t *testing.T) {
	config.Set(&config.AppConfig{ScreenWidth: 320, ScreenHeight: 240})
	var am audio.Manager = audio.NewAudioManager()
	ctx := &app.AppContext{AudioManager: am}

	s := NewTilemapScene(ctx)

	if s.AppContext() != ctx {
		t.Error("AppContext not set correctly")
	}

	if s.Camera() == nil {
		t.Error("Camera not initialized")
	}

	if s.Audiomanager() != am {
		t.Error("Audiomanager() returned wrong manager")
	}

	// Test Camera Config
	s.SetCameraConfig(CameraConfig{Mode: CameraModeFollow})
	if !s.Camera().IsFollowing() {
		t.Error("SetCameraConfig(Follow) failed to set camera following state")
	}

	s.SetCameraConfig(CameraConfig{Mode: CameraModeFixed})
	if s.Camera().IsFollowing() {
		t.Error("SetCameraConfig(Fixed) failed to unset camera following state")
	}

	// Test Tilemap Width/Height defaults (no tilemap loaded)
	if s.GetTilemapWidth() != 320 {
		t.Errorf("expected default width 320; got %d", s.GetTilemapWidth())
	}
	if s.GetTilemapHeight() != 240 {
		t.Errorf("expected default height 240; got %d", s.GetTilemapHeight())
	}

	// Test Camera Bounds
	bounds := image.Rect(0, 0, 100, 100)
	s.Camera().SetBounds(&bounds)
	b, ok := s.GetCameraBounds()
	if !ok || b != bounds {
		t.Errorf("GetCameraBounds returned %v, %v; want %v, true", b, ok, bounds)
	}

	// Test Update
	if err := s.Update(); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
}

func TestTilemapScene_SetPlayerStartPosition_NoTilemap(t *testing.T) {
	s := &TilemapScene{} // No tilemap
	p := &mocks.MockActor{}
	// Should not panic
	s.SetPlayerStartPosition(p)
}

// TestTilemapScene_DimensionsUseTileWidth guards against using the tile height
// for the horizontal extent. Isometric maps (e.g. 256x128 tiles) would otherwise
// report a play area narrower than the map and clamp the player to the edge.
func TestInitItemsExpandsAreaItems(t *testing.T) {
	sp := space.NewSpace()
	ctx := &app.AppContext{Space: sp}
	s := NewTilemapScene(ctx)
	s.tilemap = &tilemap.Tilemap{
		Tilewidth: 16, Tileheight: 16,
		Tilesets: []*tilemap.Tileset{{Firstgid: 1}},
		Layers: []*tilemap.Layer{{
			Name: "Items", Type: "objectgroup", Visible: true,
			Objects: []*tilemap.Obstacle{
				{X: 0, Y: 0, Properties: []tilemap.Property{{Name: "item_type", Value: "P"}}},
				{X: 16, Y: 16, Width: 64, Height: 64, Properties: []tilemap.Property{{Name: "item_type", Value: "A"}}},
			},
		}},
	}

	makeItem := func(id string) *items.BaseItem {
		return items.NewBaseItem(id, nil, bodyphysics.NewRect(0, 0, 8, 8))
	}
	itemMap := items.ItemMap[items.Item]{
		"P": func(_, _ int, id string) items.Item { return makeItem(id) },
	}
	areaMap := items.ItemAreaMap[items.Item]{
		"A": func(_, _, _, _ int, id string) []items.Item {
			return []items.Item{makeItem(id + "_0"), makeItem(id + "_1")}
		},
	}

	factory := items.NewItemAreaFactory(itemMap, areaMap)
	if err := InitItems(s, factory); err != nil {
		t.Fatalf("InitItems: %v", err)
	}

	bodies := sp.Bodies()
	if len(bodies) != 3 {
		t.Fatalf("bodies = %d; want 3 (1 point item + 2 area items)", len(bodies))
	}
	for _, b := range bodies {
		if !strings.HasPrefix(b.ID(), "ITEM_") {
			t.Errorf("body id = %q; want ITEM_ prefix", b.ID())
		}
	}
}

func TestTilemapScene_DimensionsUseTileWidth(t *testing.T) {
	s := &TilemapScene{
		tilemap: &tilemap.Tilemap{
			Tilewidth:  256,
			Tileheight: 128,
			Layers:     []*tilemap.Layer{{Width: 60, Height: 32}},
		},
	}

	if got := s.GetTilemapWidth(); got != 60*256 {
		t.Errorf("GetTilemapWidth = %d; want %d", got, 60*256)
	}
	if got := s.GetTilemapHeight(); got != 32*128 {
		t.Errorf("GetTilemapHeight = %d; want %d", got, 32*128)
	}
}
