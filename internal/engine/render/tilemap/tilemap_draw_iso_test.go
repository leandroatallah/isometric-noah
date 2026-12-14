package tilemap

import (
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// makeIsoTilemap builds a minimal tilemap with one tile layer of the given size.
// The tileset is a solid-colour single-tile image of tileW×tileH pixels.
func makeIsoTilemap(cols, rows, tileW, tileH int, data []int, tileColor color.Color) *Tilemap {
	tsImg := ebiten.NewImage(tileW, tileH)
	tsImg.Fill(tileColor)

	ts := &Tileset{
		Firstgid:    1,
		Columns:     1,
		Tilewidth:   tileW,
		Tileheight:  tileH,
		Imagewidth:  tileW,
		Imageheight: tileH,
		EbitenImage: tsImg,
	}

	layer := &Layer{
		Name:    "Ground",
		Visible: true,
		Type:    "tilelayer",
		Width:   cols,
		Height:  rows,
		Data:    data,
	}

	proj := &IsoProjection{TileW: tileW, TileH: tileH}

	tm := &Tilemap{
		Width:         cols,
		Height:        rows,
		Tilewidth:     tileW,
		Tileheight:    tileH,
		Orientation:   "isometric",
		IsoProjection: proj,
		Tilesets:      []*Tileset{ts},
		Layers:        []*Layer{layer},
		imageOptions:  &ebiten.DrawImageOptions{},
	}
	return tm
}

func TestIsoProjectionStruct(t *testing.T) {
	proj := IsoProjection{TileW: 64, TileH: 32, OriginX: 10, OriginY: 20}
	if proj.TileW != 64 || proj.TileH != 32 || proj.OriginX != 10 || proj.OriginY != 20 {
		t.Errorf("IsoProjection fields wrong: %+v", proj)
	}
}

func TestOrientationFieldParsed(t *testing.T) {
	// Verify the struct tag picks up the orientation field (simulated via direct assignment).
	tm := &Tilemap{Orientation: "isometric"}
	if tm.Orientation != "isometric" {
		t.Errorf("Orientation field: want isometric, got %q", tm.Orientation)
	}
}

func TestParseBaseIso_TileZeroZero(t *testing.T) {
	// A single tile at grid (0,0) should be drawn without panic.
	// Structural check: result image is non-nil and has the expected canvas size.
	tsImg := ebiten.NewImage(64, 32)
	tsImg.Fill(color.RGBA{R: 255, A: 255})

	ts := &Tileset{
		Firstgid:    1,
		Columns:     1,
		Tilewidth:   64,
		Tileheight:  32,
		EbitenImage: tsImg,
	}
	layer := &Layer{
		Name: "Base", Visible: true, Type: "tilelayer",
		Width: 1, Height: 1,
		Data: []int{1},
	}
	proj := IsoProjection{TileW: 64, TileH: 32, OriginX: 0, OriginY: 32}
	tm := &Tilemap{
		Width: 1, Height: 1,
		Tilewidth: 64, Tileheight: 32,
		Tilesets:     []*Tileset{ts},
		imageOptions: &ebiten.DrawImageOptions{},
	}
	result := ebiten.NewImage(128, 128)
	// Must not panic.
	tm.ParseBaseIso(layer, result, proj)

	if result.Bounds().Dx() != 128 || result.Bounds().Dy() != 128 {
		t.Errorf("result canvas size changed unexpectedly: %v", result.Bounds())
	}
}

func TestParseBaseIso_TileOneZero(t *testing.T) {
	// Two-column layer: empty tile at (0,0), filled tile at (1,0).
	// Verify no panic and canvas dimensions are intact.
	tsImg := ebiten.NewImage(64, 32)
	tsImg.Fill(color.RGBA{G: 255, A: 255})
	ts := &Tileset{
		Firstgid: 1, Columns: 1,
		Tilewidth: 64, Tileheight: 32,
		EbitenImage: tsImg,
	}
	layer := &Layer{
		Name: "Base", Visible: true, Type: "tilelayer",
		Width: 2, Height: 1,
		Data: []int{0, 1},
	}
	proj := IsoProjection{TileW: 64, TileH: 32, OriginX: 0, OriginY: 32}
	tm := &Tilemap{
		Width: 2, Height: 1,
		Tilewidth: 64, Tileheight: 32,
		Tilesets:     []*Tileset{ts},
		imageOptions: &ebiten.DrawImageOptions{},
	}
	result := ebiten.NewImage(400, 200)
	tm.ParseBaseIso(layer, result, proj) // must not panic
	if result.Bounds().Dx() != 400 {
		t.Errorf("unexpected canvas width: %d", result.Bounds().Dx())
	}
}

func TestParseBaseIso_NilSafety(t *testing.T) {
	tm := &Tilemap{}
	proj := IsoProjection{TileW: 64, TileH: 32}
	// Should not panic
	tm.ParseBaseIso(nil, nil, proj)
	tm.ParseBaseIso(&Layer{}, nil, proj)
}

func TestParseToImage_IsoBranch(t *testing.T) {
	// ParseToImage should delegate to ParseBaseIso when Orientation=isometric and IsoProjection set.
	tm := makeIsoTilemap(2, 1, 64, 32, []int{1, 1}, color.RGBA{B: 255, A: 255})
	screen := ebiten.NewImage(400, 200)

	img, err := tm.ParseToImage(screen)
	if err != nil {
		t.Fatalf("ParseToImage failed: %v", err)
	}
	if img == nil {
		t.Fatal("expected non-nil image")
	}
}

// TestIsoTileImageOriginAnchorsToProjectedCell pins the Tiled tile-image
// anchoring contract: the image is placed half a tile left of the cell's
// coordinate, so its top vertex and bottom edge line up with the world-space
// projection of the cell. Actors and collision debug boxes are projected with
// that same formula, so this is what keeps tiles, sprites, and boxes together.
func TestIsoTileImageOriginAnchorsToProjectedCell(t *testing.T) {
	proj := IsoProjection{TileW: 256, TileH: 128}
	halfW := float64(proj.TileW) / 2
	halfH := float64(proj.TileH) / 2

	cases := []struct {
		name               string
		tileX, tileY, imgH int
		wantLeft, wantTop  float64
	}{
		{name: "origin", tileX: 0, tileY: 0, imgH: 128, wantLeft: -128, wantTop: 0},
		{name: "crate", tileX: 34, tileY: 15, imgH: 512, wantLeft: 2304, wantTop: 2752},
		{name: "wall", tileX: 29, tileY: 16, imgH: 512, wantLeft: 1536, wantTop: 2496},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			left, top := isoTileImageOrigin(proj, tc.tileX, tc.tileY, tc.imgH, 0, 0)
			if left != tc.wantLeft || top != tc.wantTop {
				t.Fatalf("origin = (%.0f,%.0f); want (%.0f,%.0f)",
					left, top, tc.wantLeft, tc.wantTop)
			}

			// The image's top vertex must equal the projected cell's top vertex.
			cellTopX := float64(tc.tileX-tc.tileY) * halfW
			if got := left + halfW; got != cellTopX {
				t.Errorf("image top vertex x = %.0f; want cell top vertex %.0f", got, cellTopX)
			}

			// The image's bottom edge must equal the projected cell's bottom.
			cellBottomY := float64(tc.tileX+tc.tileY)*halfH + float64(proj.TileH)
			if got := top + float64(tc.imgH); got != cellBottomY {
				t.Errorf("image bottom y = %.0f; want cell bottom %.0f", got, cellBottomY)
			}
		})
	}
}

func TestParseToImage_OrthogonalUnchanged(t *testing.T) {
	// A tilemap with no Orientation set must still work (orthogonal path).
	tsImg := ebiten.NewImage(16, 16)
	tsImg.Fill(color.White)
	ts := &Tileset{
		Firstgid: 1, Columns: 1,
		Tilewidth: 16, Tileheight: 16,
		EbitenImage: tsImg,
	}
	tm := &Tilemap{
		Width: 2, Height: 2,
		Tilewidth: 16, Tileheight: 16,
		Tilesets: []*Tileset{ts},
		Layers: []*Layer{{
			Name: "Base", Visible: true, Type: "tilelayer",
			Width: 2, Height: 2,
			Data: []int{1, 1, 1, 1},
		}},
		imageOptions: &ebiten.DrawImageOptions{},
		// Orientation is "" (zero value) and IsoProjection is nil
	}
	screen := ebiten.NewImage(100, 100)
	img, err := tm.ParseToImage(screen)
	if err != nil {
		t.Fatalf("orthogonal ParseToImage failed: %v", err)
	}
	// Canvas should be 32×32 (2*16 × 2*16)
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
		t.Errorf("expected 32×32, got %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
}
