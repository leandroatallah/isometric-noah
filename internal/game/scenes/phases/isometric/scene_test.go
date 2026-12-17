package gameisometricphase

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

const demoTilemapPath = "assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj"

// repoRoot walks up from this package (internal/game/scenes/phases/isometric).
func repoRoot() string {
	return filepath.Join("..", "..", "..", "..", "..")
}

func loadDemoTilemap(t *testing.T) *tilemap.Tilemap {
	t.Helper()
	tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), demoTilemapPath)
	if err != nil {
		t.Fatalf("LoadTilemap error: %v", err)
	}
	return tm
}

func TestDemoTilemapLoadsAsIsometric(t *testing.T) {
	tm := loadDemoTilemap(t)
	if tm.Orientation != "isometric" {
		t.Fatalf("orientation = %q; want isometric", tm.Orientation)
	}
	if tm.Tilewidth != 256 || tm.Tileheight != 128 {
		t.Fatalf("tile size = %dx%d; want 256x128", tm.Tilewidth, tm.Tileheight)
	}

	x, y, found := tm.GetPlayerStartPosition()
	if !found {
		t.Fatal("PlayerStart layer not found")
	}
	if x != 8048 || y != 2112 {
		t.Errorf("PlayerStart = (%d,%d); want (8048,2112)", x, y)
	}
}

func TestDemoTilemapSpawnsCowAndRetiresDog(t *testing.T) {
	tm := loadDemoTilemap(t)
	positions := tm.GetNpcsPositionID()
	if len(positions) != 1 {
		t.Fatalf("NPCs = %d; want 1 (cow only)", len(positions))
	}

	cow := positions[0]
	if cow.NpcType != "COW" {
		t.Fatalf("npc type = %q; want COW only (Tiled DOG retired)", cow.NpcType)
	}
	if cow.ID != "cow_0" {
		t.Errorf("cow body_id = %q; want cow_0", cow.ID)
	}
	if cow.X != 8440 || cow.Y != 1920 {
		t.Errorf("cow spawn = (%d,%d); want (8440,1920)", cow.X, cow.Y)
	}
}

func TestHubTilemapHasHouseExitsAndSpawnPoints(t *testing.T) {
	tm := loadDemoTilemap(t)

	landmarks := tm.GetLandmarks()
	var house *tilemap.Landmark
	for _, l := range landmarks {
		if l.Type == "house" || l.Name == "House" || l.ID == "house_0" {
			house = l
			break
		}
	}
	if house == nil {
		t.Fatal("hub map has no placeholder house landmark")
	}

	exits := tm.GetExits()
	if len(exits) != 2 {
		t.Fatalf("hub exits = %d; want 2", len(exits))
	}
	byTarget := map[string]*tilemap.Exit{}
	for _, ex := range exits {
		byTarget[ex.TargetLocation] = ex
	}
	targetMaps := map[string]string{
		"forest":   "assets/tilemap/forest.tmj",
		"ark_site": "assets/tilemap/ark_site.tmj",
	}
	for target, targetPath := range targetMaps {
		ex, ok := byTarget[target]
		if !ok {
			t.Fatalf("hub has no exit to %q", target)
		}
		if ex.TargetSpawn == "" || ex.PromptLabel == "" {
			t.Errorf("exit to %q missing spawn/prompt: %+v", target, ex)
		}
		targetTM, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), targetPath)
		if err != nil {
			t.Fatalf("LoadTilemap(%s): %v", targetPath, err)
		}
		if !targetTM.HasSpawnPoint(ex.TargetSpawn) {
			t.Errorf("exit to %q target spawn %q is not on target map", target, ex.TargetSpawn)
		}
	}

	for _, name := range []string{"hub_start", "from_forest", "from_ark"} {
		if !tm.HasSpawnPoint(name) {
			t.Errorf("hub missing SpawnPoints marker %q", name)
		}
	}
}

func TestStubLocationMapsLoadWithReturnExit(t *testing.T) {
	hub := loadDemoTilemap(t)
	cases := []struct {
		name string
		path string
	}{
		{"forest", "assets/tilemap/forest.tmj"},
		{"ark_site", "assets/tilemap/ark_site.tmj"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), tc.path)
			if err != nil {
				t.Fatalf("LoadTilemap(%s): %v", tc.path, err)
			}
			if tm.Orientation != "isometric" {
				t.Errorf("orientation = %q; want isometric", tm.Orientation)
			}
			if _, _, ok := tm.GetPlayerStartPosition(); !ok {
				t.Error("stub map missing PlayerStart")
			}
			if !tm.HasSpawnPoint("from_hub") {
				t.Error("stub map missing from_hub SpawnPoints marker")
			}
			exits := tm.GetExits()
			if len(exits) != 1 {
				t.Fatalf("exits = %d; want 1 return exit", len(exits))
			}
			ret := exits[0]
			if ret.TargetLocation != "hub" {
				t.Errorf("return target = %q; want hub", ret.TargetLocation)
			}
			if ret.PromptLabel == "" {
				t.Error("return exit missing prompt label")
			}
			if !hub.HasSpawnPoint(ret.TargetSpawn) {
				t.Errorf("return target spawn %q missing from hub", ret.TargetSpawn)
			}
			if len(tm.GetNpcsPositionID()) != 0 {
				t.Error("stub map should not spawn NPCs")
			}
			if len(tm.GetItemsPositionID()) != 0 {
				t.Error("stub map should not spawn items")
			}

			tm.IsoProjection = isometrickit.NewTileProjection(IsoConfig)
			img, err := tm.ParseToImage(ebiten.NewImage(320, 224))
			if err != nil || img == nil {
				t.Fatalf("stub map render = %v, %v", img, err)
			}
		})
	}
}

