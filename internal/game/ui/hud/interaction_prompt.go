package gamehud

import (
	"image/color"
	"math"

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
	companionPromptActionKey   = "C"
)

// Action prompt priorities for the single bottom-center prompt slot. Lower
// values win when several prompts are active at the same time.
const (
	// PromptPriorityInteraction is the scene's current interact target
	// (talk, harvest, exit, ark deposit).
	PromptPriorityInteraction = 0
	// PromptPriorityHint is a keyless warning such as "Back away from the cow!".
	PromptPriorityHint = 1
	// PromptPriorityCapture is the animal capture prompt.
	PromptPriorityCapture = 2
	// PromptPriorityCompanion is the companion/mount activation prompt.
	PromptPriorityCompanion = 3
	// PromptPriorityCall is the animal call prompt.
	PromptPriorityCall = 4
)

// InteractionPromptSource returns the current action label and whether a
// prompt should be shown. The HUD renders the key hint around it.
type InteractionPromptSource func() (label string, ok bool)

// InteractionPromptHUD renders a bottom-center action hint while the player is
// close enough to use the action key on a resource or other interactable.
type InteractionPromptHUD struct {
	source    InteractionPromptSource
	font      *font.FontText
	actionKey string
	keyless   bool
}

// NewInteractionPromptHUD builds the action prompt HUD.
func NewInteractionPromptHUD(source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD {
	return &InteractionPromptHUD{
		source:    source,
		font:      fontText,
		actionKey: interactionPromptActionKey,
	}
}

// NewCompanionPromptHUD builds the companion/mount action prompt HUD using the
// companion-action key hint.
func NewCompanionPromptHUD(source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD {
	return &InteractionPromptHUD{
		source:    source,
		font:      fontText,
		actionKey: companionPromptActionKey,
	}
}

// NewKeyedPromptHUD builds an action prompt HUD with an explicit key hint.
func NewKeyedPromptHUD(actionKey string, source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD {
	return &InteractionPromptHUD{
		source:    source,
		font:      fontText,
		actionKey: actionKey,
	}
}

// NewAnimalHintHUD builds a hint HUD that draws plain text without a key prefix.
func NewAnimalHintHUD(source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD {
	return &InteractionPromptHUD{
		source:  source,
		font:    fontText,
		keyless: true,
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

	textLabel := label
	if !h.keyless {
		actionKey := h.actionKey
		if actionKey == "" {
			actionKey = interactionPromptActionKey
		}
		textLabel = interactionPromptKeyText(actionKey, label)
	}
	drawPromptBox(screen, h.font, textLabel)
}

// PromptCandidate is one action prompt that can hold the shared action prompt
// slot. Priority orders it against the other candidates.
type PromptCandidate struct {
	Priority  int
	ActionKey string
	Keyless   bool
	Source    InteractionPromptSource
}

// PriorityPromptHUD draws at most one action prompt. Each frame it asks every
// candidate for its label and draws only the active candidate with the lowest
// Priority value. Ties keep the first candidate in the list.
type PriorityPromptHUD struct {
	candidates []PromptCandidate
	font       *font.FontText
}

// NewPriorityPromptHUD builds a HUD that shows only the highest-priority
// active prompt from candidates.
func NewPriorityPromptHUD(candidates []PromptCandidate, fontText *font.FontText) *PriorityPromptHUD {
	return &PriorityPromptHUD{
		candidates: append([]PromptCandidate(nil), candidates...),
		font:       fontText,
	}
}

// ActivePrompt returns the formatted text of the prompt selected for display,
// or false when no candidate is active.
func (h *PriorityPromptHUD) ActivePrompt() (string, bool) {
	if h == nil {
		return "", false
	}
	bestPriority := math.MaxInt
	var bestText string
	for _, c := range h.candidates {
		if c.Source == nil {
			continue
		}
		label, ok := c.Source()
		if !ok || label == "" || c.Priority >= bestPriority {
			continue
		}
		textLabel := label
		if !c.Keyless {
			key := c.ActionKey
			if key == "" {
				key = interactionPromptActionKey
			}
			textLabel = interactionPromptKeyText(key, label)
		}
		bestPriority = c.Priority
		bestText = textLabel
	}
	if bestText == "" {
		return "", false
	}
	return bestText, true
}

// Draw renders the single selected prompt.
func (h *PriorityPromptHUD) Draw(screen *ebiten.Image) {
	if h == nil || screen == nil || h.font == nil {
		return
	}
	textLabel, ok := h.ActivePrompt()
	if !ok {
		return
	}
	drawPromptBox(screen, h.font, textLabel)
}

func drawPromptBox(screen *ebiten.Image, fontText *font.FontText, textLabel string) {
	bounds := screen.Bounds()
	textW, textH := text.Measure(textLabel, fontText.NewFace(interactionPromptSize), 0)
	boxW := float32(textW) + 2*interactionPromptPadX
	boxH := float32(textH) + 2*interactionPromptPadY

	x := float32(bounds.Min.X) + (float32(bounds.Dx())-boxW)/2
	y := float32(bounds.Min.Y) + float32(bounds.Dy()) - boxH - interactionPromptBottomGap

	vector.FillRect(screen, x, y, boxW, boxH, color.RGBA{R: 0, G: 0, B: 0, A: 190}, false)
	vector.StrokeRect(screen, x, y, boxW, boxH, 1, color.RGBA{R: 255, G: 235, B: 110, A: 255}, false)

	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x+interactionPromptPadX), float64(y+interactionPromptPadY))
	op.ColorScale.ScaleWithColor(color.White)
	fontText.Draw(screen, textLabel, interactionPromptSize, op)
}

func interactionPromptText(label string) string {
	return interactionPromptKeyText(interactionPromptActionKey, label)
}

func companionPromptText(label string) string {
	return interactionPromptKeyText(companionPromptActionKey, label)
}

func interactionPromptKeyText(key, label string) string {
	return "[" + key + "] " + label
}
