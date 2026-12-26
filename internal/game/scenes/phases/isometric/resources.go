package gameisometricphase

import (
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	gamehud "github.com/boilerplate/ebiten-template/internal/game/ui/hud"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

// resourceHealthBars scans the scene space for recently hit resource nodes and
// projects their foot anchors into screen-space health bars.
func resourceHealthBars(iso *isometricphasescene.IsoPhaseScene) []gamehud.ResourceHealthBar {
	if iso == nil {
		return nil
	}
	ts := iso.TilemapScene()
	if ts == nil {
		return nil
	}
	space := ts.PhysicsSpace()
	if space == nil {
		return nil
	}

	cfg := iso.IsoConfig()
	cam := iso.Camera()
	width, height := 0.0, 0.0
	if cam != nil {
		width, height = cam.Width(), cam.Height()
	}
	if width <= 0 || height <= 0 {
		appCfg := config.Get()
		width, height = float64(appCfg.ScreenWidth), float64(appCfg.ScreenHeight)
	}

	var bars []gamehud.ResourceHealthBar
	for _, b := range space.Bodies() {
		provider, ok := b.(gameitems.ResourceHealthProvider)
		if !ok {
			continue
		}
		ratio, visible := provider.ResourceHealth()
		if !visible {
			continue
		}
		r := b.Position()
		footX := float64(r.Min.X) + float64(r.Dx())/2
		footY := float64(r.Max.Y)
		sx, sy := cfg.WorldToScreenF(footX, footY, 0)
		if cam != nil {
			sx, sy = cam.Kamera().ApplyCameraTransformToPoint(sx, sy)
		}
		if !screenPointVisible(sx, sy, width, height) {
			continue
		}
		bars = append(bars, gamehud.ResourceHealthBar{
			X:     float32(sx),
			Y:     float32(sy),
			Ratio: float32(ratio),
		})
	}
	return bars
}
