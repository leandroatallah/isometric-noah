package sprites

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
)

// GetSpritesFromAssets converts asset data from a JSON schema into a SpriteMap,
// using a provided mapping from string keys to sprite states. States that
// declare "directions" also load one sheet per facing; a facing with no sheet
// reuses its mirror facing flipped, then the state's own path.
func GetSpritesFromAssets(fsys fs.FS, assets map[string]schemas.AssetData, stateMap map[string]animation.SpriteState) (SpriteMap, error) {
	s := make(SpriteAssets)
	directionLists := make(map[animation.SpriteState]SpriteAssets)
	directionOrder := make([]animation.SpriteState, 0, len(assets))

	for key, value := range assets {
		state, ok := stateMap[key]
		if !ok {
			continue
		}
		loop := true // Default to true
		if value.Loop != nil {
			loop = *value.Loop
		}
		s = s.AddSprite(state, value.Path, loop)

		for name, dirAsset := range value.Directions {
			dir, ok := animation.Direction8FromName(name)
			if !ok {
				return nil, fmt.Errorf("state %q: unknown direction %q (want e, se, s, sw, w, nw, n or ne)", key, name)
			}
			if directionLists[state] == nil {
				directionLists[state] = make(SpriteAssets)
				directionOrder = append(directionOrder, state)
			}
			directionLists[state] = directionLists[state].AddSprite(dir, dirAsset.Path, loop)
		}
	}

	res, err := LoadSprites(fsys, s)
	if err != nil {
		return nil, err
	}

	for _, state := range directionOrder {
		loaded, err := LoadSprites(fsys, directionLists[state])
		if err != nil {
			return nil, err
		}
		base := res[state]
		if base == nil {
			continue
		}
		base.Directions = make(map[animation.Direction8]*Sprite, len(loaded))
		for key, sprite := range loaded {
			dir, ok := key.(animation.Direction8)
			if !ok {
				continue
			}
			base.Directions[dir] = sprite
		}
	}

	return res, nil
}

// GetSpritesFromAssetsOS is a convenience wrapper using the OS filesystem.
func GetSpritesFromAssetsOS(assets map[string]schemas.AssetData, stateMap map[string]animation.SpriteState) (SpriteMap, error) {
	return GetSpritesFromAssets(os.DirFS("."), assets, stateMap)
}
