package gamehud

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/boilerplate/ebiten-template/internal/game/ark"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	arkHUDMargins = 4
	arkHUDSize    = 8
	arkHUDPadX    = 4
	arkHUDPadY    = 4
	arkHUDMinW    = 120
	arkHUDMinH    = 16
)

// ArkStatus is the Ark progress source the HUD reads. *ark.Progress satisfies
// it.
type ArkStatus interface {
	Requirement() ark.MaterialCost
	Deposited() ark.MaterialCost
	Complete() bool
}

// ArkHUD is a top-right overlay showing the single Ark requirement list and
// how much has been deposited.
type ArkHUD struct {
	status ArkStatus
	font   *font.FontText
}

// NewArkHUD builds the Ark HUD. A nil status is treated as zero progress and a
// nil font still renders the background without text.
func NewArkHUD(status ArkStatus, fontText *font.FontText) *ArkHUD {
	return &ArkHUD{
		status: status,
		font:   fontText,
	}
}

// Draw renders the Ark status in the top-right corner.
func (h *ArkHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil {
		return
	}

	label := h.text()
	boxW, boxH := float32(arkHUDMinW), float32(arkHUDMinH)
	if h.font != nil {
		textW, textH := text.Measure(label, h.font.NewFace(arkHUDSize), 0)
		boxW = max(float32(textW)+2*arkHUDPadX, arkHUDMinW)
		boxH = max(float32(textH)+2*arkHUDPadY, arkHUDMinH)
	}

	bounds := screen.Bounds()
	x := float32(bounds.Max.X) - boxW - arkHUDMargins
	if x < float32(bounds.Min.X) {
		x = float32(bounds.Min.X)
	}
	y := float32(bounds.Min.Y) + arkHUDMargins

	vector.FillRect(
		screen,
		x, y, boxW, boxH,
		color.RGBA{R: 0, G: 0, B: 0, A: 160},
		false,
	)

	if h.font == nil {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x+arkHUDPadX), float64(y+arkHUDPadY))
	op.ColorScale.ScaleWithColor(color.White)
	h.font.Draw(screen, label, arkHUDSize, op)
}

func (h *ArkHUD) text() string {
	if h == nil || h.status == nil {
		return "Ark: 0/0"
	}
	req := h.status.Requirement()
	dep := h.status.Deposited()
	if req.Wood <= 0 && req.Stone <= 0 {
		return "Ark: Complete"
	}
	if h.status.Complete() {
		return "Ark: Complete"
	}
	parts := make([]string, 0, 2)
	if req.Wood > 0 {
		parts = append(parts, fmt.Sprintf("Wood %d/%d", dep.Wood, req.Wood))
	}
	if req.Stone > 0 {
		parts = append(parts, fmt.Sprintf("Stone %d/%d", dep.Stone, req.Stone))
	}
	return "Ark: " + strings.Join(parts, "  ")
}
