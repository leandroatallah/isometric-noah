package tilemap

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return buf.Bytes()
}

func TestLoadTilemap_ExternalImageCollectionTileset(t *testing.T) {
	fsys := fstest.MapFS{
		"maps/map.json": &fstest.MapFile{Data: []byte(`{
			"width":1,"height":1,"orientation":"isometric","tilewidth":64,"tileheight":32,
			"layers":[{"data":[13],"width":1,"height":1,"type":"tilelayer","visible":true}],
			"tilesets":[{"firstgid":1,"source":"set.tsx"}]
		}`)},
		"maps/set.tsx": &fstest.MapFile{Data: []byte(`<?xml version="1.0"?>
			<tileset name="set" tilewidth="64" tileheight="32" tilecount="1" columns="0">
				<tile id="12"><image width="64" height="96" source="sprites/tall.png"/></tile>
			</tileset>`)},
		"maps/sprites/tall.png": &fstest.MapFile{Data: pngBytes(t, 64, 96)},
	}

	tm, err := LoadTilemap(fsys, "maps/map.json")
	if err != nil {
		t.Fatalf("LoadTilemap: %v", err)
	}
	ts := tm.Tilesets[0]
	if ts.Source != "set.tsx" {
		t.Fatalf("source = %q; want set.tsx", ts.Source)
	}
	ti := ts.TileImages[12]
	if ti == nil {
		t.Fatal("tile 12 image not loaded")
	}
	if ti.Width != 64 || ti.Height != 96 {
		t.Errorf("tile size = %dx%d; want 64x96", ti.Width, ti.Height)
	}
	if ti.Image.Bounds().Dx() != 64 || ti.Image.Bounds().Dy() != 96 {
		t.Errorf("image bounds = %v; want 64x96", ti.Image.Bounds())
	}
}

func TestLoadTilemap_ExternalGridTileset(t *testing.T) {
	fsys := fstest.MapFS{
		"map.json": &fstest.MapFile{Data: []byte(`{
			"width":1,"height":1,"tilewidth":16,"tileheight":16,
			"layers":[{"data":[1],"width":1,"height":1,"type":"tilelayer","visible":true}],
			"tilesets":[{"firstgid":1,"source":"set.tsx"}]
		}`)},
		"set.tsx": &fstest.MapFile{Data: []byte(`<?xml version="1.0"?>
			<tileset name="grid" tilewidth="16" tileheight="16" tilecount="1" columns="1">
				<image width="16" height="16" source="atlas.png"/>
			</tileset>`)},
		"atlas.png": &fstest.MapFile{Data: pngBytes(t, 16, 16)},
	}

	tm, err := LoadTilemap(fsys, "map.json")
	if err != nil {
		t.Fatalf("LoadTilemap: %v", err)
	}
	ts := tm.Tilesets[0]
	if ts.EbitenImage == nil {
		t.Fatal("grid tileset image not loaded")
	}
	if ts.TileImages != nil {
		t.Fatal("grid tileset should not have per-tile images")
	}
	if _, _, _, ok := tilesetGraphics(ts, 1); !ok {
		t.Fatal("tilesetGraphics failed for grid tile")
	}
}

func TestLoadTilemap_MissingExternalTileset(t *testing.T) {
	fsys := fstest.MapFS{
		"map.json": &fstest.MapFile{Data: []byte(`{
			"width":1,"height":1,"tilewidth":16,"tileheight":16,
			"layers":[{"data":[1],"width":1,"height":1,"type":"tilelayer"}],
			"tilesets":[{"firstgid":1,"source":"missing.tsx"}]
		}`)},
	}
	if _, err := LoadTilemap(fsys, "map.json"); err == nil {
		t.Fatal("expected error for missing external tileset")
	}
}

func TestIsoBounds_TallImageAndLayerOffset(t *testing.T) {
	tm := &Tilemap{
		Tilewidth: 64, Tileheight: 32,
		Tilesets: []*Tileset{{
			Firstgid: 1,
			TileImages: map[int]*TileImage{
				12: {Image: ebiten.NewImage(64, 96), Width: 64, Height: 96},
			},
		}},
		Layers: []*Layer{
			{
				Type: "tilelayer", Width: 1, Height: 1, Data: []int{13},
				OffsetX: 10, OffsetY: 5,
			},
		},
	}

	minX, minY, maxX, maxY, ok := tm.isoBounds(IsoProjection{TileW: 64, TileH: 32})
	if !ok {
		t.Fatal("isoBounds reported empty map")
	}
	// Cell top vertex (0, 0); the image is anchored half a tile left of the
	// cell coordinate (-32), and the tall 96px image is bottom-anchored:
	// top = 32-96 = -64. With offset (10, 5) → left=-22, top=-59, right=42,
	// bottom=37.
	if minX != -22 || minY != -59 || maxX != 42 || maxY != 37 {
		t.Fatalf("bounds = (%d,%d,%d,%d); want (-22,-59,42,37)", minX, minY, maxX, maxY)
	}
}

func TestParseToImage_IsoCropsAndScales(t *testing.T) {
	tm := &Tilemap{
		Width: 1, Height: 1,
		Tilewidth: 64, Tileheight: 32,
		Orientation: "isometric",
		Tilesets: []*Tileset{{
			Firstgid: 1,
			TileImages: map[int]*TileImage{
				0: {Image: ebiten.NewImage(64, 96), Width: 64, Height: 96},
			},
		}},
		Layers: []*Layer{
			{Type: "tilelayer", Width: 1, Height: 1, Data: []int{1}, Visible: true},
		},
		imageOptions:  &ebiten.DrawImageOptions{},
		IsoProjection: &IsoProjection{TileW: 64, TileH: 32, Scale: 0.5},
	}

	img, err := tm.ParseToImage(ebiten.NewImage(10, 10))
	if err != nil {
		t.Fatalf("ParseToImage: %v", err)
	}
	// Native content is 64x96 (top -64, bottom 32); at scale 0.5 → 32x48.
	if got := img.Bounds(); got.Dx() != 32 || got.Dy() != 48 {
		t.Fatalf("canvas = %v; want 32x48", got)
	}
}
