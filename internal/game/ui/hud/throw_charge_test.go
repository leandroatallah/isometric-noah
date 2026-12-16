package gamehud

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestThrowChargeHUD_DrawGuardsAndEmptySource(t *testing.T) {
	screen := ebiten.NewImage(320, 224)

	var nilHUD *ThrowChargeHUD
	nilHUD.Draw(screen)

	h := NewThrowChargeHUD(nil)
	h.Draw(screen)
	h.Draw(nil)

	h = NewThrowChargeHUD(func() (float64, float64, float64, bool) {
		return 160, 100, 1, false
	})
	h.Draw(screen)
}

func TestThrowChargeHUD_DrawDoesNotPanicAcrossRatios(t *testing.T) {
	for _, ratio := range []float64{-1, 0, 0.25, 0.5, 1, 2} {
		screen := ebiten.NewImage(320, 224)
		h := NewThrowChargeHUD(func() (float64, float64, float64, bool) {
			return 160, 100, ratio, true
		})
		h.Draw(screen)
	}
}
