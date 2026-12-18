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

		// Overhead layers are not baked into the base image. The scene draws
		// their tiles individually so they can be depth-sorted with bodies.
		if useIso && t.IsOverheadLayer(layer) {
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

// IsoTile is one painted tile slice in an isometric layer. It carries
// everything needed to draw the slice at its projected position and to
// depth-sort it against bodies using the same worldX+worldY painter key.
type IsoTile struct {
	Layer   string
	X, Y    int
	Image   *ebiten.Image
	FlipH   bool
	FlipV   bool
	FlipD   bool
	TileW   int
	TileH   int
	ImgW    int
	ImgH    int
	OffsetX float64
	OffsetY float64
	// SrcX/SrcY locate Image's crop inside the full tile image. Zero for a
	// whole tile; non-zero for overhead depth slices.
	SrcX int
	SrcY int

	// Depth is the world-space painter key (worldX + worldY) at the slice's
	// ground contact. A whole tile uses its cell anchor; overhead slices use
	// their opaque base line so wall sprites interleave with actors, or stay
	// transparent and never occlude them.
	Depth int
}

// DrawOptions returns draw options that place the tile (or its cropped slice)
// at its absolute projected screen position, including flips and projection
// scale.
func (it IsoTile) DrawOptions(proj IsoProjection) *ebiten.DrawImageOptions {
	scale := proj.ScaleOr1()
	left, top := isoTileImageOrigin(proj, it.X, it.Y, it.ImgH, it.OffsetX, it.OffsetY)
	op := &ebiten.DrawImageOptions{}
	applyFlips(op, it.FlipH, it.FlipV, it.FlipD, float64(it.TileW), float64(it.TileH))
	if it.SrcX != 0 || it.SrcY != 0 {
		// The cropped subimage is already cut from the full tile. Translate
		// its local transform by the source offset through the same flip
		// affine so flipped tiles with depth slices land in the right place.
		a := op.GeoM.Element(0, 0)
		b := op.GeoM.Element(0, 1)
		tx := op.GeoM.Element(0, 2)
		c := op.GeoM.Element(1, 0)
		d := op.GeoM.Element(1, 1)
		ty := op.GeoM.Element(1, 2)
		sx, sy := float64(it.SrcX), float64(it.SrcY)
		op.GeoM.SetElement(0, 2, tx+a*sx+b*sy)
		op.GeoM.SetElement(1, 2, ty+c*sx+d*sy)
	}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(left*scale, top*scale)
	return op
}

// IsoOverheadTiles returns the painted draw slices of every visible overhead
// layer in painter order. Tall tiles are cut into narrow depth slices along
// their opaque ground-contact profile, so a wall running along a tile border
// occludes and reveals actors at the actual wall edge while transparent ground
// pixels never participate. Tiles without extracted source profiles keep one
// whole-tile entry at the cell anchor. The scene merges these slices with
// bodies and the interaction highlight.
func (t *Tilemap) IsoOverheadTiles(proj IsoProjection) []IsoTile {
	if t == nil {
		return nil
	}
	var out []IsoTile
	for _, layer := range t.Layers {
		if layer == nil || layer.Type != "tilelayer" || !layer.Visible {
			continue
		}
		if t.LayerFilter != nil && !t.LayerFilter(layer.Name) {
			continue
		}
		if !t.IsOverheadLayer(layer) {
			continue
		}
		out = append(out, t.isoOverheadLayerTiles(layer, proj)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Depth < out[j].Depth
	})
	return out
}

func (t *Tilemap) isoOverheadLayerTiles(layer *Layer, proj IsoProjection) []IsoTile {
	if layer == nil || layer.Width <= 0 {
		return nil
	}
	var out []IsoTile
	for i, rawID := range layer.Data {
		if rawID == 0 {
			continue
		}
		tile, ts, localID, ok := t.isoCellTile(layer, i, rawID, proj)
		if !ok {
			continue
		}
		profile := ts.baseProfileFor(localID, tile.ImgW)
		if profile == nil {
			out = append(out, tile)
			continue
		}
		for _, strip := range buildTileStrips(profile, tile.ImgW) {
			sliced := tile
			sliced.Image = cropTileImage(tile.Image, strip.x0, 0, strip.x1-strip.x0, tile.ImgH)
			if sliced.Image == nil {
				continue
			}
			// The crop is rendered through the same flip matrix as the full
			// tile, so mirror the contact point before computing its depth.
			contactX, contactY := flipTilePoint(
				tile.FlipH, tile.FlipV, tile.FlipD,
				tile.TileW, tile.TileH, strip.baseX, strip.baseY,
			)
			sliced.SrcX = strip.x0
			sliced.SrcY = 0
			sliced.Depth = isoTileContactDepth(
				proj, tile.Depth, tile.ImgH, contactX, contactY,
			)
			out = append(out, sliced)
		}
	}
	return out
}

// isoCellTile extracts one painted cell as a whole-tile IsoTile plus the
// tileset/local id needed for optional depth slicing.
func (t *Tilemap) isoCellTile(
	layer *Layer, index, rawID int, proj IsoProjection,
) (IsoTile, *Tileset, int, bool) {
	tileID, flipH, flipV, flipD := extractGIDAndFlags(rawID)
	if tileID == 0 {
		return IsoTile{}, nil, 0, false
	}
	ts := t.findTileset(tileID)
	tile, imgW, imgH, ok := tilesetGraphics(ts, tileID)
	if !ok {
		return IsoTile{}, nil, 0, false
	}
	tileX := index % layer.Width
	tileY := index / layer.Width
	return IsoTile{
		Layer:   layer.Name,
		X:       tileX,
		Y:       tileY,
		Image:   tile,
		FlipH:   flipH,
		FlipV:   flipV,
		FlipD:   flipD,
		TileW:   imgW,
		TileH:   imgH,
		ImgW:    imgW,
		ImgH:    imgH,
		OffsetX: layer.OffsetX,
		OffsetY: layer.OffsetY,
		Depth:   tileX*proj.TileW + (tileY+1)*proj.TileH,
	}, ts, tileID - ts.Firstgid, true
}

func cropTileImage(img *ebiten.Image, sx, sy, sw, sh int) *ebiten.Image {
	if img == nil || sw <= 0 || sh <= 0 {
		return nil
	}
	b := img.Bounds()
	if b.Dx() == sw && b.Dy() == sh && sx == 0 && sy == 0 {
		return img
	}
	r := image.Rect(b.Min.X+sx, b.Min.Y+sy, b.Min.X+sx+sw, b.Min.Y+sy+sh)
	return img.SubImage(r).(*ebiten.Image)
}

// isoLayerTiles extracts the painted tiles of one isometric layer, sorted by
// screen painter rows (tileX+tileY, then tileX).
func (t *Tilemap) isoLayerTiles(layer *Layer, proj IsoProjection) []IsoTile {
	if layer == nil || layer.Width <= 0 {
		return nil
	}
	tiles := make([]IsoTile, 0, len(layer.Data))
	for i, rawID := range layer.Data {
		if rawID == 0 {
			continue
		}
		tile, _, _, ok := t.isoCellTile(layer, i, rawID, proj)
		if !ok {
			continue
		}
		tiles = append(tiles, tile)
	}

	sort.SliceStable(tiles, func(i, j int) bool {
		rowI, rowJ := tiles[i].X+tiles[i].Y, tiles[j].X+tiles[j].Y
		if rowI != rowJ {
			return rowI < rowJ
		}
		return tiles[i].X < tiles[j].X
	})
	return tiles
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
		// Overhead layers are drawn per-tile by the scene and do not size the
		// baked base canvas.
		if t.IsOverheadLayer(layer) {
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

// flipTilePoint maps an image-space pixel through the same flip matrix used
// when drawing the tile, so a sliced contact point keeps the depth of the
// mirrored side it renders on.
func flipTilePoint(h, v, d bool, tileW, tileH int, x, y float64) (float64, float64) {
	var op ebiten.DrawImageOptions
	applyFlips(&op, h, v, d, float64(tileW), float64(tileH))
	return op.GeoM.Apply(x, y)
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
		img, src, err := loadImageSource(fsys, imagePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load tileset image %s: %w", imagePath, err)
		}
		ts.EbitenImage = img
		populateGridProfiles(ts, src)
	}

	return &tilemap, nil
}

// loadImage is a helper function to load an image from a file path.
func loadImage(fsys fs.FS, path string) (*ebiten.Image, error) {
	img, _, err := loadImageSource(fsys, path)
	return img, err
}

// loadImageSource loads both the Ebiten texture and the decoded source image.
// The source is used once to extract alpha base profiles for depth slicing;
// callers discard it immediately afterwards.
func loadImageSource(fsys fs.FS, path string) (*ebiten.Image, image.Image, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, nil, err
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}

	return ebiten.NewImageFromImage(src), src, nil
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

	for _, e := range t.isoLayerTiles(layer, proj) {
		// Tiled anchors the image's bottom-left at the cell's bottom-left
		// bounding corner, which puts its top vertex on the projected cell
		// vertex. This lets tall sprites such as walls and stairs overhang
		// upward while floor tiles align exactly with world-space bodies.
		left, top := isoTileImageOrigin(proj, e.X, e.Y, e.ImgH, e.OffsetX, e.OffsetY)

		op := &ebiten.DrawImageOptions{}
		applyFlips(op, e.FlipH, e.FlipV, e.FlipD, float64(e.TileW), float64(e.TileH))
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(
			(left-t.isoOriginX)*scale,
			(top-t.isoOriginY)*scale,
		)

		result.DrawImage(e.Image, op)
	}
}
