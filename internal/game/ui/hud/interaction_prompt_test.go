package gamehud

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestInteractionPromptText(t *testing.T) {
	if got, want := interactionPromptText("Chop tree"), "[E] Chop tree"; got != want {
		t.Errorf("interactionPromptText = %q; want %q", got, want)
	}
}

func TestInteractionPromptHUDDrawDoesNotPanic(t *testing.T) {
	screen := ebiten.NewImage(320, 224)

	var nilHUD *InteractionPromptHUD
	nilHUD.Draw(screen)

	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}

	h := NewInteractionPromptHUD(nil, fontText)
	h.Draw(screen)

	h = NewInteractionPromptHUD(func() (string, bool) { return "Chop tree", false }, fontText)
	h.Draw(screen)
	h.Draw(nil)

	h = NewInteractionPromptHUD(func() (string, bool) { return "", true }, fontText)
	h.Draw(screen)

	h = NewInteractionPromptHUD(func() (string, bool) { return "Chop tree", true }, fontText)
	h.Draw(screen)

	h = NewInteractionPromptHUD(func() (string, bool) { return "Chop tree", true }, nil)
	h.Draw(screen)
}
