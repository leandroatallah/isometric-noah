package gameisometricphase

import (
	"image"
	"math"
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
	if x != 8048 || y != 3648 {
		t.Errorf("PlayerStart = (%d,%d); want (8048,3648)", x, y)
	}
}

func TestDemoTilemapSpawnsNPCs(t *testing.T) {
	tm := loadDemoTilemap(t)
	positions := tm.GetNpcsPositionID()
	if len(positions) != 0 {
		t.Fatalf("NPCs = %d (%+v); want 0 (owned farm animals are session-spawned)", len(positions), positions)
	}
	for _, want := range []struct {
		name string
		x, y int
	}{
		{name: "farm_dog", x: 8000, y: 2500},
		{name: "farm_cow", x: 8080, y: 2400},
	} {
		if x, y, ok := tm.GetSpawnPointPosition(want.name); !ok || x != want.x || y != want.y {
			t.Errorf("hub spawn %q = (%d,%d,%v); want (%d,%d,true)",
				want.name, x, y, ok, want.x, want.y)
		}
	}
}

func TestForestTreeAreaSpawnsTreesInsideRect(t *testing.T) {
	tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), "assets/tilemap/noah-forest/noah-forest.tmj")
	if err != nil {
		t.Fatalf("LoadTilemap(forest): %v", err)
	}

	var area *tilemap.ItemPosition
	for _, p := range tm.GetItemsPositionID() {
		if p.ItemType == "TREE_AREA" {
			area = p
			break
		}
	}
	if area == nil {
		t.Fatal("forest map has no TREE_AREA object on its Items layer")
	}

	ctx := &app.AppContext{
		ActorManager: actors.NewManager(),
		Assets:       os.DirFS(repoRoot()),
	}
	materials := gameitems.NewMaterials()
	factory := items.NewItemAreaFactory(
		gameitems.InitItemMapWithMaterials(ctx, materials),
		gameitems.InitItemAreaMapWithMaterials(ctx, materials),
	)

	spawned, err := factory.CreateArea("TREE_AREA", area.X, area.Y, area.Width, area.Height, area.ID)
	if err != nil {
		t.Fatalf("CreateArea: %v", err)
	}
	if len(spawned) <= 1 {
		t.Fatalf("tree area spawned %d items; want multiple trees", len(spawned))
	}

	rect := image.Rect(area.X, area.Y, area.X+area.Width, area.Y+area.Height)
	seen := map[string]bool{}
	for _, item := range spawned {
		tree, ok := item.(*gameitems.TreeItem)
		if !ok {
			t.Fatalf("tree area spawned %T; want *gameitems.TreeItem", item)
		}
		if !tree.Position().In(rect) {
			t.Errorf("tree %q position %v is outside area %v", tree.ID(), tree.Position(), rect)
		}
		if tree.Materials() != materials {
			t.Errorf("tree %q does not share the map materials counter", tree.ID())
		}
		if seen[tree.ID()] {
			t.Errorf("duplicate tree id %q", tree.ID())
		}
		seen[tree.ID()] = true
	}
}

func TestDemoTilemapSpawnsResourceNodes(t *testing.T) {
	tm := loadDemoTilemap(t)
	positions := tm.GetItemsPositionID()
	if len(positions) != 67 {
		t.Fatalf("items = %d; want 66 resource nodes and 1 barrier", len(positions))
	}
	counts := map[string]int{}
	for _, p := range positions {
		counts[p.ItemType]++
	}
	if counts["TREE"] != 44 {
		t.Errorf("trees = %d; want 44", counts["TREE"])
	}
	if counts["ROCK"] != 11 {
		t.Errorf("rocks = %d; want 11", counts["ROCK"])
	}
	if counts["TREE_AREA"] != 11 {
		t.Errorf("tree areas = %d; want 11", counts["TREE_AREA"])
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
		if p.ItemType == "TREE_AREA" || p.ItemType == "barrier" {
			continue
		}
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

	got := map[image.Rectangle]bool{}
	for _, b := range sp.Bodies() {
		if !b.IsObstructive() {
			continue
		}
		for _, r := range b.CollisionPosition() {
			got[r] = true
		}
	}

	// Tiled authored the obstacle rectangles in its isometric pixel grid:
	// X and width are in tile-height units, so both double (Tilewidth/Tileheight)
	// when converted to world space.
	scale := float64(tm.Tilewidth) / float64(tm.Tileheight)
	checked := 0
	for _, layer := range tm.Layers {
		if layer == nil || layer.Name != "Obstacles" || layer.Type != "objectgroup" {
			continue
		}
		for _, obj := range layer.Objects {
			if obj == nil || obj.Gid != 0 || obj.Width <= 0 || obj.Height <= 0 {
				continue
			}
			wx := int(math.Round(obj.X * scale))
			wy := int(math.Round(obj.Y))
			ww := int(math.Round(obj.Width * scale))
			wh := int(math.Round(obj.Height))
			want := image.Rect(wx, wy, wx+ww, wy+wh)
			if !got[want] {
				t.Errorf("no obstacle body covers wall rect %v (object %d); obstacles are not converted to world space", want, obj.Id)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no rect obstacles authored on the Obstacles layer")
	}
}

func TestDemoTilemapExternalTilesetResolved(t *testing.T) {
	tm := loadDemoTilemap(t)
	if len(tm.Tilesets) != 2 {
		t.Fatalf("tilesets = %d; want 2", len(tm.Tilesets))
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
	iso := tm.Tilesets[1]
	if iso.Source != "../Isometric/Isometric.tsx" {
		t.Errorf("tileset source = %q; want ../Isometric/Isometric.tsx", iso.Source)
	}
	if len(iso.TileImages) != 228 {
		t.Errorf("isometric tileset image collection size = %d; want 228", len(iso.TileImages))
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
	quarterW, quarterH := img.Bounds().Dx(), img.Bounds().Dy()
	if quarterW <= 0 || quarterH <= 0 {
		t.Fatalf("quarter-scale canvas = %dx%d; want non-empty", quarterW, quarterH)
	}

	// Bounds are cropped to painted tiles and scaled by IsoConfig.Scale, so
	// full-scale dimensions must be four times the quarter-scale canvas (up to
	// ceiling rounding) rather than hardcoded to the current map extent.
	full := loadDemoTilemap(t)
	fullCfg := IsoConfig
	fullCfg.Scale = 1
	full.IsoProjection = isometrickit.NewTileProjection(fullCfg)
	fullImg, err := full.ParseToImage(ebiten.NewImage(320, 224))
	if err != nil {
		t.Fatalf("ParseToImage full scale error: %v", err)
	}
	fullW, fullH := fullImg.Bounds().Dx(), fullImg.Bounds().Dy()
	if fullW > quarterW*4 || fullW < quarterW*4-3 {
		t.Errorf("full-scale width = %d; want about 4x quarter-scale %d", fullW, quarterW)
	}
	if fullH > quarterH*4 || fullH < quarterH*4-3 {
		t.Errorf("full-scale height = %d; want about 4x quarter-scale %d", fullH, quarterH)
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
