package tilemap

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestComputeBaseProfileUsesLowestOpaquePixel(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	setAlpha := func(x, y, a int) {
		img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(a)})
	}
	setAlpha(0, 3, 255) // lowest in column 0
	setAlpha(0, 1, 255) // higher pixel must not win
	setAlpha(1, 2, 10)
	setAlpha(3, 0, 255)
	// Column 2 remains fully transparent.

	got := computeBaseProfile(img)
	want := []int{3, 2, -1, 0}
	if len(got) != len(want) {
		t.Fatalf("profile = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("profile = %v; want %v", got, want)
		}
	}
}

func TestBuildTileStripsSkipsTransparentColumns(t *testing.T) {
	profile := make([]int, 20)
	for i := range profile {
		if i >= 8 && i < 16 {
			profile[i] = -1 // transparent middle chunk
			continue
		}
		profile[i] = 10 + i
	}

	strips := buildTileStrips(profile, len(profile))
	if len(strips) != 2 {
		t.Fatalf("strips = %+v; want 2 non-transparent strips", strips)
	}
	if strips[0].x0 != 0 || strips[0].x1 != 8 {
		t.Fatalf("strip[0] x = [%d,%d); want [0,8)", strips[0].x0, strips[0].x1)
	}
	if strips[1].x0 != 16 || strips[1].x1 != 20 {
		t.Fatalf("strip[1] x = [%d,%d); want [16,20)", strips[1].x0, strips[1].x1)
	}
	if strips[0].baseX < 0 || strips[0].baseX >= 8 || strips[0].baseY <= 0 {
		t.Fatalf("strip[0] base = (%.2f,%.2f); want inside first chunk", strips[0].baseX, strips[0].baseY)
	}
}

func TestIsoTileContactDepthMapsImageGroundPoint(t *testing.T) {
	proj := IsoProjection{TileW: 256, TileH: 128}
	cases := []struct {
		name         string
		baseX, baseY float64
		want         int
	}{
		{"image bottom-left maps to cell key", 0, 448, 1000},
		{"left vertex", 0, 448, 1000},
		{"bottom vertex", 128, 512, 1256}, // +TileW = 256
		{"right vertex", 256, 448, 1128},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := isoTileContactDepth(proj, 1000, 512, tc.baseX, tc.baseY)
			if got != tc.want {
				t.Fatalf("depth = %d; want %d", got, tc.want)
			}
		})
	}
}

func TestIsoOverheadTilesSlicesWallAlongOpaqueGroundBorder(t *testing.T) {
	tm, err := LoadTilemap(
		os.DirFS("../../../.."),
		"assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj",
	)
	if err != nil {
		t.Fatalf("LoadTilemap: %v", err)
	}
	proj := IsoProjection{TileW: 256, TileH: 128}
	tm.IsoProjection = &proj

	tiles := tm.IsoOverheadTiles(proj)
	const wallX, wallY = 27, 14 // woodWall_N tile from the demo map
	cellKey := wallX*proj.TileW + (wallY+1)*proj.TileH
	var wallTiles []IsoTile
	for _, tile := range tiles {
		if tile.X == wallX && tile.Y == wallY {
			wallTiles = append(wallTiles, tile)
		}
	}
	if len(wallTiles) <= 1 {
		t.Fatalf("wall slices = %d; want multiple depth slices for tall border tile", len(wallTiles))
	}

	minDepth, maxDepth := wallTiles[0].Depth, wallTiles[0].Depth
	for _, tile := range wallTiles {
		if tile.SrcX >= 160 {
			t.Fatalf("slice srcX = %d; transparent right side of tile should not be sliced", tile.SrcX)
		}
		if tile.Depth < minDepth {
			minDepth = tile.Depth
		}
		if tile.Depth > maxDepth {
			maxDepth = tile.Depth
		}
	}
	// The opaque wall base runs along the tile edge, spanning almost a full
	// tile width in worldX+worldY depth instead of one fixed cell key.
	if minDepth < cellKey || maxDepth-minDepth < 180 {
		t.Fatalf("wall slice depths = [%d,%d], cellKey=%d; want wide range around cell edge",
			minDepth, maxDepth, cellKey)
	}
}

