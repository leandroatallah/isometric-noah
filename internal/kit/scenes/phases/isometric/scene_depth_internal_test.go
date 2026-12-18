package isometricphasescene

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/hajimehoshi/ebiten/v2"
)

func newDepthTestTilemap() *tilemap.Tilemap {
	ts := &tilemap.Tileset{
		Firstgid:    1,
		Columns:     1,
		Tilewidth:   64,
		Tileheight:  32,
		EbitenImage: ebiten.NewImage(64, 32),
	}
	proj := tilemap.IsoProjection{TileW: 64, TileH: 32}
	return &tilemap.Tilemap{
		Width:         3,
		Height:        1,
		Tilewidth:     64,
		Tileheight:    32,
		Orientation:   "isometric",
		IsoProjection: &proj,
		Tilesets:      []*tilemap.Tileset{ts},
		Layers: []*tilemap.Layer{
			{
				Name: "Floor", Visible: true, Type: "tilelayer",
				Width: 3, Height: 1, Data: []int{1, 1, 1},
			},
			{
				Name: "Props", Visible: true, Type: "tilelayer",
				Width: 3, Height: 1, Data: []int{1, 0, 1},
				Properties: []tilemap.Property{
					{Name: tilemap.OverheadLayerProperty, Type: "bool", Value: "true"},
				},
			},
		},
	}
}

func TestBuildIsoDrawItemsInterleavesOverheadTilesAndHighlight(t *testing.T) {
	scene := NewForTest(TestOptions{})
	// Body 32x32 at (32,0): foot centre = (48,32), depth 80.
	target := &outlineTestTarget{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 32, 32)),
	}
	target.SetPosition(32, 0)
	scene.interactTarget = target

	items := scene.buildIsoDrawItems(newDepthTestTilemap(), []body.Collidable{target})
	sortIsoDrawItems(items)

	// Tile (0,0) depth 32 (behind); outline + body depth 80; tile (2,0) depth 160.
	wantKinds := []int{isoItemTile, isoItemOutline, isoItemBody, isoItemTile}
	wantDepths := []int{32, 80, 80, 160}
	if len(items) != len(wantKinds) {
		t.Fatalf("items = %d; want %d", len(items), len(wantKinds))
	}
	for i := range wantKinds {
		if items[i].kind != wantKinds[i] || items[i].depth != wantDepths[i] {
			t.Fatalf("item[%d] = (kind=%d,depth=%d); want (kind=%d,depth=%d)",
				i, items[i].kind, items[i].depth, wantKinds[i], wantDepths[i])
		}
	}
}

func TestBuildIsoDrawItemsOutlineTieBreaksBeforeTargetBody(t *testing.T) {
	scene := NewForTest(TestOptions{})
	target := &outlineTestTarget{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16)),
	}
	target.SetPosition(0, 0)
	scene.interactTarget = target

	items := scene.buildIsoDrawItems(nil, []body.Collidable{target})
	sortIsoDrawItems(items)

	if len(items) != 2 {
		t.Fatalf("items = %d; want outline + body", len(items))
	}
	if items[0].kind != isoItemOutline || items[1].kind != isoItemBody {
		t.Fatalf("order = [%d,%d]; want [outline,body]", items[0].kind, items[1].kind)
	}
	if items[0].depth != items[1].depth {
		t.Fatalf("outline depth %d != body depth %d; want tie", items[0].depth, items[1].depth)
	}
}

func TestBuildIsoDrawItemsInterleavesWallDepthSlicesWithBody(t *testing.T) {
	tm, err := tilemap.LoadTilemap(
		os.DirFS("../../../../.."),
		"assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj",
	)
	if err != nil {
		t.Fatalf("LoadTilemap: %v", err)
	}
	proj := tilemap.IsoProjection{TileW: 256, TileH: 128}
	tm.IsoProjection = &proj

	// Restrict the map to the single border wall tile from the demo house so
	// the test isolates one wall's slices from every other map overhead.
	const wallX, wallY = 27, 14
	var gid int
	for _, layer := range tm.Layers {
		if layer != nil && layer.Name == "Walls" {
			gid = layer.Data[wallY*layer.Width+wallX]
			break
		}
	}
	if gid == 0 {
		t.Fatal("demo wall tile not found")
	}
	data := make([]int, 60*32)
	data[wallY*60+wallX] = gid
	tm.Layers = []*tilemap.Layer{{
		Name: "Walls", Visible: true, Type: "tilelayer",
		Width: 60, Height: 32, Data: data,
		Properties: []tilemap.Property{
			{Name: tilemap.OverheadLayerProperty, Type: "bool", Value: "true"},
		},
	}}

	slices := tm.IsoOverheadTiles(proj)
	if len(slices) <= 1 {
		t.Fatalf("wall slices = %d; want split border wall", len(slices))
	}
	midDepth := (slices[0].Depth + slices[len(slices)-1].Depth) / 2

	scene := NewForTest(TestOptions{})
	target := &outlineTestTarget{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 32, 32)),
	}
	// Foot centre depth = x + 16 + y + 32 = x + y + 48.
	target.SetPosition(midDepth-48, 0)
	scene.interactTarget = target

	items := scene.buildIsoDrawItems(tm, []body.Collidable{target})
	sortIsoDrawItems(items)
	bodyIdx := -1
	for i, it := range items {
		if it.kind == isoItemBody {
			bodyIdx = i
			break
		}
	}
	if bodyIdx <= 0 || bodyIdx >= len(items)-1 {
		t.Fatalf("body at index %d of %d; want wall slices both before and after body",
			bodyIdx, len(items))
	}
}
