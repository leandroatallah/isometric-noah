package gamehud

import (
	"image/color"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	interactionPromptSize      = 8
	interactionPromptPadX      = 6
	interactionPromptPadY      = 4
	interactionPromptBottomGap = 10
	interactionPromptActionKey = "E"
)

// InteractionPromptSource returns the current action label and whether a
// prompt should be shown. The HUD renders the key hint around it.
type InteractionPromptSource func() (label string, ok bool)

// InteractionPromptHUD renders a bottom-center action hint while the player is
// close enough to use the action key on a resource or other interactable.
type InteractionPromptHUD struct {
	source InteractionPromptSource
	font   *font.FontText
}

// NewInteractionPromptHUD builds the action prompt HUD.
func NewInteractionPromptHUD(source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD {
	return &InteractionPromptHUD{
		source: source,
		font:   fontText,
	}
}

// Draw renders the prompt when the source reports an eligible target.
func (h *InteractionPromptHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil || h.source == nil || h.font == nil {
		return
	}
	label, ok := h.source()
	if !ok || label == "" {
		return
	}

	textLabel := interactionPromptText(label)
	bounds := screen.Bounds()
	textW, textH := text.Measure(textLabel, h.font.NewFace(interactionPromptSize), 0)
	boxW := float32(textW) + 2*interactionPromptPadX
	boxH := float32(textH) + 2*interactionPromptPadY

	x := float32(bounds.Min.X) + (float32(bounds.Dx())-boxW)/2
	y := float32(bounds.Min.Y) + float32(bounds.Dy()) - boxH - interactionPromptBottomGap

	vector.FillRect(screen, x, y, boxW, boxH, color.RGBA{R: 0, G: 0, B: 0, A: 190}, false)
	vector.StrokeRect(screen, x, y, boxW, boxH, 1, color.RGBA{R: 255, G: 235, B: 110, A: 255}, false)

	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x+interactionPromptPadX), float64(y+interactionPromptPadY))
	op.ColorScale.ScaleWithColor(color.White)
	h.font.Draw(screen, textLabel, interactionPromptSize, op)
}

func interactionPromptText(label string) string {
	return "[" + interactionPromptActionKey + "] " + label
}
