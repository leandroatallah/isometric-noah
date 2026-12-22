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
	resourcesHUDX    = 4
	resourcesHUDY    = 4
	resourcesHUDSize = 8
	resourcesHUDPadX = 4
	resourcesHUDPadY = 4
	resourcesHUDMinW = 152
	resourcesHUDMinH = 16
)

// MaterialCounter is the resource source the HUD reads. *gameitems.Materials
// satisfies it.
type MaterialCounter interface {
	Wood() int
	Stone() int
}

// CappedMaterialCounter is an optional extension for counters that expose a
// collection cap. When the resource is full the HUD shows current/limit so the
// player can see why resource nodes stopped granting material.
type CappedMaterialCounter interface {
	WoodLimit() (int, bool)
	StoneLimit() (int, bool)
}

// ResourcesHUD is a small top-left overlay showing harvested wood and stone.
type ResourcesHUD struct {
	counter MaterialCounter
	font    *font.FontText
}

// NewResourcesHUD builds the resources HUD. A nil counter is treated as zero
// resources and a nil font still renders the background without text.
func NewResourcesHUD(counter MaterialCounter, fontText *font.FontText) *ResourcesHUD {
	return &ResourcesHUD{
		counter: counter,
		font:    fontText,
	}
}

// Draw renders the resource counts in the top-left corner. The box grows with
// the text so multi-digit totals stay inside it.
func (h *ResourcesHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil {
		return
	}

	label := h.text()
	boxW, boxH := float32(resourcesHUDMinW), float32(resourcesHUDMinH)
	if h.font != nil {
		textW, textH := text.Measure(label, h.font.NewFace(resourcesHUDSize), 0)
		boxW = max(float32(textW)+2*resourcesHUDPadX, resourcesHUDMinW)
		boxH = max(float32(textH)+2*resourcesHUDPadY, resourcesHUDMinH)
	}

	vector.FillRect(
		screen,
		resourcesHUDX, resourcesHUDY, boxW, boxH,
		color.RGBA{R: 0, G: 0, B: 0, A: 160},
		false,
	)

	if h.font == nil {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(resourcesHUDX+resourcesHUDPadX, resourcesHUDY+resourcesHUDPadY)
	op.ColorScale.ScaleWithColor(color.White)
	h.font.Draw(screen, label, resourcesHUDSize, op)
}

func (h *ResourcesHUD) text() string {
	wood, stone := 0, 0
	if h.counter != nil {
		wood = h.counter.Wood()
		stone = h.counter.Stone()
	}
	woodLimit, woodLimited := h.woodLimit()
	stoneLimit, stoneLimited := h.stoneLimit()
	return fmt.Sprintf(
		"Wood: %s  Stone: %s",
		resourceAmount(wood, woodLimit, woodLimited),
		resourceAmount(stone, stoneLimit, stoneLimited),
	)
}

func (h *ResourcesHUD) woodLimit() (int, bool) {
	capped, ok := h.counter.(CappedMaterialCounter)
	if !ok {
		return 0, false
	}
	return capped.WoodLimit()
}

func (h *ResourcesHUD) stoneLimit() (int, bool) {
	capped, ok := h.counter.(CappedMaterialCounter)
	if !ok {
		return 0, false
	}
	return capped.StoneLimit()
}

func resourceAmount(value int, limit int, limited bool) string {
	if !limited {
		return fmt.Sprintf("%d", value)
	}
	return fmt.Sprintf("%d/%d", value, limit)
}
