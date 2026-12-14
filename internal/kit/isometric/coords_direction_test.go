package isometric_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// TestScreenVectorFromWorld_Facings checks that a world-space movement maps to
// the facing the player sees on the diamond grid. Inputs are one tile long on
// each world axis (TileW, TileH), which is the world-space step of one tile.
func TestScreenVectorFromWorld_Facings(t *testing.T) {
	cfg := isometric.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}

	tests := []struct {
		name   string
		wx, wy float64
		want   animation.Direction8
	}{
		{"world +X walks to the bottom right", 256, 0, animation.DirectionSE},
		{"world +Y walks to the bottom left", 0, 128, animation.DirectionSW},
		{"world +X -Y walks to the right", 256, -128, animation.DirectionE},
		{"world -X +Y walks to the left", -256, 128, animation.DirectionW},
		{"world -X -Y walks up", -256, -128, animation.DirectionN},
		{"world +X +Y walks down", 256, 128, animation.DirectionS},
		{"world -Y walks to the top right", 0, -128, animation.DirectionNE},
		{"world -X walks to the top left", -256, 0, animation.DirectionNW},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sx, sy := cfg.ScreenVectorFromWorld(tt.wx, tt.wy)
			got, ok := animation.Direction8FromScreenVector(sx, sy)
			if !ok {
				t.Fatalf("zero screen vector for world (%v, %v)", tt.wx, tt.wy)
			}
			if got != tt.want {
				t.Errorf("world (%v, %v) → screen (%v, %v) → %v; want %v",
					tt.wx, tt.wy, sx, sy, got, tt.want)
			}
		})
	}
}

// TestScreenVectorFromWorld_ScalesWithDistance keeps the direction when the
// world vector is longer: facing must not change with the frame's speed.
func TestScreenVectorFromWorld_ScalesWithDistance(t *testing.T) {
	cfg := isometric.IsoConfig{TileW: 256, TileH: 128}
	nearSX, nearSY := cfg.ScreenVectorFromWorld(256, 0)
	farSX, farSY := cfg.ScreenVectorFromWorld(2048, 0)
	near, _ := animation.Direction8FromScreenVector(nearSX, nearSY)
	far, _ := animation.Direction8FromScreenVector(farSX, farSY)
	if near != far {
		t.Errorf("facing changed with distance: %v vs %v", near, far)
	}
}

func TestScreenVectorFromWorld_ZeroTiles(t *testing.T) {
	cfg := isometric.IsoConfig{}
	sx, sy := cfg.ScreenVectorFromWorld(3, -4)
	if sx != 3 || sy != -4 {
		t.Errorf("ScreenVectorFromWorld without tiles = (%v, %v); want the input (3, -4)", sx, sy)
	}
}
