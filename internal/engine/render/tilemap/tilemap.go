package tilemap

import (
	"encoding/json"
	"fmt"
	_ "image/png"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	flippedHorizontallyFlag = 0x80000000
	flippedVerticallyFlag   = 0x40000000
	flippedDiagonallyFlag   = 0x20000000
	flipFlagsMask           = flippedHorizontallyFlag | flippedVerticallyFlag | flippedDiagonallyFlag
)

// extractGIDAndFlags parses the raw GID to separate the tile ID and flip flags.
func extractGIDAndFlags(rawID int) (int, bool, bool, bool) {
	raw := uint32(rawID)
	h := (raw & flippedHorizontallyFlag) != 0
	v := (raw & flippedVerticallyFlag) != 0
	d := (raw & flippedDiagonallyFlag) != 0
	gid := int(raw &^ flipFlagsMask)
	return gid, h, v, d
}

// IsoProjection holds the diamond-grid projection parameters used by ParseBaseIso.
// It lives in this package so engine/render/tilemap has no dependency on kit.
// Kit-layer callers use kit/isometric.NewTileProjection to construct this from an IsoConfig.
type IsoProjection struct {
	TileW   int     // tile width in pixels (e.g. 64)
	TileH   int     // tile height in pixels (e.g. 32)
	OriginX int     // screen X that corresponds to world (0, 0)
	OriginY int     // screen Y that corresponds to world (0, 0)
	Scale   float64 // optional screen scale; 0 and 1 both mean native size
}

// ScaleOr1 returns the projection scale, treating the zero value as 1.
func (p IsoProjection) ScaleOr1() float64 {
	if p.Scale <= 0 {
		return 1
	}
	return p.Scale
}

type Tilemap struct {
	Height       int        `json:"height"`
	Width        int        `json:"width"`
	Infinite     bool       `json:"infinite"`
	Layers       []*Layer   `json:"layers"`
	Tileheight   int        `json:"tileheight"`
	Tilewidth    int        `json:"tilewidth"`
	Tilesets     []*Tileset `json:"tilesets"`
	Orientation  string     `json:"orientation"` // "orthogonal" (default) | "isometric"
	image        *ebiten.Image
	imageOptions *ebiten.DrawImageOptions
	baseGeoM     ebiten.GeoM
	isoOriginX   float64
	isoOriginY   float64

	// IsoProjection, when non-nil, enables isometric rendering in ParseToImage.
	// Set this after loading the tilemap, before calling Image() for the first time.
	IsoProjection *IsoProjection

	// LayerFilter, when set, determines whether a named layer is rendered.
	LayerFilter func(layerName string) bool

	// OverheadLayer, when set, overrides the property-based test that decides
	// whether a tile layer is depth-sorted against bodies instead of baked into
	// the base image. Kit/game layers use it for map-specific conventions.
	OverheadLayer func(*Layer) bool
}

// OverheadLayerProperty is the Tiled custom layer property that marks a tile
// layer as overhead: its tiles are excluded from the baked base image and
// drawn individually in the same painter order as bodies.
const OverheadLayerProperty = "iso_overhead"

type Property struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

