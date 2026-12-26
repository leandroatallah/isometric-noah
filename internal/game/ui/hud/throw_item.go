package gamehud

import (
	"fmt"
	"image/color"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	throwItemHUDX    = 4
	throwItemHUDY    = 24
	throwItemHUDSize = 8
	throwItemHUDPadX = 4
	throwItemHUDPadY = 4
	throwItemHUDMinW = 152
	throwItemHUDMinH = 16
)

// ThrowItemHUD shows the selected throw item and the current food count.
type ThrowItemHUD struct {
	selected func() string
	food     func() int
	font     *font.FontText
}

// NewThrowItemHUD builds the throw item HUD. A nil source defaults to rock
// and zero food.
func NewThrowItemHUD(selected func() string, food func() int, fontText *font.FontText) *ThrowItemHUD {
	return &ThrowItemHUD{selected: selected, food: food, font: fontText}
}

// Draw renders the throw item line under the resources HUD.
func (h *ThrowItemHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil {
		return
	}
	label := h.text()
	boxW, boxH := float32(throwItemHUDMinW), float32(throwItemHUDMinH)
	if h.font != nil {
		textW, textH := text.Measure(label, h.font.NewFace(throwItemHUDSize), 0)
		boxW = max(float32(textW)+2*throwItemHUDPadX, throwItemHUDMinW)
		boxH = max(float32(textH)+2*throwItemHUDPadY, throwItemHUDMinH)
	}
	vector.FillRect(
		screen,
		throwItemHUDX, throwItemHUDY, boxW, boxH,
		color.RGBA{R: 0, G: 0, B: 0, A: 160},
		false,
	)
	if h.font == nil {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(throwItemHUDX+throwItemHUDPadX, throwItemHUDY+throwItemHUDPadY)
	op.ColorScale.ScaleWithColor(color.White)
	h.font.Draw(screen, label, throwItemHUDSize, op)
}

func (h *ThrowItemHUD) text() string {
	item := "rock"
	if h.selected != nil {
		if s := h.selected(); s != "" {
			item = s
		}
	}
	food := 0
	if h.food != nil {
		food = h.food()
	}
	return fmt.Sprintf("Throw: %s  Food: %d", item, food)
}
