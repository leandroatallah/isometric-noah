package scene

import (
	"image"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
)

func spawnTestTilemap(includePlayerStart bool) *tilemap.Tilemap {
	layers := []*tilemap.Layer{
		{
			Name: "SpawnPoints", Type: "objectgroup", Visible: false,
			Objects: []*tilemap.Obstacle{{Id: 2, Name: "from_hub", X: 4100, Y: 2100}},
		},
	}
	if includePlayerStart {
		layers = append(layers, &tilemap.Layer{
			Name: "PlayerStart", Type: "objectgroup", Visible: true,
			Objects: []*tilemap.Obstacle{{Id: 1, X: 4024, Y: 2112}},
		})
	}
	return &tilemap.Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Tilesets:    []*tilemap.Tileset{{Firstgid: 1}},
		Layers:      layers,
	}
}

func TestTilemapSceneSpawnPositionResolvesMarkerAndFallback(t *testing.T) {
	s := &TilemapScene{tilemap: spawnTestTilemap(true)}

	if x, y, ok := s.SpawnPosition("from_hub"); !ok || x != 8200 || y != 2100 {
		t.Errorf("SpawnPosition(from_hub) = (%d,%d,%v); want (8200,2100,true)", x, y, ok)
	}
	if x, y, ok := s.SpawnPosition("missing"); !ok || x != 8048 || y != 2112 {
		t.Errorf("SpawnPosition(missing) = (%d,%d,%v); want PlayerStart (8048,2112,true)", x, y, ok)
	}
	if _, _, ok := s.SpawnPosition(""); !ok {
		t.Error("SpawnPosition(empty) ok = false; want PlayerStart")
	}

	noStart := &TilemapScene{tilemap: spawnTestTilemap(false)}
	if _, _, ok := noStart.SpawnPosition("missing"); ok {
		t.Error("SpawnPosition(missing) without PlayerStart ok = true; want false")
	}

	empty := &TilemapScene{}
	if _, _, ok := empty.SpawnPosition("from_hub"); ok {
		t.Error("SpawnPosition on nil tilemap ok = true; want false")
	}
}

func TestTilemapSceneSetPlayerStartPositionAtUsesResolvedSpawn(t *testing.T) {
	s := &TilemapScene{tilemap: spawnTestTilemap(true)}
	actor := &mocks.MockActor{Pos: image.Rect(0, 0, 32, 48)}

	if !s.SetPlayerStartPositionAt(actor, "from_hub") {
		t.Fatal("SetPlayerStartPositionAt(from_hub) = false; want true")
	}
	// Spawn y is ground level; actor bottom aligns with it.
	if got := actor.Pos; got.Min.X != 8200 || got.Min.Y != 2100-48 {
		t.Errorf("actor position = %v; want (8200,%d)", got, 2100-48)
	}

	// MockActor.SetPosition resets its size, so restore the 32x48 footprint
	// before each call that checks bottom alignment.
	actor.Pos = image.Rect(0, 0, 32, 48)
	if !s.SetPlayerStartPositionAt(actor, "missing") {
		t.Fatal("SetPlayerStartPositionAt(missing) = false; want PlayerStart fallback")
	}
	if got := actor.Pos; got.Min.X != 8048 || got.Min.Y != 2112-48 {
		t.Errorf("actor position = %v; want (8048,%d)", got, 2112-48)
	}

	noStart := &TilemapScene{tilemap: spawnTestTilemap(false)}
	before := actor.Pos
	if noStart.SetPlayerStartPositionAt(actor, "missing") {
		t.Error("SetPlayerStartPositionAt without spawns = true; want false")
	}
	if got := actor.Pos; got != before {
		t.Errorf("actor moved after rejected spawn: %v", got)
	}

	// SetPlayerStartPosition remains the PlayerStart-only wrapper.
	actor.Pos = image.Rect(0, 0, 32, 48)
	s.SetPlayerStartPosition(actor)
	if got := actor.Pos; got.Min.X != 8048 || got.Min.Y != 2112-48 {
		t.Errorf("SetPlayerStartPosition = %v; want PlayerStart", got)
	}
}
