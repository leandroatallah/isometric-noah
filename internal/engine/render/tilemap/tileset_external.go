package tilemap

import (
	"encoding/xml"
	"fmt"
	"io/fs"
	"path/filepath"
)

// tsxDocument mirrors the subset of the Tiled TSX format this engine supports.
// Both grid tilesets (a single grid <image>) and image-collection tilesets
// (<tile><image/></tile>) are accepted.
type tsxDocument struct {
	XMLName    xml.Name  `xml:"tileset"`
	Name       string    `xml:"name,attr"`
	Tilewidth  int       `xml:"tilewidth,attr"`
	Tileheight int       `xml:"tileheight,attr"`
	Tilecount  int       `xml:"tilecount,attr"`
	Columns    int       `xml:"columns,attr"`
	Margin     int       `xml:"margin,attr"`
	Spacing    int       `xml:"spacing,attr"`
	Image      *tsxImage `xml:"image"`
	Tiles      []tsxTile `xml:"tile"`
}

type tsxTile struct {
	ID    int       `xml:"id,attr"`
	Image *tsxImage `xml:"image"`
}

type tsxImage struct {
	Source string `xml:"source,attr"`
	Width  int    `xml:"width,attr"`
	Height int    `xml:"height,attr"`
}

// loadExternalTileset resolves an external TSX file referenced by a map's
// tileset entry and loads its images. Image paths are resolved relative to the
// TSX file, matching Tiled.
func loadExternalTileset(fsys fs.FS, mapDir string, ts *Tileset) error {
	tsPath := filepath.Join(mapDir, ts.Source)
	data, err := fs.ReadFile(fsys, tsPath)
	if err != nil {
		return fmt.Errorf("failed to read tileset %s: %w", tsPath, err)
	}

	var doc tsxDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("failed to parse tileset %s: %w", tsPath, err)
	}

	ts.Name = doc.Name
	ts.Tilewidth = doc.Tilewidth
	ts.Tileheight = doc.Tileheight
	ts.Tilecount = doc.Tilecount
	ts.Columns = doc.Columns
	ts.Margin = doc.Margin
	ts.Spacing = doc.Spacing

	tsDir := filepath.Dir(tsPath)

	if doc.Image != nil && doc.Image.Source != "" {
		img, src, err := loadImageSource(fsys, filepath.Join(tsDir, doc.Image.Source))
		if err != nil {
			return fmt.Errorf("failed to load tileset image %s: %w", doc.Image.Source, err)
		}
		ts.EbitenImage = img
		ts.Imagewidth = firstNonZero(doc.Image.Width, img.Bounds().Dx())
		ts.Imageheight = firstNonZero(doc.Image.Height, img.Bounds().Dy())
		populateGridProfiles(ts, src)
		return nil
	}

	if len(doc.Tiles) == 0 {
		return fmt.Errorf("tileset %s has no image and no tile images", tsPath)
	}

	ts.TileImages = make(map[int]*TileImage, len(doc.Tiles))
	for _, tile := range doc.Tiles {
		if tile.Image == nil || tile.Image.Source == "" {
			continue
		}
		img, src, err := loadImageSource(fsys, filepath.Join(tsDir, tile.Image.Source))
		if err != nil {
			return fmt.Errorf("failed to load tile image %s: %w", tile.Image.Source, err)
		}
		ts.TileImages[tile.ID] = &TileImage{
			Image:       img,
			Width:       firstNonZero(tile.Image.Width, img.Bounds().Dx()),
			Height:      firstNonZero(tile.Image.Height, img.Bounds().Dy()),
			baseProfile: computeBaseProfile(src),
		}
	}
	return nil
}

func firstNonZero(values ...int) int {
	for _, v := range values {
		if v != 0 {
			return v
		}
	}
	return 0
}
