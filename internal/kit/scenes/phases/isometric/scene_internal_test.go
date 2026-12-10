package isometricphasescene

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func TestApplyIsoProjection(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32, OriginX: 5, OriginY: 7}

	t.Run("installs on isometric map", func(t *testing.T) {
		tm := &tilemap.Tilemap{Orientation: "isometric"}
		if !applyIsoProjection(tm, cfg) {
			t.Fatal("expected projection to be installed")
		}
		if tm.IsoProjection == nil {
			t.Fatal("IsoProjection is nil after install")
		}
		want := isometrickit.NewTileProjection(cfg)
		if *tm.IsoProjection != *want {
			t.Errorf("IsoProjection = %+v; want %+v", *tm.IsoProjection, *want)
		}
	})

	t.Run("skips nil map", func(t *testing.T) {
		if applyIsoProjection(nil, cfg) {
			t.Error("expected false for nil tilemap")
		}
	})

	t.Run("skips orthogonal map", func(t *testing.T) {
		tm := &tilemap.Tilemap{Orientation: "orthogonal"}
		if applyIsoProjection(tm, cfg) {
			t.Error("expected false for orthogonal tilemap")
		}
		if tm.IsoProjection != nil {
			t.Error("orthogonal tilemap must not receive an iso projection")
		}
	})

	t.Run("keeps existing projection", func(t *testing.T) {
		existing := isometrickit.NewTileProjection(isometrickit.IsoConfig{TileW: 128, TileH: 64})
		tm := &tilemap.Tilemap{Orientation: "isometric", IsoProjection: existing}
		if applyIsoProjection(tm, cfg) {
			t.Error("expected false when a projection is already configured")
		}
		if tm.IsoProjection != existing {
			t.Error("existing projection must be preserved")
		}
	})
}
