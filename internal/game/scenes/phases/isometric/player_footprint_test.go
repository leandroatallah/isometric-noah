package gameisometricphase

import (
	"math"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	gameplayer "github.com/boilerplate/ebiten-template/internal/game/entity/actors/player"
)

// isoFootprintCase is one actor whose collision rects must match its sprite
// when projected with the game IsoConfig.
type isoFootprintCase struct {
	name string
	path string
	// spriteWidth is the sprite frame cell width in screen pixels.
	spriteWidth float64
}

// isoFootprintCases lists the game-layer actors that run on the demo map.
// The dog path matches the unexported game-npcs sprite path.
func isoFootprintCases() []isoFootprintCase {
	return []isoFootprintCase{
		{name: "noah", path: gameplayer.NoahSpritePath, spriteWidth: 32},
		{name: "dog", path: "assets/entities/npcs/dog.json", spriteWidth: 32},
	}
}

func loadIsoFootprintData(t *testing.T, path string) schemas.SpriteData {
	t.Helper()
	data, _, err := jsonutil.ParseSpriteAndStats[actors.StatData](os.DirFS(repoRoot()), path)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	if len(data.Assets) == 0 {
		t.Fatalf("%s: no sprite states found", path)
	}
	return data
}

// TestCollisionRectsProjectToSpriteFootprint guards the actor collision rects
// against the isometric projection. Collision rects are world pixels, while
// sprites draw at 1:1 screen pixels and TileW/TileH are the map's Tiled tile
// size, so a rect authored in sprite pixels draws a diamond several times
// smaller than the sprite. The footprint diamond must be one sprite cell wide
// (and half as tall) for every state.
func TestCollisionRectsProjectToSpriteFootprint(t *testing.T) {
	for _, tc := range isoFootprintCases() {
		t.Run(tc.name, func(t *testing.T) {
			data := loadIsoFootprintData(t, tc.path)

			for state, asset := range data.Assets {
				if len(asset.CollisionRects) == 0 {
					t.Errorf("%s: no collision_rect", state)
					continue
				}

				for _, r := range asset.CollisionRects {
					w, h := projectedFootprintSize(r)
					if math.Abs(w-tc.spriteWidth) > 0.5 {
						t.Errorf("%s: footprint width = %.1f px; want %.0f px (rects are world pixels)",
							state, w, tc.spriteWidth)
					}
					if math.Abs(h-tc.spriteWidth/2) > 0.5 {
						t.Errorf("%s: footprint height = %.1f px; want %.0f px",
							state, h, tc.spriteWidth/2)
					}
				}
			}
		})
	}
}

// TestCollisionRectsCenteredOnFootAnchor keeps the projected diamond under the
// sprite instead of beside it: the rect center must sit on the body's
// bottom-center, which is where drawProjected anchors the sprite.
func TestCollisionRectsCenteredOnFootAnchor(t *testing.T) {
	for _, tc := range isoFootprintCases() {
		t.Run(tc.name, func(t *testing.T) {
			data := loadIsoFootprintData(t, tc.path)
			body := data.BodyRect

			for state, asset := range data.Assets {
				for _, r := range asset.CollisionRects {
					gotX := r.X + r.Width/2
					gotY := r.Y + r.Height/2
					wantX := body.X + body.Width/2
					wantY := body.Y + body.Height
					if gotX != wantX || gotY != wantY {
						t.Errorf("%s: collision center = (%d,%d); want foot anchor (%d,%d)",
							state, gotX, gotY, wantX, wantY)
					}
				}
			}
		})
	}
}

// projectedFootprintSize returns the width and height in screen pixels of the
// diamond a world-space rect draws with IsoConfig.
func projectedFootprintSize(r schemas.ShapeRect) (width, height float64) {
	corners := [4][2]float64{
		{float64(r.X), float64(r.Y)},
		{float64(r.X + r.Width), float64(r.Y)},
		{float64(r.X + r.Width), float64(r.Y + r.Height)},
		{float64(r.X), float64(r.Y + r.Height)},
	}

	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, c := range corners {
		sx, sy := IsoConfig.WorldToScreenF(c[0], c[1], 0)
		minX, maxX = math.Min(minX, sx), math.Max(maxX, sx)
		minY, maxY = math.Min(minY, sy), math.Max(maxY, sy)
	}
	return maxX - minX, maxY - minY
}
