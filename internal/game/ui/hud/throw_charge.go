package gamehud

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	throwChargeBarWidth   = 22
	throwChargeBarHeight  = 4
	throwChargeBarOffsetY = 28
	throwChargeBarBorder  = 1
)

// ThrowChargeSource returns the player's screen-space anchor, the normalized
// throw strength in [0,1], and whether the charge bar should be shown.
type ThrowChargeSource func() (screenX, screenY, ratio float64, ok bool)

// ThrowChargeHUD renders a small charge bar above the player while the throw
// key is held. The bar fills as the throw strength approaches maximum range.
type ThrowChargeHUD struct {
	source ThrowChargeSource
}

// NewThrowChargeHUD builds the throw charge bar HUD.
func NewThrowChargeHUD(source ThrowChargeSource) *ThrowChargeHUD {
	return &ThrowChargeHUD{source: source}
}

// Draw renders the charge bar when the source reports an active charge.
func (h *ThrowChargeHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil || h.source == nil {
		return
	}
	screenX, screenY, ratio, ok := h.source()
	if !ok {
		return
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}

	barBack := color.RGBA{R: 0, G: 0, B: 0, A: 190}
	barFill := color.RGBA{R: 255, G: 196, B: 64, A: 255}
	barFrame := color.RGBA{R: 255, G: 235, B: 110, A: 255}

	left := float32(screenX) - throwChargeBarWidth/2
	top := float32(screenY) - throwChargeBarOffsetY
	vector.FillRect(screen, left, top, throwChargeBarWidth, throwChargeBarHeight, barBack, false)
	if ratio > 0 {
		innerW := throwChargeBarWidth - 2*throwChargeBarBorder
		fillW := float32(float64(innerW) * ratio)
		if fillW > 0 {
			vector.FillRect(screen,
				left+throwChargeBarBorder, top+throwChargeBarBorder,
				fillW, throwChargeBarHeight-2*throwChargeBarBorder,
				barFill, false)
		}
	}
	vector.StrokeRect(screen, left, top, throwChargeBarWidth, throwChargeBarHeight,
		throwChargeBarBorder, barFrame, false)
}
