package tilemap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"io/fs"
	"log"
	"math"
	"path/filepath"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

func (t *Tilemap) ParseToImage(screen *ebiten.Image) (*ebiten.Image, error) {
	if _, err := t.isTilemapValid(); err != nil {
		return nil, err
	}

	useIso := t.IsoProjection != nil && t.Orientation == "isometric"

	var result *ebiten.Image
	if useIso {
		minX, minY, maxX, maxY, ok := t.isoBounds(*t.IsoProjection)
		if !ok {
			// Empty map: keep the smallest valid canvas.
			result = ebiten.NewImage(1, 1)
		} else {
			scale := t.IsoProjection.ScaleOr1()
			width := max(1, int(math.Ceil(float64(maxX-minX)*scale)))
			height := max(1, int(math.Ceil(float64(maxY-minY)*scale)))
			result = ebiten.NewImage(width, height)
			t.isoOriginX, t.isoOriginY = float64(minX), float64(minY)
			t.baseGeoM.Reset()
			t.baseGeoM.Translate(float64(minX)*scale, float64(minY)*scale)
		}
	} else {
		// Use the first layer to determine map dimensions. This assumes all layers are the same size.
		mapWidth := t.Layers[0].Width * t.Tilewidth
		mapHeight := t.Layers[0].Height * t.Tileheight
		result = ebiten.NewImage(mapWidth, mapHeight)
		t.baseGeoM.Reset()
	}

	for _, layer := range t.Layers {
		if !layer.Visible {
			continue
		}

		if t.LayerFilter != nil && !t.LayerFilter(layer.Name) {
			continue
		}

		if useIso {
			t.ParseBaseIso(layer, result, *t.IsoProjection)
		} else {
			t.ParseBase(layer, result)
		}
	}

	// Reset to sync camera
	t.Reset(screen)

	return result, nil
}

// isoEntry is one paintable tile, kept separate so tiles can be sorted by
// depth before drawing.
type isoEntry struct {
	tile  *ebiten.Image
	flipH bool
	flipV bool
	flipD bool
	tileW int
	tileH int
	imgH  int
	depth int
	x, y  int
}

// isoTileImageOrigin returns the native (pre-scale) top-left corner of a tile
// image in the projected map canvas. Tiled anchors isometric tile images by
// their bottom-left corner, offset half a tile to the left of the cell's
// coordinate, so the image's top vertex lands on the projected cell vertex.
// That is the same vertex the world-space projection (used by actors and
// collision debug boxes) produces for the cell, which keeps tiles and bodies
// aligned.
func isoTileImageOrigin(
	proj IsoProjection, tileX, tileY, imgH int, offsetX, offsetY float64,
) (left, top float64) {
	halfW := float64(proj.TileW) / 2
	halfH := float64(proj.TileH) / 2
	left = float64(tileX-tileY)*halfW - halfW + offsetX
	top = float64(tileX+tileY)*halfH + float64(proj.TileH) - float64(imgH) + offsetY
	return left, top
}

// isoBounds returns the native (pre-scale) pixel bounds of every painted tile,
// including tall images and per-layer offsets. The bounds are used to crop the
// pre-rendered map canvas to its visible content.
func (t *Tilemap) isoBounds(proj IsoProjection) (minX, minY, maxX, maxY int, ok bool) {
	first := true
	for _, layer := range t.Layers {
		if layer.Type != "tilelayer" {
			continue
		}
		for i, rawID := range layer.Data {
			if rawID == 0 {
				continue
			}
			tileID, _, _, _ := extractGIDAndFlags(rawID)
			if tileID == 0 {
				continue
			}
			ts := t.findTileset(tileID)
			_, imgW, imgH, found := tilesetGraphics(ts, tileID)
			if !found {
				continue
			}

			tx := i % layer.Width
			ty := i / layer.Width
			left, top := isoTileImageOrigin(proj, tx, ty, imgH, layer.OffsetX, layer.OffsetY)
			right := left + float64(imgW)
			bottom := top + float64(imgH)

			if first {
				minX, minY = int(math.Floor(left)), int(math.Floor(top))
				maxX, maxY = int(math.Ceil(right)), int(math.Ceil(bottom))
				first = false
				continue
			}
			minX = min(minX, int(math.Floor(left)))
			minY = min(minY, int(math.Floor(top)))
			maxX = max(maxX, int(math.Ceil(right)))
			maxY = max(maxY, int(math.Ceil(bottom)))
		}
	}
	return minX, minY, maxX, maxY, !first
}

// findTileset returns the tileset that applies to the given gid.
// Assumes t.Tilesets are sorted by Firstgid ascending.
func (t *Tilemap) findTileset(gid int) *Tileset {
	if gid <= 0 {
		return nil
	}
	var tileset *Tileset
	for _, ts := range t.Tilesets {
		if gid >= ts.Firstgid {
			tileset = ts
		} else {
			// Since sorted ascending, once gid < Firstgid, we can stop.
			break
		}
	}
	// tileset can be nil if no Firstgid <= gid
	return tileset
}

