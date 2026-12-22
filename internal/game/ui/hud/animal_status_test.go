package gamehud

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestAnimalStatusHUDDrawHeadless(t *testing.T) {
	screen := ebiten.NewImage(320, 224)

	var nilHUD *AnimalStatusHUD
	nilHUD.Draw(screen)
	nilHUD.Draw(nil)

	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}

	NewAnimalStatusHUD(nil, fontText).Draw(screen)
	NewAnimalStatusHUD(func() []AnimalStatusLabel { return nil }, fontText).Draw(screen)
	NewAnimalStatusHUD(func() []AnimalStatusLabel {
		return []AnimalStatusLabel{{X: 120, Y: 80, Text: "Docile"}}
	}, fontText).Draw(screen)
	NewAnimalStatusHUD(func() []AnimalStatusLabel {
		return []AnimalStatusLabel{{X: 120, Y: 80, Text: ""}, {X: 500, Y: 500, Text: "Skittish"}}
	}, nil).Draw(screen)
	NewAnimalStatusHUD(func() []AnimalStatusLabel {
		return []AnimalStatusLabel{{X: 120, Y: 80, Text: "Captured (Skittish)"}}
	}, fontText).Draw(nil)
}

func TestCompanionPromptHUDTextAndDraw(t *testing.T) {
	if got, want := companionPromptText("Activate companion"), "[C] Activate companion"; got != want {
		t.Errorf("companionPromptText = %q; want %q", got, want)
	}
	screen := ebiten.NewImage(320, 224)
	var nilHUD *InteractionPromptHUD
	nilHUD.Draw(screen)

	NewCompanionPromptHUD(func() (string, bool) { return "Ride mount", true }, nil).Draw(screen)
	NewCompanionPromptHUD(func() (string, bool) { return "", true }, nil).Draw(screen)
	NewCompanionPromptHUD(nil, nil).Draw(screen)

	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}
	NewCompanionPromptHUD(func() (string, bool) { return "Activate companion", true }, fontText).Draw(screen)
	NewCompanionPromptHUD(func() (string, bool) { return "Ride mount", true }, fontText).Draw(nil)
}
