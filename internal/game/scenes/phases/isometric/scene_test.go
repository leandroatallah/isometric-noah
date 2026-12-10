package gameisometricphase

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

// repoRoot walks up from this package (internal/game/scenes/phases/isometric).
func repoRoot() string {
	return filepath.Join("..", "..", "..", "..", "..")
}

func TestDemoTilemapLoadsAsIsometric(t *testing.T) {
	tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), "assets/tilemap/iso-000.tmj")
	if err != nil {
		t.Fatalf("LoadTilemap error: %v", err)
	}
	if tm.Orientation != "isometric" {
		t.Fatalf("orientation = %q; want isometric", tm.Orientation)
	}

	x, y, found := tm.GetPlayerStartPosition()
	if !found {
		t.Fatal("PlayerStart layer not found")
	}
	if x != 80 || y != 48 {
		t.Errorf("PlayerStart = (%d,%d); want (80,48)", x, y)
	}
}

func TestDemoTilemapRendersWithIsoProjection(t *testing.T) {
	tm, err := tilemap.LoadTilemap(os.DirFS(repoRoot()), "assets/tilemap/iso-000.tmj")
	if err != nil {
		t.Fatalf("LoadTilemap error: %v", err)
	}
	tm.IsoProjection = isometrickit.NewTileProjection(IsoConfig)

	img, err := tm.ParseToImage(ebiten.NewImage(320, 224))
	if err != nil {
		t.Fatalf("ParseToImage error: %v", err)
	}
	if img == nil {
		t.Fatal("ParseToImage returned nil image")
	}
	// Canvas is width*tilewidth by height*tileheight.
	if w, h := img.Bounds().Dx(), img.Bounds().Dy(); w != 192 || h != 96 {
		t.Errorf("canvas = %dx%d; want 192x96", w, h)
	}
}
