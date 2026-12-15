// Command rock renders the low-poly rock sprite sheets used by
// assets/entities/items/rock.json.
//
// Run from the project root:
//
//	go run ./scripts/gen/rock
//
// Every sheet is a horizontal strip of 64x64 frames. The rock is bottom-anchored
// so the reduced stage sits on the same ground point and the break frames have
// room to scatter. Facets are flat-filled triangles, which gives the low-poly
// look matching the tree resource.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const (
	frameW  = 64
	frameH  = 64
	anchorX = 32
	anchorY = 60

	outDir = "assets/images/rock"
)

type pt struct{ x, y float64 }

type facet struct {
	pts [3]pt
	c   color.RGBA
}

type segment struct {
	a, b pt
}

func scalePoint(p pt, scale float64) pt {
	return pt{
		x: anchorX + (p.x-anchorX)*scale,
		y: anchorY + (p.y-anchorY)*scale,
	}
}

// rockFacets returns the boulder facets in draw order for the given scale.
// The silhouette and interior ridges are fixed points, so every stage reads as
// the same rock at a different level of damage.
func rockFacets(scale float64) []facet {
	p := func(x, y float64) pt { return scalePoint(pt{x, y}, scale) }

	a := p(17, 34)
	b := p(30, 25)
	c := p(44, 35)
	d := p(54, 49)
	e := p(49, 60)
	f := p(14, 60)
	g := p(9, 49)
	o := p(30, 42)

	light := color.RGBA{R: 0xc9, G: 0xc3, B: 0xb4, A: 0xff}
	lightMid := color.RGBA{R: 0xae, G: 0xa8, B: 0x99, A: 0xff}
	mid := color.RGBA{R: 0x8d, G: 0x88, B: 0x7c, A: 0xff}
	midDark := color.RGBA{R: 0x72, G: 0x6e, B: 0x65, A: 0xff}
	dark := color.RGBA{R: 0x55, G: 0x52, B: 0x4c, A: 0xff}

	return []facet{
		{[3]pt{g, a, o}, mid},
		{[3]pt{a, b, o}, light},
		{[3]pt{b, c, o}, lightMid},
		{[3]pt{c, d, o}, mid},
		{[3]pt{d, e, o}, midDark},
		{[3]pt{e, f, o}, dark},
		{[3]pt{f, g, o}, midDark},
	}
}

func rockCracks(scale float64) []segment {
	p := func(x, y float64) pt { return scalePoint(pt{x, y}, scale) }
	return []segment{
		{p(24, 34), p(28, 41)},
		{p(28, 41), p(24, 47)},
		{p(39, 36), p(36, 42)},
		{p(36, 42), p(39, 49)},
	}
}

func inside(t, a, b, c pt) bool {
	cross := func(p, q, r pt) float64 {
		return (p.x-r.x)*(q.y-r.y) - (q.x-r.x)*(p.y-r.y)
	}
	d1, d2, d3 := cross(t, a, b), cross(t, b, c), cross(t, c, a)
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}

func drawFacet(img *image.RGBA, f facet) {
	a, b, c := f.pts[0], f.pts[1], f.pts[2]
	minX := int(math.Floor(math.Min(a.x, math.Min(b.x, c.x))))
	maxX := int(math.Ceil(math.Max(a.x, math.Max(b.x, c.x))))
	minY := int(math.Floor(math.Min(a.y, math.Min(b.y, c.y))))
	maxY := int(math.Ceil(math.Max(a.y, math.Max(b.y, c.y))))

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if !inside(pt{float64(x) + 0.5, float64(y) + 0.5}, a, b, c) {
				continue
			}
			if image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, f.c)
			}
		}
	}
}

func drawLine(img *image.RGBA, a, b pt, c color.RGBA) {
	x0, y0 := int(math.Round(a.x)), int(math.Round(a.y))
	x1, y1 := int(math.Round(b.x)), int(math.Round(b.y))
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		if image.Pt(x0, y0).In(img.Bounds()) {
			img.SetRGBA(x0, y0, c)
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func drawGlint(img *image.RGBA, scale float64, frame int) {
	offsets := [][2]float64{{23, 34}, {25, 36}, {27, 38}, {25, 36}}
	o := offsets[frame%len(offsets)]
	p := scalePoint(pt{o[0], o[1]}, scale)
	x, y := int(math.Round(p.x)), int(math.Round(p.y))
	glint := color.RGBA{R: 0xee, G: 0xe7, B: 0xd2, A: 0xff}
	for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		pt := image.Pt(x+d[0], y+d[1])
		if pt.In(img.Bounds()) {
			img.SetRGBA(pt.X, pt.Y, glint)
		}
	}
}

func rockFrame(scale float64, cracked bool, glint int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, frameW, frameH))
	for _, f := range rockFacets(scale) {
		drawFacet(img, f)
	}
	if cracked {
		crack := color.RGBA{R: 0x32, G: 0x30, B: 0x2d, A: 0xff}
		for _, s := range rockCracks(scale) {
			drawLine(img, s.a, s.b, crack)
		}
	}
	if glint >= 0 {
		drawGlint(img, scale, glint)
	}
	return img
}

// breakFrame scatters the rock facets outward and down while shrinking and
// fading them, ending on an empty frame so the item removes itself cleanly.
func breakFrame(progress float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, frameW, frameH))
	alpha := uint8(math.Round(255 * (1 - progress)))
	if alpha == 0 {
		return img
	}

	centerX := 31.0
	for _, f := range rockFacets(1) {
		var cx, cy float64
		for _, p := range f.pts {
			cx += p.x
			cy += p.y
		}
		cx /= 3
		cy /= 3

		dx := (cx - centerX) / 22.0 * 12.0 * progress
		dy := -14.0*progress + 82.0*progress*progress
		shardScale := 1 - 0.6*progress

		for i, p := range f.pts {
			f.pts[i] = pt{
				x: cx + (p.x-cx)*shardScale + dx,
				y: cy + (p.y-cy)*shardScale + dy,
			}
		}
		f.c.A = alpha
		drawFacet(img, f)
	}
	return img
}

func sheet(name string, frames []*image.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, frameW*len(frames), frameH))
	for i, frame := range frames {
		for y := 0; y < frameH; y++ {
			for x := 0; x < frameW; x++ {
				img.SetRGBA(i*frameW+x, y, frame.At(x, y).(color.RGBA))
			}
		}
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	out, err := os.Create(filepath.Join(outDir, name+".png"))
	if err != nil {
		return err
	}
	defer out.Close() //nolint:errcheck
	return png.Encode(out, img)
}

func stageSheet(scale float64, cracked bool) []*image.RGBA {
	frames := make([]*image.RGBA, 4)
	for i := range frames {
		frames[i] = rockFrame(scale, cracked, i)
	}
	return frames
}

func main() {
	sheets := []struct {
		name   string
		frames []*image.RGBA
	}{
		{"rock-idle", stageSheet(1, false)},
		{"rock-cracked", stageSheet(1, true)},
		{"rock-reduced", stageSheet(0.62, true)},
		{"rock-break", []*image.RGBA{
			breakFrame(0),
			breakFrame(0.2),
			breakFrame(0.4),
			breakFrame(0.6),
			breakFrame(0.8),
			breakFrame(1),
		}},
	}
	for _, s := range sheets {
		if err := sheet(s.name, s.frames); err != nil {
			panic(err)
		}
	}
}