func TestIsoOverheadTilesSkipsFullyTransparentTile(t *testing.T) {
	img := ebiten.NewImage(8, 8)
	profile := []int{-1, -1, -1, -1, -1, -1, -1, -1}
	proj := IsoProjection{TileW: 64, TileH: 32}
	tm := &Tilemap{
		Orientation:   "isometric",
		IsoProjection: &proj,
		Tilesets: []*Tileset{{
			Firstgid:  1,
			Columns:   1,
			Tilewidth: 8, Tileheight: 8,
			TileImages: map[int]*TileImage{
				0: {Image: img, Width: 8, Height: 8, baseProfile: profile},
			},
		}},
		Layers: []*Layer{{
			Name: "Props", Visible: true, Type: "tilelayer",
			Width: 1, Height: 1, Data: []int{1},
			Properties: []Property{{Name: OverheadLayerProperty, Type: "bool", Value: "true"}},
		}},
	}
	if got := tm.IsoOverheadTiles(proj); len(got) != 0 {
		t.Fatalf("tiles = %d; want fully transparent tile skipped", len(got))
	}
}

func TestIsoTileDrawOptionsCropAppliesFlips(t *testing.T) {
	proj := IsoProjection{TileW: 64, TileH: 32, Scale: 0.5}
	cases := []struct {
		name  string
		h, v  bool
		d     bool
		wantX float64
		wantY float64
	}{
		// Full image origin for X=1,Y=0,imgH=64 at half scale is (0,-8).
		// Crop starts at source x=8; transformed by each flip before scale.
		{"none", false, false, false, 4, -8},
		{"horizontal", true, false, false, 28, -8},
		{"vertical", false, true, false, 4, 24},
		{"diagonal", false, false, true, 0, -4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tile := IsoTile{
				X: 1, Y: 0,
				TileW: 64, TileH: 64, ImgW: 64, ImgH: 64,
				SrcX: 8, FlipH: tc.h, FlipV: tc.v, FlipD: tc.d,
			}
			opts := tile.DrawOptions(proj)
			x, y := opts.GeoM.Apply(0, 0)
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("cropped origin = (%.2f,%.2f); want (%.2f,%.2f)",
					x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestIsoOverheadTilesMirrorContactDepthWhenFlipped(t *testing.T) {
	img := ebiten.NewImage(64, 128)
	profile := make([]int, 64)
	for i := range profile {
		profile[i] = 112 // flat base at the tile image's left-vertex reference row
	}
	const gid = 1
	proj := IsoProjection{TileW: 64, TileH: 32}

	tm := &Tilemap{
		Orientation: "isometric",
		Tilesets: []*Tileset{{
			Firstgid: 1,
			TileImages: map[int]*TileImage{
				0: {Image: img, Width: 64, Height: 128, baseProfile: profile},
			},
		}},
	}
	newLayer := func(flipH bool) *Layer {
		rawID := gid
		if flipH {
			rawID |= flippedHorizontallyFlag
		}
		return &Layer{
			Name: "Walls", Visible: true, Type: "tilelayer",
			Width: 1, Height: 1, Data: []int{rawID},
			Properties: []Property{{Name: OverheadLayerProperty, Type: "bool", Value: "true"}},
		}
	}

	tm.Layers = []*Layer{newLayer(false)}
	normal := tm.IsoOverheadTiles(proj)
	tm.Layers = []*Layer{newLayer(true)}
	flipped := tm.IsoOverheadTiles(proj)
	if len(normal) == 0 || len(normal) != len(flipped) {
		t.Fatalf("normal slices=%d flipped slices=%d; want equal non-zero", len(normal), len(flipped))
	}

	normalBySrc := make(map[int]int, len(normal))
	for _, tile := range normal {
		normalBySrc[tile.SrcX] = tile.Depth
	}
	for _, tile := range flipped {
		wantDepth, ok := normalBySrc[tile.SrcX]
		if !ok {
			t.Fatalf("flipped slice srcX=%d has no normal counterpart", tile.SrcX)
		}
		avgBaseX := float64(tile.SrcX) + float64(overheadStripWidth-1)/2
		mirroredX := float64(tile.ImgW) - avgBaseX
		const cellDepth = 32 // (x=0,y=0) left-vertex depth: 0*64 + (0+1)*32
		want := isoTileContactDepth(proj, cellDepth, tile.ImgH, mirroredX, 112)
		if want == wantDepth {
			t.Fatalf("test fixture lacks asymmetric depth: srcX=%d normal=%d mirrored=%d",
				tile.SrcX, wantDepth, want)
		}
		if tile.Depth != want {
			t.Fatalf("flipped slice srcX=%d depth=%d; want mirrored depth %d",
				tile.SrcX, tile.Depth, want)
		}
	}
}
