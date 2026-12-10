package isometric

import "github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"

// NewTileProjection converts an IsoConfig into the tilemap package's IsoProjection
// type. Use this in kit/game-layer code to avoid constructing IsoProjection directly.
//
// Example:
//
//	tm.IsoProjection = isometric.NewTileProjection(isometric.DefaultIsoConfig())
func NewTileProjection(cfg IsoConfig) *tilemap.IsoProjection {
	return &tilemap.IsoProjection{
		TileW:   cfg.TileW,
		TileH:   cfg.TileH,
		OriginX: cfg.OriginX,
		OriginY: cfg.OriginY,
		Scale:   cfg.ScaleOr1(),
	}
}