func TestDemoTilemapSpawnsResourceNodes(t *testing.T) {
	tm := loadDemoTilemap(t)
	positions := tm.GetItemsPositionID()
	if len(positions) != 16 {
		t.Fatalf("items = %d; want 16 resource nodes", len(positions))
	}
	counts := map[string]int{}
	for _, p := range positions {
		counts[p.ItemType]++
	}
	if counts["TREE"] != 12 {
		t.Errorf("trees = %d; want 12", counts["TREE"])
	}
	if counts["ROCK"] != 4 {
		t.Errorf("rocks = %d; want 4", counts["ROCK"])
	}
}

// TestDemoResourceNodesSpawnAsItems runs the real Tiled spawn path: every TREE
// and ROCK object on the Items layer must come out of the line item factory as
// the matching resource item.
func TestDemoResourceNodesSpawnAsItems(t *testing.T) {
	tm := loadDemoTilemap(t)

	ctx := &app.AppContext{
		ActorManager: actors.NewManager(),
		Assets:       os.DirFS(repoRoot()),
	}
	factory := items.NewItemFactory(gameitems.InitItemMapWithMaterials(ctx, gameitems.NewMaterials()))

	positions := tm.GetItemsPositionID()
	if len(positions) == 0 {
		t.Fatal("no items on the demo map")
	}
	for _, p := range positions {
		item, err := factory.Create(items.ItemType(p.ItemType), p.X, p.Y, p.ID)
		if err != nil {
			t.Fatalf("create %q at (%d,%d): %v", p.ItemType, p.X, p.Y, err)
		}
		switch p.ItemType {
		case "TREE":
			tree, ok := item.(*gameitems.TreeItem)
			if !ok {
				t.Fatalf("%q spawned %T; want *gameitems.TreeItem", p.ItemType, item)
			}
			if !tree.IsObstructive() {
				t.Errorf("tree %q must block the path", p.ID)
			}
		case "ROCK":
			rock, ok := item.(*gameitems.RockItem)
			if !ok {
				t.Fatalf("%q spawned %T; want *gameitems.RockItem", p.ItemType, item)
			}
			if !rock.IsObstructive() {
				t.Errorf("rock %q must block the path", p.ID)
			}
		default:
			t.Fatalf("unexpected item_type %q", p.ItemType)
		}
	}
}

func TestDemoTilemapObstacleRectsAlignWithWalls(t *testing.T) {
	tm := loadDemoTilemap(t)

	sp := space.NewSpace()
	tm.CreateCollisionBodies(sp, func(string) body.Touchable { return nil })

	// Tiled authored the obstacle rectangles in its isometric pixel grid.
	// After conversion, the one-tile rectangle drawn over the wall at tile
	// (34,15) must land exactly on that world-space cell.
	want := image.Rect(34*256, 15*128, 35*256, 16*128)
	for _, b := range sp.Bodies() {
		if !b.IsObstructive() {
			continue
		}
		for _, r := range b.CollisionPosition() {
			if r == want {
				return
			}
		}
	}
	t.Fatalf("no obstacle body covers the wall cell %v; obstacles are not converted to world space", want)
}

func TestDemoTilemapExternalTilesetResolved(t *testing.T) {
	tm := loadDemoTilemap(t)
	if len(tm.Tilesets) != 1 {
		t.Fatalf("tilesets = %d; want 1", len(tm.Tilesets))
	}
	ts := tm.Tilesets[0]
	if ts.Source != "Sample.tsx" {
		t.Errorf("tileset source = %q; want Sample.tsx", ts.Source)
	}
	if len(ts.TileImages) != 11 {
		t.Errorf("image collection size = %d; want 11", len(ts.TileImages))
	}
	floor, ok := ts.TileImages[15]
	if !ok || floor == nil || floor.Width != 256 || floor.Height != 512 {
		t.Fatalf("floor tile (local id 15) not loaded correctly: %+v", floor)
	}
}

func TestDemoTilemapRendersWithIsoProjection(t *testing.T) {
	tm := loadDemoTilemap(t)
	tm.IsoProjection = isometrickit.NewTileProjection(IsoConfig)

	img, err := tm.ParseToImage(ebiten.NewImage(320, 224))
	if err != nil {
		t.Fatalf("ParseToImage error: %v", err)
	}
	if img == nil {
		t.Fatal("ParseToImage returned nil image")
	}
	// Bounds are cropped to painted tiles and scaled by IsoConfig.Scale.
	if w, h := img.Bounds().Dx(), img.Bounds().Dy(); w != 448 || h != 292 {
		t.Errorf("canvas = %dx%d; want 448x292", w, h)
	}
}

// TestDemoPlayerSpeedIsScreenSpace guards the demo speed override: the skill
// treats the value as the horizontal-axis screen pace, so the demo opts into a
// fractional value below 2 to keep the pace calm.
func TestDemoPlayerSpeedIsScreenSpace(t *testing.T) {
	if demoPlayerSpeed <= 1 || demoPlayerSpeed >= 2 {
		t.Errorf("demoPlayerSpeed = %v; want a small step below 2 screen px/frame", demoPlayerSpeed)
	}
}

// TestDemoVerticalSpeedFactorIsSlight guards the chosen feel: vertical should
// be slower than horizontal, but far less than the map's full 2:1
// foreshortening.
func TestDemoVerticalSpeedFactorIsSlight(t *testing.T) {
	if demoVerticalSpeedFactor <= 0.5 || demoVerticalSpeedFactor >= 1 {
		t.Errorf("demoVerticalSpeedFactor = %v; want a slight dip between 0.5 and 1", demoVerticalSpeedFactor)
	}
}
