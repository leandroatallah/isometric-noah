package tilemap

import (
	"image"
	"image/color"
)

// overheadStripWidth is the width in source image pixels of one depth slice
// cut from an overhead tile. Narrow slices let a wall tile that runs along a
// diagonal tile edge interleave with actor sprites according to its real
// ground-contact depth instead of a single key for the whole cell.
const overheadStripWidth = 8

// computeBaseProfile returns, for each image column, the y coordinate of the
// lowest opaque pixel, or -1 when the column is fully transparent. This is the
// sprite's ground-contact line: tall tiles such as walls occupy only a border
// of the tile cell, with transparent ground filling the rest. The profile
// lets rendering depth each opaque slice from where it actually touches the
// world instead of from the tile cell corner.
func computeBaseProfile(src image.Image) []int {
	if src == nil {
		return nil
	}
	return computeBaseProfileIn(src, src.Bounds())
}

func computeBaseProfileIn(src image.Image, rect image.Rectangle) []int {
	if src == nil {
		return nil
	}
	rect = rect.Intersect(src.Bounds())
	w, h := rect.Dx(), rect.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}

	prof := make([]int, w)
	for i := range prof {
		prof[i] = -1
	}

	// Fast paths avoid the per-pixel allocation of color.Color from At.
	switch img := src.(type) {
	case *image.NRGBA:
		for x := rect.Min.X; x < rect.Max.X; x++ {
			ix := x - img.Rect.Min.X
			for y := rect.Max.Y - 1; y >= rect.Min.Y; y-- {
				iy := y - img.Rect.Min.Y
				if img.Pix[iy*img.Stride+ix*4+3] != 0 {
					prof[x-rect.Min.X] = y - rect.Min.Y
					break
				}
			}
		}
		return prof
	case *image.RGBA:
		for x := rect.Min.X; x < rect.Max.X; x++ {
			ix := x - img.Rect.Min.X
			for y := rect.Max.Y - 1; y >= rect.Min.Y; y-- {
				iy := y - img.Rect.Min.Y
				if img.Pix[iy*img.Stride+ix*4+3] != 0 {
					prof[x-rect.Min.X] = y - rect.Min.Y
					break
				}
			}
		}
		return prof
	}

	for x := rect.Min.X; x < rect.Max.X; x++ {
		for y := rect.Max.Y - 1; y >= rect.Min.Y; y-- {
			c := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			if c.A != 0 {
				prof[x-rect.Min.X] = y - rect.Min.Y
				break
			}
		}
	}
	return prof
}

// populateGridProfiles computes base profiles for every cell of a grid
// tileset from its decoded source image at load time. The decoded image is
// not retained, so profiles must be extracted now; Ebiten pixels cannot be
// read lazily outside the game loop.
func populateGridProfiles(ts *Tileset, src image.Image) {
	if ts == nil || src == nil || ts.Columns <= 0 ||
		ts.Tilewidth <= 0 || ts.Tileheight <= 0 || ts.Tilecount <= 0 {
		return
	}
	profiles := make(map[int][]int, ts.Tilecount)
	for id := 0; id < ts.Tilecount; id++ {
		tx := id % ts.Columns
		ty := id / ts.Columns
		sx := ts.Margin + tx*(ts.Tilewidth+ts.Spacing)
		sy := ts.Margin + ty*(ts.Tileheight+ts.Spacing)
		rect := image.Rect(sx, sy, sx+ts.Tilewidth, sy+ts.Tileheight)
		rect = rect.Intersect(src.Bounds())
		if rect.Empty() {
			continue
		}
		profiles[id] = computeBaseProfileIn(src, rect)
	}
	if len(profiles) > 0 {
		ts.gridProfiles = profiles
	}
}

// baseProfileFor returns the alpha base profile for a tileset tile, or nil
// when no source pixels were available (for example manually built test
// tilesets). Nil profiles keep the legacy whole-tile depth key.
func (ts *Tileset) baseProfileFor(localID, width int) []int {
	if ts == nil || localID < 0 || width <= 0 {
		return nil
	}
	var prof []int
	if ts.TileImages != nil {
		if ti := ts.TileImages[localID]; ti != nil {
			prof = ti.baseProfile
		}
	} else if ts.gridProfiles != nil {
		prof = ts.gridProfiles[localID]
	}
	if len(prof) != width {
		return nil
	}
	return prof
}

type tileStrip struct {
	x0, x1 int
	baseX  float64
	baseY  float64
}

// buildTileStrips cuts a tile's opaque ground profile into narrow horizontal
// slices. Fully transparent slices are skipped.
func buildTileStrips(profile []int, width int) []tileStrip {
	if width <= 0 || len(profile) < width {
		return nil
	}
	strips := make([]tileStrip, 0, (width+overheadStripWidth-1)/overheadStripWidth)
	for x0 := 0; x0 < width; x0 += overheadStripWidth {
		x1 := min(x0+overheadStripWidth, width)
		var sumX, sumY float64
		count := 0
		for x := x0; x < x1; x++ {
			baseY := profile[x]
			if baseY < 0 {
				continue
			}
			sumX += float64(x)
			sumY += float64(baseY)
			count++
		}
		if count == 0 {
			continue
		}
		strips = append(strips, tileStrip{
			x0:    x0,
			x1:    x1,
			baseX: sumX / float64(count),
			baseY: sumY / float64(count),
		})
	}
	return strips
}

// isoTileContactDepth translates a ground-contact pixel inside a tile image
// into the same worldX + worldY painter key used for bodies. The tile cell's
// Depth is measured at the diamond's left vertex, which in a Tiled isometric
// tile image sits at (0, imgH - TileH/2).
func isoTileContactDepth(proj IsoProjection, tileDepth, imgH int, baseX, baseY float64) int {
	if proj.TileW <= 0 || proj.TileH <= 0 {
		return tileDepth
	}
	r := float64(proj.TileW) / float64(proj.TileH)
	refY := float64(imgH) - float64(proj.TileH)/2
	dx := baseX
	dy := baseY - refY
	delta := dx*(1-1/r) + dy*(r+1)
	return tileDepth + int(roundHalfUp(delta))
}

func roundHalfUp(v float64) float64 {
	if v >= 0 {
		return float64(int(v + 0.5))
	}
	return float64(int(v - 0.5))
}
