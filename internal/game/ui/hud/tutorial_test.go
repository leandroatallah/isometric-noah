package gamehud

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestTutorialHUDDrawHeadless(t *testing.T) {
	screen := ebiten.NewImage(320, 224)

	var nilHUD *TutorialHUD
	nilHUD.Draw(screen)
	nilHUD.Draw(nil)

	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}

	NewTutorialHUD(nil, nil, fontText).Draw(screen)
	NewTutorialHUD(func() []TutorialTask { return nil }, func() (string, bool) { return "", false }, fontText).Draw(screen)
	NewTutorialHUD(func() []TutorialTask {
		return []TutorialTask{
			{Label: "Approach the dog", Done: true},
			{Label: "Capture the dog [E]", Done: false},
		}
	}, func() (string, bool) { return "Great job! Dog captured!", true }, fontText).Draw(screen)
	NewTutorialHUD(func() []TutorialTask {
		return []TutorialTask{{Label: "Done", Done: true}}
	}, func() (string, bool) { return "Great!", true }, nil).Draw(screen)
	NewTutorialHUD(func() []TutorialTask {
		return []TutorialTask{{Label: "Done", Done: true}}
	}, func() (string, bool) { return "Great!", true }, fontText).Draw(nil)
}
