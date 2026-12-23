package gamehud

import (
	"image/color"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	tutorialTextSize    = 6
	tutorialPadX        = 3
	tutorialPadY        = 2
	tutorialMargin      = 3
	tutorialLineGap     = 1
	tutorialStrikeWidth = 1
	tutorialBannerGap   = 24
)

// TutorialTask is one mission row in the tutorial todo list.
type TutorialTask struct {
	Label string
	Done  bool
}

// TutorialTasksSource returns the current tutorial missions for this frame.
type TutorialTasksSource func() []TutorialTask

// TutorialBannerSource returns the positive feedback banner text when visible.
type TutorialBannerSource func() (string, bool)

// TutorialHUD renders the tutorial mission list in a screen corner and a
// positive reward banner near the top center.
type TutorialHUD struct {
	tasks  TutorialTasksSource
	banner TutorialBannerSource
	font   *font.FontText
}

// NewTutorialHUD builds the tutorial HUD. Nil sources and fonts are safe.
func NewTutorialHUD(
	tasks TutorialTasksSource,
	banner TutorialBannerSource,
	fontText *font.FontText,
) *TutorialHUD {
	return &TutorialHUD{
		tasks:  tasks,
		banner: banner,
		font:   fontText,
	}
}

// Draw renders the mission list and feedback banner. It is safe with nil
// receivers, screens, sources, and fonts.
func (h *TutorialHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil {
		return
	}
	if h.tasks != nil {
		h.drawTasks(screen)
	}
	if h.banner != nil {
		h.drawBanner(screen)
	}
}

func (h *TutorialHUD) drawTasks(screen *ebiten.Image) {
	tasks := h.tasks()
	if len(tasks) == 0 {
		return
	}
	rows := make([]string, 0, len(tasks)+1)
	rows = append(rows, "Tutorial")
	for _, task := range tasks {
		prefix := "[ ] "
		if task.Done {
			prefix = "[x] "
		}
		rows = append(rows, prefix+task.Label)
	}

	bounds := screen.Bounds()
	boxW, boxH := float32(0), float32(0)
	lineH := float32(tutorialTextSize + tutorialLineGap)
	if h.font != nil {
		for _, row := range rows {
			w, _ := text.Measure(row, h.font.NewFace(tutorialTextSize), 0)
			if float32(w) > boxW {
				boxW = float32(w)
			}
		}
	} else {
		for _, row := range rows {
			if w := float32(len(row) * tutorialTextSize / 2); w > boxW {
				boxW = w
			}
		}
		lineH = tutorialTextSize + tutorialLineGap
	}
	boxW += 2 * tutorialPadX
	boxH = float32(len(rows))*lineH + 2*tutorialPadY

	x := float32(bounds.Max.X) - boxW - tutorialMargin
	if x < float32(bounds.Min.X) {
		x = float32(bounds.Min.X)
	}
	y := float32(bounds.Min.Y) + tutorialMargin
	if y+boxH > float32(bounds.Max.Y) {
		y = float32(bounds.Max.Y) - boxH
	}

	vector.FillRect(screen, x, y, boxW, boxH, color.RGBA{R: 0, G: 0, B: 0, A: 180}, false)
	vector.StrokeRect(screen, x, y, boxW, boxH, 1, color.RGBA{R: 255, G: 235, B: 110, A: 255}, false)
	if h.font == nil {
		return
	}

	textX := x + tutorialPadX
	textY := y + tutorialPadY
	titleColor := color.RGBA{R: 255, G: 235, B: 110, A: 255}
	doneColor := color.RGBA{R: 160, G: 160, B: 160, A: 255}
	for idx, row := range rows {
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(textX), float64(textY+float32(idx)*lineH))
		if idx == 0 {
			op.ColorScale.ScaleWithColor(titleColor)
		} else if tasks[idx-1].Done {
			op.ColorScale.ScaleWithColor(doneColor)
		} else {
			op.ColorScale.ScaleWithColor(color.White)
		}
		h.font.Draw(screen, row, tutorialTextSize, op)
		if idx > 0 && tasks[idx-1].Done {
			w, _ := text.Measure(row, h.font.NewFace(tutorialTextSize), 0)
			strikeY := textY + float32(idx)*lineH + float32(tutorialTextSize)/2
			vector.FillRect(screen, textX, strikeY, float32(w), tutorialStrikeWidth, doneColor, false)
		}
	}
}

func (h *TutorialHUD) drawBanner(screen *ebiten.Image) {
	msg, ok := h.banner()
	if !ok || msg == "" {
		return
	}
	bounds := screen.Bounds()
	boxW, boxH := float32(0), float32(tutorialTextSize+2*tutorialPadY)
	if h.font != nil {
		w, _ := text.Measure(msg, h.font.NewFace(tutorialTextSize), 0)
		boxW = float32(w)
	} else {
		boxW = float32(len(msg) * tutorialTextSize / 2)
	}
	boxW += 2 * tutorialPadX
	x := float32(bounds.Min.X) + (float32(bounds.Dx())-boxW)/2
	y := float32(bounds.Min.Y) + tutorialBannerGap

	vector.FillRect(screen, x, y, boxW, boxH, color.RGBA{R: 0, G: 0, B: 0, A: 210}, false)
	vector.StrokeRect(screen, x, y, boxW, boxH, 1, color.RGBA{R: 90, G: 220, B: 120, A: 255}, false)
	if h.font == nil {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x+tutorialPadX), float64(y+tutorialPadY))
	op.ColorScale.ScaleWithColor(color.RGBA{R: 180, G: 255, B: 190, A: 255})
	h.font.Draw(screen, msg, tutorialTextSize, op)
}
