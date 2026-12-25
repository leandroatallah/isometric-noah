package gamehud

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestResourceHealthHUDDrawIsSafe(t *testing.T) {
	screen := ebiten.NewImage(64, 64)

	NewResourceHealthHUD(nil).Draw(screen)

	hud := NewResourceHealthHUD(func() []ResourceHealthBar {
		return []ResourceHealthBar{
			{X: 32, Y: 20, Ratio: 0.5},
			{X: 10, Y: 10, Ratio: 2},
			{X: 5, Y: 5, Ratio: -1},
		}
	})
	hud.Draw(screen)
}
