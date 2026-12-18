package isometricphasescene

import (
	"image"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

type outlineTestTarget struct {
	*bodyphysics.CollidableBody
}

func (o *outlineTestTarget) CanInteract(body.Collidable) bool { return true }
func (o *outlineTestTarget) Interact(body.Collidable)         {}

func TestTileDiamondCornersUseTileSizeUnderFootAnchor(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	scene := NewForTest(TestOptions{IsoConfig: cfg})
	target := &outlineTestTarget{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 64, 64)),
	}
	target.SetPosition(100, 200)

	corners := scene.tileDiamondCorners(target)
	footX, footY := 100.0+32.0, 200.0+64.0
	centerX, centerY := cfg.WorldToScreenF(footX, footY, 0)
	halfW := float64(cfg.TileW) * cfg.Scale / 2
	halfH := float64(cfg.TileH) * cfg.Scale / 2

	want := [4][2]float64{
		{centerX, centerY - halfH},
		{centerX + halfW, centerY},
		{centerX, centerY + halfH},
		{centerX - halfW, centerY},
	}
	for i := range want {
		if corners[i] != want[i] {
			t.Errorf("corner[%d] = %v; want %v", i, corners[i], want[i])
		}
	}
}

func TestWorldRectDiamondCornersProjectAuthoredTileRect(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	scene := NewForTest(TestOptions{IsoConfig: cfg})
	rect := image.Rect(7934, 1408, 8190, 1536)

	corners := scene.worldRectDiamondCorners(rect)
	wantPoints := [4][2]float64{
		{7934, 1408},
		{8190, 1408},
		{8190, 1536},
		{7934, 1536},
	}
	for i, p := range wantPoints {
		sx, sy := cfg.WorldToScreenF(p[0], p[1], 0)
		if corners[i] != [2]float64{sx, sy} {
			t.Errorf("corner[%d] = %v; want [%v %v]", i, corners[i], sx, sy)
		}
	}
}
