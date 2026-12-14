package sprites

import (
	"bytes"
	"image"
	"io/fs"
	"os"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Sprite struct {
	Image *ebiten.Image
	Loop  bool
	// Directions holds one optional sheet per facing, keyed by the 8-way
	// facing. A state with no directional sheets draws Image for every
	// facing.
	Directions map[animation.Direction8]*Sprite
}

// Directional returns the sheet to draw for facing d, and whether it must be
// drawn flipped horizontally. It prefers the exact facing sheet, then the
// mirror facing sheet, and finally the base sheet. ok reports whether a
// directional sheet was used, so callers can keep the legacy single-sheet
// facing flip when it was not.
func (s *Sprite) Directional(d animation.Direction8) (sprite *Sprite, mirrored, ok bool) {
	if s == nil || len(s.Directions) == 0 {
		return s, false, false
	}
	if sub, found := s.Directions[d]; found {
		return sub, false, true
	}
	if sub, found := s.Directions[d.Mirror()]; found {
		return sub, true, true
	}
	return s, d.FacesWest(), false
}

type SpriteEntity struct {
	sprites   SpriteMap
	frameRate int
}

func NewSpriteEntity(sprites SpriteMap) SpriteEntity {
	return SpriteEntity{sprites: sprites, frameRate: 1} // Default frame rate to 1
}

// GetFirstSprite returns the first sprite. Useful when have only one sprite.
func (s *SpriteEntity) GetFirstSprite() *Sprite {
	for _, sprite := range s.sprites {
		return sprite
	}

	return nil
}

func (s *SpriteEntity) GetSpriteByState(state animation.SpriteState) *Sprite {
	return s.sprites[state]
}

func (s *SpriteEntity) Sprites() SpriteMap {
	return s.sprites
}

func (s *SpriteEntity) AnimatedSpriteImage(sprite *Sprite, rect image.Rectangle, count int, frameRate int) *ebiten.Image {
	if sprite == nil || sprite.Image == nil {
		return nil
	}

	frameOX, frameOY := 0, 0
	width := rect.Dx()
	height := rect.Dy()

	elementWidth := sprite.Image.Bounds().Dx()

	if width <= 0 {
		return sprite.Image
	}

	frameCount := elementWidth / width
	if frameCount <= 1 {
		return sprite.Image
	}

	frameNum := count / frameRate
	if sprite.Loop {
		frameNum = frameNum % frameCount
	} else {
		if frameNum >= frameCount {
			frameNum = frameCount - 1
		}
	}

	sx, sy := frameOX+frameNum*width, frameOY

	return sprite.Image.SubImage(
		image.Rect(sx, sy, sx+width, sy+height),
	).(*ebiten.Image)
}

func (s *SpriteEntity) SetFrameRate(value int) {
	s.frameRate = value
}

func (s *SpriteEntity) FrameRate() int {
	return s.frameRate
}

// SpriteMap represents a collection of Ebiten images, keyed by their animation state.
type SpriteMap map[animation.SpriteState]*Sprite

type AssetInfo struct {
	Path string
	Loop bool
}

// SpriteAssets maps an animation state to the file path of the corresponding sprite image.
type SpriteAssets map[animation.SpriteState]AssetInfo

func (s SpriteAssets) AddSprite(state animation.SpriteState, path string, loop bool) SpriteAssets {
	if len(s) == 0 {
		s = make(SpriteAssets)
	}
	s[state] = AssetInfo{Path: path, Loop: loop}
	return s
}

func LoadSprites(fsys fs.FS, list SpriteAssets) (SpriteMap, error) {
	res := make(map[animation.SpriteState]*Sprite)

	for state, assetInfo := range list {
		data, err := fs.ReadFile(fsys, assetInfo.Path)
		if err != nil {
			return nil, err
		}
		img, _, err := ebitenutil.NewImageFromReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		res[state] = &Sprite{Image: img, Loop: assetInfo.Loop}
	}

	return res, nil
}

// LoadSpritesFromOS loads sprites using OS filesystem paths.
func LoadSpritesFromOS(list SpriteAssets) (SpriteMap, error) {
	return LoadSprites(os.DirFS("."), list)
}
