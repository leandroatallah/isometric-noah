package tilemap

import (
	"encoding/json"
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestPropertyUnmarshalNormalisesValueKinds(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"string", `{"name":"body_id","type":"string","value":"cow_0"}`, "cow_0"},
		{"bool", `{"name":"iso_overhead","type":"bool","value":true}`, "true"},
		{"number", `{"name":"count","type":"int","value":42}`, "42"},
		{"null", `{"name":"empty","type":"string","value":null}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var p Property
			if err := json.Unmarshal([]byte(tc.raw), &p); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if p.Value != tc.want {
				t.Fatalf("Value = %q; want %q", p.Value, tc.want)
			}
		})
	}
}

func TestIsOverheadLayerPropertyAndHook(t *testing.T) {
	tm := &Tilemap{}
	props := &Layer{Name: "Props", Properties: []Property{
		{Name: OverheadLayerProperty, Type: "bool", Value: "true"},
	}}
	plain := &Layer{Name: "Floor"}

	if !tm.IsOverheadLayer(props) {
		t.Fatal("layer with iso_overhead=true should be overhead")
	}
	if tm.IsOverheadLayer(plain) {
		t.Fatal("layer without property should not be overhead")
	}
	if tm.IsOverheadLayer(nil) {
		t.Fatal("nil layer should not be overhead")
	}

	tm.OverheadLayer = func(l *Layer) bool { return l.Name == "Floor" }
	if tm.IsOverheadLayer(props) {
		t.Fatal("hook should override property for Props")
	}
	if !tm.IsOverheadLayer(plain) {
		t.Fatal("hook should override property for Floor")
	}
}

func newOverheadFixture(t *testing.T) (*Tilemap, IsoProjection) {
	t.Helper()
	tsImg := ebiten.NewImage(64, 32)
	tsImg.Fill(color.RGBA{R: 255, A: 255})
	ts := &Tileset{
		Firstgid:    1,
		Columns:     1,
		Tilewidth:   64,
		Tileheight:  32,
		EbitenImage: tsImg,
	}
	proj := IsoProjection{TileW: 64, TileH: 32}
	tm := &Tilemap{
		Width:         2,
		Height:        2,
		Tilewidth:     64,
		Tileheight:    32,
		Orientation:   "isometric",
		IsoProjection: &proj,
		Tilesets:      []*Tileset{ts},
		Layers: []*Layer{
			{
				Name: "Floor", Visible: true, Type: "tilelayer",
				Width: 2, Height: 2,
				Data: []int{1, 0, 0, 0},
			},
			{
				Name: "Props", Visible: true, Type: "tilelayer",
				Width: 2, Height: 2,
				Data:       []int{0, 1, 1, 0},
				Properties: []Property{{Name: OverheadLayerProperty, Type: "bool", Value: "true"}},
			},
		},
		imageOptions: &ebiten.DrawImageOptions{},
	}
	return tm, proj
}

func TestIsoOverheadTilesReturnsOnlyOverheadLayersInDepthOrder(t *testing.T) {
	tm, proj := newOverheadFixture(t)

	tiles := tm.IsoOverheadTiles(proj)
	if len(tiles) != 2 {
		t.Fatalf("tiles = %d; want 2 overhead tiles", len(tiles))
	}
	// (0,1) depth = 0*64 + 2*32 = 64; (1,0) depth = 1*64 + 1*32 = 96.
	if tiles[0].Layer != "Props" || tiles[0].X != 0 || tiles[0].Y != 1 || tiles[0].Depth != 64 {
		t.Fatalf("tile[0] = %+v; want Props (0,1) depth 64", tiles[0])
	}
	if tiles[1].Layer != "Props" || tiles[1].X != 1 || tiles[1].Y != 0 || tiles[1].Depth != 96 {
		t.Fatalf("tile[1] = %+v; want Props (1,0) depth 96", tiles[1])
	}
	if tiles[0].Image == nil {
		t.Fatal("overhead tile image is nil")
	}
}

func TestParseToImageExcludesOverheadLayersFromBaseBounds(t *testing.T) {
	tm, _ := newOverheadFixture(t)
	// Drop the floor layer so only overhead content remains. The base image
	// must not be sized by overhead tiles.
	tm.Layers = tm.Layers[1:]

	img, err := tm.ParseToImage(ebiten.NewImage(320, 200))
	if err != nil {
		t.Fatalf("ParseToImage: %v", err)
	}
	if w, h := img.Bounds().Dx(), img.Bounds().Dy(); w != 1 || h != 1 {
		t.Fatalf("base canvas = %dx%d; want 1x1 (overhead excluded)", w, h)
	}
}

func TestIsoTileDrawOptionsUsesAbsoluteProjectedOrigin(t *testing.T) {
	proj := IsoProjection{TileW: 64, TileH: 32, Scale: 0.5}
	tile := IsoTile{X: 1, Y: 0, TileW: 64, TileH: 64, ImgW: 64, ImgH: 64}

	opts := tile.DrawOptions(proj)
	x, y := opts.GeoM.Apply(0, 0)
	// isoTileImageOrigin(1,0,imgH=64): left = (1-0-1)*32 = 0,
	// top = (1+0)*16 + 32 - 64 = -16. Scaled by 0.5 => (0,-8).
	if x != 0 || y != -8 {
		t.Fatalf("origin = (%.2f,%.2f); want (0,-8)", x, y)
	}
}
