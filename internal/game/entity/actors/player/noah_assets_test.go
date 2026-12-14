package gameplayer

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
)

func TestNoahSpriteSheetsMatchFrameCell(t *testing.T) {
	root := getModuleRoot()
	body, err := os.ReadFile(filepath.Join(root, "assets/entities/player/noah.json"))
	if err != nil {
		t.Fatalf("read noah.json: %v", err)
	}
	var data struct {
		Sprites schemas.SpriteData `json:"sprites"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("parse noah.json: %v", err)
	}

	const cell = 32
	if data.Sprites.BodyRect.Width != cell || data.Sprites.BodyRect.Height != cell {
		t.Fatalf("body_rect = %dx%d; want %dx%d",
			data.Sprites.BodyRect.Width, data.Sprites.BodyRect.Height, cell, cell)
	}

	wantFrames := map[string]int{
		"idle": 4,
		"walk": 6,
		"jump": 3,
		"fall": 2,
		"land": 2,
		"hurt": 2,
		"die":  4,
	}
	if len(data.Sprites.Assets) != len(wantFrames) {
		t.Fatalf("assets = %d; want %d", len(data.Sprites.Assets), len(wantFrames))
	}

	for state, want := range wantFrames {
		asset, ok := data.Sprites.Assets[state]
		if !ok {
			t.Fatalf("missing state %q", state)
		}
		checkSheetFrames(t, root, state, asset.Path, cell, want)
		// Every facing sheet must use the same cell size and frame count as
		// the state's base sheet, or the walk and idle cycles fall out of step.
		for name, dir := range asset.Directions {
			checkSheetFrames(t, root, state+"/"+name, dir.Path, cell, want)
		}
	}
}

// checkSheetFrames asserts that one sheet is cell-sized and holds want frames.
func checkSheetFrames(t *testing.T, root, label, path string, cell, want int) {
	t.Helper()
	f, err := os.Open(filepath.Join(root, path))
	if err != nil {
		t.Fatalf("%s: open %s: %v", label, path, err)
	}
	cfg, _, err := image.DecodeConfig(f)
	f.Close()
	if err != nil {
		t.Fatalf("%s: decode %s: %v", label, path, err)
	}
	if cfg.Height != cell {
		t.Errorf("%s: sheet height = %d; want %d", label, cfg.Height, cell)
	}
	if cfg.Width%cell != 0 {
		t.Errorf("%s: sheet width = %d; not a multiple of %d", label, cfg.Width, cell)
	}
	if got := cfg.Width / cell; got != want {
		t.Errorf("%s: frames = %d; want %d", label, got, want)
	}
}