// tilesetSourceRect computes the source rectangle inside the tileset image for the given gid.
// Returns the rect and the local tile width/height for convenience.
func tilesetSourceRect(ts *Tileset, gid int) image.Rectangle {
	localTileID := gid - ts.Firstgid
	tileX := localTileID % ts.Columns
	tileY := localTileID / ts.Columns
	sx := ts.Margin + tileX*(ts.Tilewidth+ts.Spacing)
	sy := ts.Margin + tileY*(ts.Tileheight+ts.Spacing)
	return image.Rect(sx, sy, sx+ts.Tilewidth, sy+ts.Tileheight)
}

// tilesetSourceID returns the tile ID (zero-based numbering)
func tilesetSourceID(ts *Tileset, gid int) int {
	return gid - ts.Firstgid
}

// tilesetGraphics returns the image and pixel size for gid. Grid tilesets
// return a sub-image of EbitenImage; image-collection tilesets return the
// per-tile image and its own dimensions.
func tilesetGraphics(ts *Tileset, gid int) (img *ebiten.Image, width, height int, ok bool) {
	if ts == nil || gid < ts.Firstgid {
		return nil, 0, 0, false
	}
	localID := gid - ts.Firstgid

	if ts.TileImages != nil {
		ti := ts.TileImages[localID]
		if ti == nil || ti.Image == nil {
			return nil, 0, 0, false
		}
		return ti.Image, ti.Width, ti.Height, true
	}

	if ts.EbitenImage == nil || ts.Columns <= 0 || ts.Tilewidth <= 0 || ts.Tileheight <= 0 {
		return nil, 0, 0, false
	}
	if ts.Tilecount > 0 && localID >= ts.Tilecount {
		return nil, 0, 0, false
	}

	srcRect := tilesetSourceRect(ts, gid)
	if !srcRect.In(ts.EbitenImage.Bounds()) {
		return nil, 0, 0, false
	}
	return ts.EbitenImage.SubImage(srcRect).(*ebiten.Image), ts.Tilewidth, ts.Tileheight, true
}

// applyFlips applies Tiled's flipping/rotation to the DrawImageOptions.
// w and h are the tile width and height.
func applyFlips(op *ebiten.DrawImageOptions, h, v, d bool, tileW, tileH float64) {
	if d {
		// Diagonal flip: Swap x and y axis
		op.GeoM.SetElement(0, 0, 0)
		op.GeoM.SetElement(0, 1, 1)
		op.GeoM.SetElement(1, 0, 1)
		op.GeoM.SetElement(1, 1, 0)
	}

	if h {
		op.GeoM.Scale(-1, 1)
		// Translate back to positive coordinates
		// For standard tiles, let's use the dimension along the X axis.
		wd := tileW
		if d {
			wd = tileH
		}
		op.GeoM.Translate(wd, 0)
	}

	if v {
		op.GeoM.Scale(1, -1)
		hd := tileH
		if d {
			hd = tileW
		}
		op.GeoM.Translate(0, hd)
	}
}

func (t *Tilemap) ParseBase(layer *Layer, result *ebiten.Image) {
	if layer == nil || result == nil {
		return
	}

	for i, rawID := range layer.Data {
		if rawID == 0 {
			continue
		}

		tileID, flipH, flipV, flipD := extractGIDAndFlags(rawID)
		if tileID == 0 {
			continue
		}

		ts := t.findTileset(tileID)
		if ts == nil {
			continue
		}

		tile, _, _, ok := tilesetGraphics(ts, tileID)
		if !ok {
			continue
		}

		op := &ebiten.DrawImageOptions{}
		applyFlips(op, flipH, flipV, flipD, float64(ts.Tilewidth), float64(ts.Tileheight))

		// Then translate to position
		x := i % layer.Width
		y := i / layer.Width
		dx := float64(x * ts.Tilewidth)
		dy := float64(y * ts.Tileheight)
		op.GeoM.Translate(dx, dy)

		result.DrawImage(tile, op)
	}
}

func (t *Tilemap) ParseItems(layer *Layer, result *ebiten.Image) {
	if layer == nil || result == nil || !layer.Visible {
		return
	}

	for _, obj := range layer.Objects {
		rawID := obj.Gid
		if rawID == 0 {
			continue
		}

		gid, flipH, flipV, flipD := extractGIDAndFlags(rawID)
		if gid == 0 {
			continue
		}

		ts := t.findTileset(gid)
		if ts == nil {
			continue
		}

		tileImg, _, _, ok := tilesetGraphics(ts, gid)
		if !ok {
			continue
		}

		op := &ebiten.DrawImageOptions{}
		applyFlips(op, flipH, flipV, flipD, float64(ts.Tilewidth), float64(ts.Tileheight))
		op.GeoM.Translate(obj.X, obj.Y-obj.Height)

		result.DrawImage(tileImg, op)
	}
}

