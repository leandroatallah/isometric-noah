package gamehud

import (
	"image/color"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	animalStatusTextSize = 8
	animalStatusPadX     = 4
	animalStatusPadY     = 2
	animalStatusMinW     = 24
	animalStatusMinH     = 12
	animalStatusRise     = 8
)

// AnimalStatusLabel is one screen-space world-anchored animal status label.
type AnimalStatusLabel struct {
	X    float32
	Y    float32
	Text string
}

// AnimalStatusSource returns the labels to render this frame.
type AnimalStatusSource func() []AnimalStatusLabel

// AnimalStatusHUD renders world-anchored behaviour/lifecycle labels above
// animals using the placeholder box style.
type AnimalStatusHUD struct {
	source AnimalStatusSource
	font   *font.FontText
}

// NewAnimalStatusHUD builds the animal status label HUD.
func NewAnimalStatusHUD(source AnimalStatusSource, fontText *font.FontText) *AnimalStatusHUD {
	return &AnimalStatusHUD{
		source: source,
		font:   fontText,
	}
}

// Draw renders each non-empty label above its anchor. It is safe with nil
// receivers, screens, sources, and fonts.
func (h *AnimalStatusHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil || h.source == nil {
		return
	}
	for _, label := range h.source() {
		if label.Text == "" {
			continue
		}
		boxW, boxH := float32(animalStatusMinW), float32(animalStatusMinH)
		if h.font != nil {
			textW, textH := text.Measure(label.Text, h.font.NewFace(animalStatusTextSize), 0)
			boxW = max(float32(textW)+2*animalStatusPadX, animalStatusMinW)
			boxH = max(float32(textH)+2*animalStatusPadY, animalStatusMinH)
		}
		x := label.X - boxW/2
		y := label.Y - boxH - animalStatusRise
		vector.FillRect(screen, x, y, boxW, boxH, color.RGBA{R: 0, G: 0, B: 0, A: 190}, false)
		vector.StrokeRect(screen, x, y, boxW, boxH, 1, color.RGBA{R: 255, G: 235, B: 110, A: 255}, false)
		if h.font == nil {
			continue
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(x+animalStatusPadX), float64(y+animalStatusPadY))
		op.ColorScale.ScaleWithColor(color.White)
		h.font.Draw(screen, label.Text, animalStatusTextSize, op)
	}
}
