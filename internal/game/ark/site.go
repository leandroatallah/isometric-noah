package ark

import (
	"image"
	"image/color"
	"io/fs"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/sprites"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

// ArkSpritePath is the sprite definition for the Ark construction-site visual.
// It declares an "incomplete" sprite (framework) and a larger "complete" Ark.
const ArkSpritePath = "assets/entities/objects/ark.json"

type arkSpriteState int

const (
	arkSpriteIncomplete arkSpriteState = iota
	arkSpriteComplete
)

// Site is the non-obstructive Ark construction landmark. Interacting with it
// deposits as much material as the player carries toward the single Ark
// requirement. When the requirement completes it notifies the scene so the
// construction black-screen event can show the rebuilt Ark on a fresh scene.
type Site struct {
	*bodyphysics.CollidableBody

	progress       *Progress
	materials      *gameitems.Materials
	interactMargin int
	onComplete     func()

	sprites      sprites.SpriteMap
	spriteLoaded bool
	image        *ebiten.Image
	imageOptions *ebiten.DrawImageOptions
	imageW       int
	imageH       int
	visualStage  int
	notifiedDone bool
}

// NewSite builds a Site over the landmark rectangle. Nil dependencies fall
// back to default progress and empty materials. An optional filesystem loads
// the Ark sprite definition; without it the site keeps a generated fallback
// so headless tests still get a drawable image.
func NewSite(
	lm tilemap.LandmarkPoint,
	cfg isometrickit.IsoConfig,
	progress *Progress,
	materials *gameitems.Materials,
	assets ...fs.FS,
) *Site {
	if progress == nil {
		progress = NewProgress(DefaultRequirement())
	}
	if materials == nil {
		materials = gameitems.NewMaterials()
	}
	progress.SyncLimits(materials)

	w, h := lm.Width, lm.Height
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	id := lm.ID
	if id == "" {
		id = "ark"
	}
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetID(id)
	b.SetPosition(lm.X, lm.Y)

	site := &Site{
		CollidableBody: b,
		progress:       progress,
		materials:      materials,
		interactMargin: siteInteractMargin(cfg),
		imageOptions:   &ebiten.DrawImageOptions{},
	}
	if len(assets) > 0 && assets[0] != nil {
		site.loadSprites(assets[0])
	}
	site.rebuildVisual()
	return site
}

// SetOnComplete registers the callback fired once when the requirement is
// fully deposited. The scene uses it to start the black-screen construction
// event instead of rebuilding the visual in place.
func (s *Site) SetOnComplete(fn func()) {
	if s == nil {
		return
	}
	s.onComplete = fn
}

func (s *Site) loadSprites(assets fs.FS) {
	spriteData, _, err := jsonutil.ParseSpriteAndStats[struct{}](assets, ArkSpritePath)
	if err != nil {
		return
	}
	stateMap := map[string]animation.SpriteState{
		"incomplete": arkSpriteIncomplete,
		"complete":   arkSpriteComplete,
	}
	loaded, err := sprites.GetSpritesFromAssets(assets, spriteData.Assets, stateMap)
	if err != nil {
		return
	}
	s.sprites = loaded
	s.spriteLoaded = true
}

func siteInteractMargin(cfg isometrickit.IsoConfig) int {
	m := cfg.TileH / 4
	if m <= 0 {
		m = cfg.TileW / 8
	}
	if m <= 0 {
		m = 8
	}
	return m
}

func siteVisualSpec(stage int) (w, h int, clr color.RGBA) {
	switch {
	case stage <= 0:
		return 24, 32, color.RGBA{R: 0x6b, G: 0x4a, B: 0x2b, A: 0xff}
	default:
		return 48, 64, color.RGBA{R: 0xa8, G: 0x7b, B: 0x3f, A: 0xff}
	}
}

func (s *Site) rebuildVisual() {
	stage := 0
	if s.progress != nil && s.progress.Complete() {
		stage = 1
	}
	if s.spriteLoaded {
		state := arkSpriteIncomplete
		if stage == 1 {
			state = arkSpriteComplete
		}
		if sprite := s.sprites[state]; sprite != nil && sprite.Image != nil {
			s.image = sprite.Image
			bounds := sprite.Image.Bounds()
			s.imageW = bounds.Dx()
			s.imageH = bounds.Dy()
			s.visualStage = stage
			return
		}
	}
	w, h, clr := siteVisualSpec(stage)
	img := ebiten.NewImage(w, h)
	img.Fill(clr)
	s.image = img
	s.imageW = w
	s.imageH = h
	s.visualStage = stage
}

// UsesSprite reports whether the Ark sprite definition loaded successfully.
func (s *Site) UsesSprite() bool {
	return s != nil && s.spriteLoaded
}

// CanInteract reports whether the Ark is incomplete and the player overlaps
// the expanded landmark rectangle.
func (s *Site) CanInteract(player body.Collidable) bool {
	if s == nil || player == nil || s.progress == nil || s.progress.Complete() {
		return false
	}
	nodeRects := collisionRectsOrPosition(s.CollidableBody)
	playerRects := collisionRectsOrPosition(player)
	for _, nr := range nodeRects {
		expanded := nr.Inset(-s.interactMargin)
		for _, pr := range playerRects {
			if expanded.Overlaps(pr) {
				return true
			}
		}
	}
	return false
}

// Interact deposits as much carried material as the Ark still needs. Completing
// the requirement triggers the registered callback; the visual is not rebuilt
// in place because the scene transitions through a black screen first.
func (s *Site) Interact(player body.Collidable) {
	if s == nil || !s.CanInteract(player) {
		return
	}
	if _, ok := s.progress.Deposit(s.materials); !ok {
		return
	}
	if s.progress.Complete() && !s.notifiedDone {
		s.notifiedDone = true
		if s.onComplete != nil {
			s.onComplete()
		}
	}
}

// InteractionPrompt returns the remaining deposit cost, or empty when complete.
func (s *Site) InteractionPrompt() string {
	if s == nil || s.progress == nil || s.progress.Complete() {
		return ""
	}
	remaining := s.progress.Remaining()
	cost := FormatCost(remaining)
	if cost == "" {
		return "Deposit"
	}
	return "Deposit " + cost + " remaining"
}

// VisualStage returns 0 for the incomplete framework and 1 for the completed
// Ark visual.
func (s *Site) VisualStage() int {
	if s == nil {
		return 0
	}
	return s.visualStage
}

// Image returns the current Ark sprite (or generated fallback).
func (s *Site) Image() *ebiten.Image {
	if s == nil {
		return nil
	}
	return s.image
}

// ImageOptions returns the draw options updated by UpdateImageOptions.
func (s *Site) ImageOptions() *ebiten.DrawImageOptions {
	if s == nil {
		return nil
	}
	return s.imageOptions
}

// UpdateImageOptions anchors the sprite bottom-center over the body rect,
// matching the house landmark placement.
func (s *Site) UpdateImageOptions() {
	if s == nil {
		return
	}
	if s.imageOptions == nil {
		s.imageOptions = &ebiten.DrawImageOptions{}
	}
	s.imageOptions.GeoM.Reset()
	x, y := s.GetPositionMin()
	shape := s.GetShape()
	tx := x + shape.Width()/2 - s.imageW/2
	ty := y + shape.Height() - s.imageH
	s.imageOptions.GeoM.Translate(float64(tx), float64(ty))
}

func collisionRectsOrPosition(b body.Collidable) []image.Rectangle {
	rects := b.CollisionPosition()
	if len(rects) > 0 {
		return rects
	}
	return []image.Rectangle{b.Position()}
}
