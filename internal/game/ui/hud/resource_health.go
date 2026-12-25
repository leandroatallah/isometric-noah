package gamehud

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	resourceHealthBarWidth   = 22
	resourceHealthBarHeight  = 4
	resourceHealthBarBorder  = 1
	resourceHealthBarOffsetY = 4
)

// ResourceHealthBar is one screen-space resource health bar. X is the bar
// center and Y is the resource's projected foot anchor.
type ResourceHealthBar struct {
	X     float32
	Y     float32
	Ratio float32
}

// ResourceHealthSource returns the health bars to render this frame.
type ResourceHealthSource func() []ResourceHealthBar

// ResourceHealthHUD renders a small health bar below each recently hit tree
// or rock.
type ResourceHealthHUD struct {
	source ResourceHealthSource
}

// NewResourceHealthHUD builds the resource health bar HUD.
func NewResourceHealthHUD(source ResourceHealthSource) *ResourceHealthHUD {
	return &ResourceHealthHUD{source: source}
}

// Draw renders every active bar below its anchor. It is safe with nil
// receivers, screens, and sources.
func (h *ResourceHealthHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil || h.source == nil {
		return
	}
	for _, bar := range h.source() {
		ratio := bar.Ratio
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}

		left := bar.X - resourceHealthBarWidth/2
		top := bar.Y + resourceHealthBarOffsetY
		vector.FillRect(screen, left, top,
			resourceHealthBarWidth, resourceHealthBarHeight,
			color.RGBA{R: 0, G: 0, B: 0, A: 190}, false)
		if ratio > 0 {
			innerW := float32(resourceHealthBarWidth - 2*resourceHealthBarBorder)
			fillW := innerW * ratio
			vector.FillRect(screen,
				left+resourceHealthBarBorder, top+resourceHealthBarBorder,
				fillW, resourceHealthBarHeight-2*resourceHealthBarBorder,
				color.RGBA{R: 104, G: 214, B: 96, A: 255}, false)
		}
		vector.StrokeRect(screen, left, top,
			resourceHealthBarWidth, resourceHealthBarHeight,
			resourceHealthBarBorder,
			color.RGBA{R: 255, G: 235, B: 110, A: 255}, false)
	}
}
