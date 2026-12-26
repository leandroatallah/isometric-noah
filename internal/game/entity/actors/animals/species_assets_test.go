package animals

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
)

func TestSpeciesEntitiesHaveFinalArt(t *testing.T) {
	root := speciesRepoRoot(t)
	data, err := LoadSpeciesData(os.DirFS(root), SpeciesDataPath)
	if err != nil {
		t.Fatalf("LoadSpeciesData: %v", err)
	}
	const cell = 32
	wantFrames := map[string]int{"idle": 4, "walk": 6}
	wantDirs := map[string]bool{"e": true, "se": true, "ne": true, "n": true}
	wantSpecies := []SpeciesID{SpeciesDog, SpeciesCow, SpeciesHorse, SpeciesGoat, SpeciesWolf}
	if len(data.Species) != len(wantSpecies) {
		t.Fatalf("species = %d; want %d", len(data.Species), len(wantSpecies))
	}
	for _, id := range wantSpecies {
		s, ok := data.ByID(id)
		if !ok {
			t.Fatalf("species %q missing", id)
		}
		t.Run(string(id), func(t *testing.T) {
			if s.Entity != "assets/entities/npcs/"+string(id)+".json" {
				t.Errorf("entity = %q; want assets/entities/npcs/%s.json", s.Entity, id)
			}
			raw, err := os.ReadFile(filepath.Join(root, s.Entity))
			if err != nil {
				t.Fatalf("read %s: %v", s.Entity, err)
			}
			var parsed struct {
				Sprites schemas.SpriteData `json:"sprites"`
			}
			if err := json.Unmarshal(raw, &parsed); err != nil {
				t.Fatalf("parse %s: %v", s.Entity, err)
			}
			sprites := parsed.Sprites
			if sprites.BodyRect.Width != cell || sprites.BodyRect.Height != cell {
				t.Errorf("body_rect = %dx%d; want %dx%d",
					sprites.BodyRect.Width, sprites.BodyRect.Height, cell, cell)
			}
			if len(sprites.Assets) != len(wantFrames) {
				t.Fatalf("states = %v; want only idle and walk", sprites.Assets)
			}
			for state, frames := range wantFrames {
				asset, ok := sprites.Assets[state]
				if !ok {
					t.Fatalf("missing state %q", state)
				}
				checkAnimalSheet(t, root, string(id)+"/"+state, asset.Path, cell, frames)
				if len(asset.Directions) != len(wantDirs) {
					t.Errorf("%s directions = %v; want e, se, ne, n", state, asset.Directions)
				}
				for dir := range wantDirs {
					d, ok := asset.Directions[dir]
					if !ok {
						t.Errorf("%s missing direction %q", state, dir)
						continue
					}
					checkAnimalSheet(t, root, string(id)+"/"+state+"/"+dir, d.Path, cell, frames)
				}
				for dir := range asset.Directions {
					if !wantDirs[dir] {
						t.Errorf("%s has unexpected direction %q; want e, se, ne, n", state, dir)
					}
				}
			}
			for _, banned := range []string{"hurt", "die"} {
				if _, ok := sprites.Assets[banned]; ok {
					t.Errorf("state %q must be removed", banned)
				}
				path := filepath.Join(root, "assets/images", string(id), string(id)+"-"+banned+".png")
				if _, err := os.Stat(path); err == nil {
					t.Errorf("removed art file still exists: %s", path)
				}
			}
		})
	}
}

func TestSpeciesAnimationsHaveDistinctFrames(t *testing.T) {
	// Each generated sheet must contain more than one distinct frame so the
	// walk cycle is not a still image.
	for _, id := range []string{"dog", "cow", "horse", "goat", "wolf"} {
		path := filepath.Join("assets/images", id, id+"-walk.png")
		img, err := decodePNG(filepath.Join(speciesRepoRoot(t), path))
		if err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		distinct := map[string]bool{}
		for i := range 6 {
			var key []byte
			for y := range 32 {
				for x := 0; x < 32; x++ {
					r, g, b, a := img.At(i*32+x, y).RGBA()
					key = append(key, byte(r), byte(g), byte(b), byte(a))
				}
			}
			distinct[string(key)] = true
		}
		if len(distinct) < 2 {
			t.Errorf("%s walk sheet has %d distinct frame(s); want animated frames", id, len(distinct))
		}
	}
}

func checkAnimalSheet(t *testing.T, root, label, path string, cell, want int) {
	t.Helper()
	img, err := decodePNG(filepath.Join(root, path))
	if err != nil {
		t.Fatalf("%s: %s: %v", label, path, err)
	}
	b := img.Bounds()
	if b.Dy() != cell {
		t.Errorf("%s: sheet height = %d; want %d", label, b.Dy(), cell)
	}
	if b.Dx()%cell != 0 {
		t.Errorf("%s: sheet width = %d; not a multiple of %d", label, b.Dx(), cell)
	}
	if got := b.Dx() / cell; got != want {
		t.Errorf("%s: frames = %d; want %d", label, got, want)
	}
}

func decodePNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck
	img, _, err := image.Decode(f)
	return img, err
}
