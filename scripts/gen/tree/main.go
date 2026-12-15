// Command tree renders the low-poly tree sprite sheets used by
// assets/entities/items/tree.json.
//
// Run from the project root:
//
//	go run ./scripts/gen/tree
//
// Every sheet is a horizontal strip of 128x64 frames. The tree art is 48 px
// wide and centered in each frame so the fall frames have room to swing.
// Facets are flat-filled triangles, which gives the low-poly look.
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
	frameW = 128
	frameH = 64
	pivotX = 64
	pivotY = 63

	outDir = "assets/images/tree"
)

type pt struct{ x, y float64 }

type facet struct {
	pts []pt
	c   color.RGBA
}

// tree returns the tree facets in draw order: trunk first, canopy on top.
func tree() []facet {
	trunk := color.RGBA{R: 0x6b, G: 0x4f, B: 0x3a, A: 0xff}
	trunkDark := color.RGBA{R: 0x53, G: 0x3d, B: 0x2c, A: 0xff}

	fs := []facet{
		{[]pt{{pivotX - 6, 52}, {pivotX - 2, 52}, {pivotX - 2, pivotY}, {pivotX - 6, pivotY}}, trunkDark},
		{[]pt{{pivotX - 2, 52}, {pivotX + 6, 52}, {pivotX + 6, pivotY}, {pivotX - 2, pivotY}}, trunk},
	}

	light := color.RGBA{R: 0x4f, G: 0x8a, B: 0x52, A: 0xff}
	mid := color.RGBA{R: 0x3c, G: 0x6b, B: 0x40, A: 0xff}
	dark := color.RGBA{R: 0x2f, G: 0x52, B: 0x33, A: 0xff}

	// Bottom tier to top tier.
	tiers := []struct{ apexY, baseY, half float64 }{
		{26, 57, 17},
		{14, 41, 13},
		{2, 25, 8},
	}
	for _, t := range tiers {
		cx := float64(pivotX)
		apex := pt{cx, t.apexY}
		left := pt{cx - t.half, t.baseY}
		right := pt{cx + t.half, t.baseY}
		leftMid := pt{cx - t.half/3, t.baseY}
		rightMid := pt{cx + t.half/3, t.baseY}

		fs = append(fs,
			facet{[]pt{apex, left, leftMid}, light},
			facet{[]pt{apex, leftMid, rightMid}, mid},
			facet{[]pt{apex, rightMid, right}, dark},
		)
	}
	return fs
}

func rotate(p pt, deg float64) pt {
	rad := deg * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	dx, dy := p.x-pivotX, p.y-pivotY
	return pt{pivotX + dx*cos - dy*sin, pivotY + dx*sin + dy*cos}
}

func inside(t pt, a, b, c pt) bool {
	d1 := (t.x-b.x)*(a.y-b.y) - (a.x-b.x)*(t.y-b.y)
	d2 := (t.x-c.x)*(b.y-c.y) - (b.x-c.x)*(t.y-c.y)
	d3 := (t.x-a.x)*(c.y-a.y) - (c.x-a.x)*(t.y-a.y)
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}

func drawFacet(img *image.RGBA, f facet, deg float64) {
	a, b, c := rotate(f.pts[0], deg), rotate(f.pts[1], deg), rotate(f.pts[2], deg)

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

func sheet(name string, angles []float64) error {
	img := image.NewRGBA(image.Rect(0, 0, frameW*len(angles), frameH))
	facets := tree()

	for i, deg := range angles {
		frame := image.NewRGBA(image.Rect(0, 0, frameW, frameH))
		for _, f := range facets {
			drawFacet(frame, f, deg)
		}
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

func main() {
	sheets := []struct {
		name   string
		angles []float64
	}{
		{"tree-idle", []float64{0, 1.5, 0, -1.5}},
		{"tree-chop", []float64{-6, 6, -6, 6}},
		{"tree-fall", []float64{0, 15, 31, 47, 62, 74}},
	}
	for _, s := range sheets {
		if err := sheet(s.name, s.angles); err != nil {
			panic(err)
		}
	}
}