func (t *Tilemap) Reset(_ *ebiten.Image) {
	if t.imageOptions == nil {
		t.imageOptions = &ebiten.DrawImageOptions{}
	}
	t.imageOptions.GeoM = t.baseGeoM
}

func LoadTilemap(fsys fs.FS, path string) (*Tilemap, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, err
	}

	var tilemap Tilemap
	if err := json.Unmarshal(data, &tilemap); err != nil {
		return nil, err
	}
	tilemap.imageOptions = &ebiten.DrawImageOptions{}

	// After loading the tilemap structure, resolve tilesets. External TSX
	// files (including image-collection tilesets) are loaded relative to the
	// map; inline tilesets load their grid image relative to the map too.
	for _, ts := range tilemap.Tilesets {
		if ts.Source != "" {
			if err := loadExternalTileset(fsys, filepath.Dir(path), ts); err != nil {
				return nil, err
			}
			continue
		}
		if ts.Image == "" {
			continue
		}
		imagePath := filepath.Join(filepath.Dir(path), ts.Image)
		img, err := loadImage(fsys, imagePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load tileset image %s: %w", imagePath, err)
		}
		ts.EbitenImage = img
	}

	return &tilemap, nil
}

// loadImage is a helper function to load an image from a file path.
func loadImage(fsys fs.FS, path string) (*ebiten.Image, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	return ebiten.NewImageFromImage(img), nil
}

func (t *Tilemap) isTilemapValid() (bool, error) {
	if t == nil {
		return false, fmt.Errorf("the tilemap was not initialized")
	}
	if len(t.Layers) == 0 || len(t.Tilesets) == 0 {
		return false, fmt.Errorf("tilemap is not valid")
	}

	return true, nil
}

func (t *Tilemap) FindLayerByName(name string) (*Layer, bool) {
	if valid, err := t.isTilemapValid(); !valid {
		log.Printf("tilemap is not valid: %v", err)
		return nil, false
	}

	for _, layer := range t.Layers {
		if !layer.Visible {
			continue
		}

		if layer.Name == name {
			return layer, true
		}
	}

	return nil, false
}

// ParseBaseIso renders a tile layer onto result using the diamond-grid isometric projection
// defined by proj. It is the isometric counterpart of ParseBase.
//
// Each tile at grid position (tileX, tileY) is converted to world pixels
// (wx = tileX*proj.TileW, wy = tileY*proj.TileH) and then projected to screen:
//
//	sx = proj.OriginX + (wx - wy) * halfW / halfH
//	sy = proj.OriginY + (wx + wy) / 2
//
// The tile sprite is drawn with its top-left corner at (sx, sy - tileHeight).
func (t *Tilemap) ParseBaseIso(layer *Layer, result *ebiten.Image, proj IsoProjection) {
	if layer == nil || result == nil {
		return
	}

	scale := proj.ScaleOr1()
	entries := make([]isoEntry, 0, len(layer.Data))

	for i, rawID := range layer.Data {
		if rawID == 0 {
			continue
		}

		tileID, flipH, flipV, flipD := extractGIDAndFlags(rawID)
		if tileID == 0 {
			continue
		}

		ts := t.findTileset(tileID)
		tile, imgW, imgH, ok := tilesetGraphics(ts, tileID)
		if !ok {
			continue
		}

		tileX := i % layer.Width
		tileY := i / layer.Width

		entries = append(entries, isoEntry{
			tile:  tile,
			flipH: flipH,
			flipV: flipV,
			flipD: flipD,
			tileW: imgW,
			tileH: imgH,
			imgH:  imgH,
			depth: tileX + tileY,
			x:     tileX,
			y:     tileY,
		})
	}

	// Painter's order: lower x+y is further back. Ties keep map order.
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].depth != entries[j].depth {
			return entries[i].depth < entries[j].depth
		}
		return entries[i].x < entries[j].x
	})

	for _, e := range entries {
		// Tiled anchors the image's bottom-left at the cell's bottom-left
		// bounding corner, which puts its top vertex on the projected cell
		// vertex. This lets tall sprites such as walls and stairs overhang
		// upward while floor tiles align exactly with world-space bodies.
		left, top := isoTileImageOrigin(proj, e.x, e.y, e.imgH, layer.OffsetX, layer.OffsetY)

		op := &ebiten.DrawImageOptions{}
		applyFlips(op, e.flipH, e.flipV, e.flipD, float64(e.tileW), float64(e.tileH))
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(
			(left-t.isoOriginX)*scale,
			(top-t.isoOriginY)*scale,
		)

		result.DrawImage(e.tile, op)
	}
}
