package sprites

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/hajimehoshi/ebiten/v2"
)

func newDirectionalSprite() (*Sprite, *Sprite, *Sprite) {
	base := &Sprite{Image: ebiten.NewImage(32, 32), Loop: true}
	east := &Sprite{Image: ebiten.NewImage(32, 32), Loop: true}
	south := &Sprite{Image: ebiten.NewImage(32, 32), Loop: true}
	base.Directions = map[animation.Direction8]*Sprite{
		animation.DirectionE: east,
		animation.DirectionS: south,
	}
	return base, east, south
}

func TestSpriteDirectional(t *testing.T) {
	base, east, south := newDirectionalSprite()

	tests := []struct {
		name         string
		sprite       *Sprite
		dir          animation.Direction8
		wantSprite   *Sprite
		wantMirrored bool
		wantOK       bool
	}{
		{"exact facing uses its own sheet", base, animation.DirectionE, east, false, true},
		{"south uses the authored south sheet", base, animation.DirectionS, south, false, true},
		{"west borrows east and mirrors", base, animation.DirectionW, east, true, true},
		{"south-west borrows south-east", base, animation.DirectionSW, base, true, false},
		{"north-east has no sheet and falls back to the base", base, animation.DirectionNE, base, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, mirrored, ok := tt.sprite.Directional(tt.dir)
			if got != tt.wantSprite || mirrored != tt.wantMirrored || ok != tt.wantOK {
				t.Errorf("Directional(%v) = (%p, %v, %v); want (%p, %v, %v)",
					tt.dir, got, mirrored, ok, tt.wantSprite, tt.wantMirrored, tt.wantOK)
			}
		})
	}
}

func TestSpriteDirectionalNoSheets(t *testing.T) {
	s := &Sprite{Image: ebiten.NewImage(32, 32), Loop: true}
	got, mirrored, ok := s.Directional(animation.DirectionW)
	if got != s || mirrored || ok {
		t.Errorf("Directional(W) = (%p, %v, %v); want the sprite itself with no flip", got, mirrored, ok)
	}
}

func TestSpriteDirectionalNilSprite(t *testing.T) {
	var s *Sprite
	got, mirrored, ok := s.Directional(animation.DirectionE)
	if got != nil || mirrored || ok {
		t.Errorf("nil.Directional() = (%v, %v, %v); want (nil, false, false)", got, mirrored, ok)
	}
}

func TestGetSpritesFromAssets_Directions(t *testing.T) {
	fsys := fstest.MapFS{
		"walk.png":    {Data: pngBytes(t, 64, 32)},
		"walk-e.png":  {Data: pngBytes(t, 64, 32)},
		"walk-se.png": {Data: pngBytes(t, 64, 32)},
	}
	assets := map[string]schemas.AssetData{
		"walk": {
			Path: "walk.png",
			Directions: map[string]schemas.DirectionalAssetData{
				"e":  {Path: "walk-e.png"},
				"se": {Path: "walk-se.png"},
			},
		},
	}
	stateMap := map[string]animation.SpriteState{"walk": "walk_state"}

	got, err := GetSpritesFromAssets(fsys, assets, stateMap)
	if err != nil {
		t.Fatalf("GetSpritesFromAssets: %v", err)
	}
	base := got["walk_state"]
	if base == nil {
		t.Fatal("walk_state sprite missing")
	}
	if len(base.Directions) != 2 {
		t.Fatalf("loaded %d directional sheets; want 2", len(base.Directions))
	}
	if base.Directions[animation.DirectionE] == nil || base.Directions[animation.DirectionSE] == nil {
		t.Fatalf("missing east or south-east sheet: %v", base.Directions)
	}

	sprite, mirrored, ok := base.Directional(animation.DirectionW)
	if !ok || !mirrored || sprite != base.Directions[animation.DirectionE] {
		t.Errorf("west facing = (%p, %v, %v); want the east sheet mirrored", sprite, mirrored, ok)
	}
	if sprite, _, ok := base.Directional(animation.DirectionN); ok || sprite != base {
		t.Errorf("north facing = (%p, ok=%v); want the base sheet", sprite, ok)
	}
}

func TestGetSpritesFromAssets_UnknownDirection(t *testing.T) {
	fsys := fstest.MapFS{"walk.png": {Data: pngBytes(t, 32, 32)}}
	assets := map[string]schemas.AssetData{
		"walk": {
			Path:       "walk.png",
			Directions: map[string]schemas.DirectionalAssetData{"up": {Path: "walk.png"}},
		},
	}
	stateMap := map[string]animation.SpriteState{"walk": "walk_state"}

	if _, err := GetSpritesFromAssets(fsys, assets, stateMap); err == nil {
		t.Error("expected an error for the unknown direction \"up\"")
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}
