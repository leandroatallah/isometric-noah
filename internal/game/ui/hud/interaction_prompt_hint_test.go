package gamehud

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestKeyedAndHintPromptHUDDrawHeadless(t *testing.T) {
	screen := ebiten.NewImage(320, 224)
	label := func() (string, bool) { return "Call cow", true }

	keyed := NewKeyedPromptHUD("F", label, nil)
	keyed.Draw(screen)
	keyed.Draw(nil)
	if got := interactionPromptKeyText(keyed.actionKey, "Call cow"); got != "[F] Call cow" {
		t.Errorf("keyed prompt text = %q; want [F] Call cow", got)
	}

	hint := NewAnimalHintHUD(func() (string, bool) { return "Back away from the cow!", true }, nil)
	hint.Draw(screen)
	if !hint.keyless {
		t.Error("NewAnimalHintHUD hint.keyless = false; want true")
	}

	var nilHUD *InteractionPromptHUD
	nilHUD.Draw(screen)
}