// UnmarshalJSON decodes a Tiled property whose value may be a string, number,
// or boolean. Values are normalised to their literal string form so existing
// string-based property readers keep working.
func (p *Property) UnmarshalJSON(data []byte) error {
	var raw struct {
		Name  string          `json:"name"`
		Type  string          `json:"type"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	p.Name = raw.Name
	p.Type = raw.Type
	p.Value = decodePropertyValue(raw.Value)
	return nil
}

func decodePropertyValue(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return ""
		}
		return s
	}
	return string(raw)
}

type Layer struct {
	Data       []int       `json:"data"`
	Height     int         `json:"height"`
	Id         int         `json:"id"`
	Name       string      `json:"name"`
	Opacity    int         `json:"opacity"`
	OffsetX    float64     `json:"offsetx"`
	OffsetY    float64     `json:"offsety"`
	Properties []Property  `json:"properties"`
	Type       string      `json:"type"`
	Visible    bool        `json:"visible"`
	Width      int         `json:"width"`
	X          int         `json:"x"`
	Y          int         `json:"y"`
	Objects    []*Obstacle `json:"objects"`
}

// BoolProperty returns the named custom property as a boolean. Tiled stores
// boolean values as JSON literals, normalised to "true"/"false" by
// Property.UnmarshalJSON.
func (l *Layer) BoolProperty(name string) bool {
	if l == nil {
		return false
	}
	for _, p := range l.Properties {
		if p.Name != name {
			continue
		}
		return p.Value == "true" || p.Value == "1"
	}
	return false
}

// IsOverheadLayer reports whether the layer is depth-sorted against bodies.
// The OverheadLayer hook wins over the Tiled custom property.
func (t *Tilemap) IsOverheadLayer(layer *Layer) bool {
	if layer == nil {
		return false
	}
	if t != nil && t.OverheadLayer != nil {
		return t.OverheadLayer(layer)
	}
	return layer.BoolProperty(OverheadLayerProperty)
}

type Obstacle struct {
	Gid        int        `json:"gid"`
	Height     float64    `json:"height"`
	Id         int        `json:"id"`
	Name       string     `json:"name"`
	Rotation   float64    `json:"rotation"`
	Type       string     `json:"type"`
	Visible    bool       `json:"visible"`
	Width      float64    `json:"width"`
	X          float64    `json:"x"`
	Y          float64    `json:"y"`
	Properties []Property `json:"properties"`
}

type Tileset struct {
	Columns          int           `json:"columns"`
	Firstgid         int           `json:"firstgid"`
	Image            string        `json:"image"`
	Imageheight      int           `json:"imageheight"`
	Imagewidth       int           `json:"imagewidth"`
	Margin           int           `json:"margin"`
	Name             string        `json:"name"`
	Spacing          int           `json:"spacing"`
	Tilecount        int           `json:"tilecount"`
	Tileheight       int           `json:"tileheight"`
	Tilewidth        int           `json:"tilewidth"`
	Transparentcolor string        `json:"transparentcolor"`
	Source           string        `json:"source"`
	EbitenImage      *ebiten.Image `json:"-"`
	// TileImages holds per-tile images for Tiled image-collection tilesets
	// (external TSX files with <tile><image> entries). It is nil for
	// grid-based tilesets, which use EbitenImage plus Columns/Margin/Spacing.
	TileImages map[int]*TileImage `json:"-"`
	// gridProfiles stores per-cell alpha base profiles extracted from a grid
	// tileset's source image at load time.
	gridProfiles map[int][]int
}

// TileImage is one image in an image-collection tileset. Width and Height are
// the image's own pixel size, which may exceed the map's tile size (tall walls
// and stairs are anchored at the tile's bottom-left when drawn).
type TileImage struct {
	Image  *ebiten.Image
	Width  int
	Height int
	// baseProfile is the lowest opaque pixel per image column, extracted from
	// the decoded source image at load time.
	baseProfile []int
}

func (t *Tilemap) Image(screen *ebiten.Image) (*ebiten.Image, error) {
	if t.image == nil {
		img, err := t.ParseToImage(screen)
		if err != nil {
			return nil, err
		}
		t.image = img
	}

	t.Reset(screen)

	return t.image, nil
}

func (t *Tilemap) ResetImage() {
	t.image = nil
}

func (t *Tilemap) ImageOptions() *ebiten.DrawImageOptions {
	return t.imageOptions
}

// objectWorldScale returns the factor that converts Tiled object-layer pixel
// coordinates into engine world coordinates.
//
// Tiled's isometric object space is a square grid measured in tile heights:
// one tile is Tileheight pixels on both axes. Engine world space gives a tile
// its full Tilewidth on X and Tileheight on Y, so object X values and widths
// must be multiplied by Tilewidth/Tileheight. Orthogonal maps already store
// object pixels in world space, so they use a scale of 1.
func (t *Tilemap) objectWorldScale() float64 {
	if t == nil || t.Orientation != "isometric" || t.Tileheight <= 0 {
		return 1
	}
	return float64(t.Tilewidth) / float64(t.Tileheight)
}

// objectToWorldPoint converts a Tiled object position to world coordinates.
func (t *Tilemap) objectToWorldPoint(x, y float64) (wx, wy int) {
	scale := t.objectWorldScale()
	return int(math.Round(x * scale)), int(math.Round(y))
}

// objectToWorldRect converts a Tiled object rectangle to world coordinates.
func (t *Tilemap) objectToWorldRect(x, y, width, height float64) (wx, wy, ww, wh int) {
	scale := t.objectWorldScale()
	return int(math.Round(x * scale)), int(math.Round(y)),
		int(math.Round(width * scale)), int(math.Round(height))
}

// GetPlayerStartPosition searches for a layer named "PlayerStart" in the tilemap's object layers.
// It assumes there is only one object in this layer and returns its world-space x, y coordinates.
// The y coordinate is adjusted to account for the tilemap's rendering offset.
func (t *Tilemap) GetPlayerStartPosition() (x, y int, found bool) {
	if t == nil {
		return 0, 0, false
	}

	layer, found := t.FindLayerByName("PlayerStart")
	if !found {
		log.Printf("PlayerStart layer not found in tilemap")
		return 0, 0, false
	}

	obj := layer.Objects[0]
	px, py := t.objectToWorldPoint(obj.X, obj.Y)

	return px, py, true
}

// HasPlayerStartPosition checks if a layer named "PlayerStart" exists in the tilemap and has at least one object.
func (t *Tilemap) HasPlayerStartPosition() bool {
	if t == nil {
		return false
	}

	layer, found := t.FindLayerByName("PlayerStart")
	if !found {
		return false
	}

	return len(layer.Objects) > 0
}

// GetCameraStartPosition searches for a layer named "Camera" in the tilemap's object layers.
// It assumes there is only one object in this layer and returns its x, y coordinates.
func (t *Tilemap) GetCameraStartPosition() (x, y int, found bool) {
	if t == nil {
		return 0, 0, false
	}

	layer, found := t.FindLayerByName("Camera")
	if !found {
		return 0, 0, false
	}

	if len(layer.Objects) == 0 {
		return 0, 0, false
	}

	obj := layer.Objects[0]
	px, py := t.objectToWorldPoint(obj.X, obj.Y)

	return px, py, true
}

// HasCameraStartPosition checks if a layer named "Camera" exists in the tilemap and has at least one object.
func (t *Tilemap) HasCameraStartPosition() bool {
	if t == nil {
		return false
	}

	layer, found := t.FindLayerByName("Camera")
	if !found {
		return false
	}

	return len(layer.Objects) > 0
}

type ItemPosition struct {
	X, Y          int
	Width, Height int
	ItemType      string
	ID            string
	// BodyID is the authored body_id, or "" when ID was auto-generated.
	BodyID string
	// RequiredRole is the authored required_role property, if any.
	RequiredRole string
}

func (t *Tilemap) GetItemsPositionID() []*ItemPosition {
	if t == nil {
		return nil
	}

	res := []*ItemPosition{}
	var firstgid int
	var ts *Tileset

	layer, found := t.FindLayerByName("Items")
	if !found {
		log.Printf("Items layer not found in tilemap")
		return nil
	}

	itemCount := 0
	for _, obj := range layer.Objects {
		x16, yValue := t.objectToWorldPoint(obj.X, obj.Y)
		_, _, ww, wh := t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)

		gid, _, _, _ := extractGIDAndFlags(obj.Gid)

		if gid > 0 {
			yValue -= int(math.Round(obj.Height))
		}
		y16 := yValue
		// Point objects carry no gid, so there is no tileset to read an item
		// type from. They must be typed by their item_type property.
		itemType := ""
		if gid > 0 {
			if firstgid == 0 {
				firstgid = gid
				ts = t.findTileset(firstgid)
			}
			itemType = fmt.Sprintf("%d", tilesetSourceID(ts, gid))
		}
		var id, requiredRole string
		for _, p := range obj.Properties {
			if p.Name == "body_id" {
				id = p.Value
			}
			if p.Name == "item_type" {
				itemType = p.Value
			}
			if p.Name == "required_role" {
				requiredRole = p.Value
			}
		}

		bodyID := id
		if id == "" {
			id = fmt.Sprintf("ITEM_%s_%d", itemType, itemCount)
			itemCount++
		}
		res = append(res, &ItemPosition{X: x16, Y: y16, Width: ww, Height: wh, ItemType: itemType, ID: id, BodyID: bodyID, RequiredRole: requiredRole})
	}

	return res
}

type EnemyPosition struct {
	X, Y      int
	EnemyType string
	ID        string
}

func (t *Tilemap) GetEnemiesPositionID() []*EnemyPosition {
	if t == nil {
		return nil
	}

	res := []*EnemyPosition{}

	layer, found := t.FindLayerByName("Enemies")
	if !found {
		log.Printf("Enemies layer not found in tilemap")
		return nil
	}

	enemyCount := 0
	for _, obj := range layer.Objects {
		x16, yValue := t.objectToWorldPoint(obj.X, obj.Y)

		gid, _, _, _ := extractGIDAndFlags(obj.Gid)

		if gid > 0 {
			yValue -= int(math.Round(obj.Height))
		}
		y16 := yValue

		var id, enemyType string
		for _, p := range obj.Properties {
			if p.Name == "body_id" {
				id = p.Value
			}
			if p.Name == "enemy_type" {
				enemyType = p.Value
			}
		}

		if id == "" {
			if enemyType == "" {
				enemyType = "UNKNOWN"
			}
			id = fmt.Sprintf("%s_%d", enemyType, enemyCount)
			enemyCount++
		}

		res = append(res, &EnemyPosition{X: x16, Y: y16, EnemyType: enemyType, ID: id})
	}

	return res
}

type NpcPosition struct {
	X, Y    int
	NpcType string
	ID      string
}

func (t *Tilemap) GetNpcsPositionID() []*NpcPosition {
	if t == nil {
		return nil
	}

	res := []*NpcPosition{}

	layer, found := t.FindLayerByName("NPCs") // Assumes a layer named "NPCs"
	if !found {
		log.Printf("NPCs layer not found in tilemap")
		return nil
	}

	npcCount := 0
	for _, obj := range layer.Objects {
		x16, yValue := t.objectToWorldPoint(obj.X, obj.Y)
		if obj.Gid > 0 {
			yValue -= int(math.Round(obj.Height))
		}
		y16 := yValue

		var id, npcType string
		for _, p := range obj.Properties {
			if p.Name == "body_id" {
				id = p.Value
			}
			if p.Name == "npc_type" {
				npcType = p.Value
			}
		}

		if id == "" {
			if npcType == "" {
				npcType = "UNKNOWN"
			}
			id = fmt.Sprintf("%s_%d", npcType, npcCount)
			npcCount++
		}

		res = append(res, &NpcPosition{X: x16, Y: y16, NpcType: npcType, ID: id})
	}

	return res
}
