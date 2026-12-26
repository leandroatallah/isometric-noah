package gamehud

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestThrowItemHUDTextAndDraw(t *testing.T) {
	h := NewThrowItemHUD(nil, nil, nil)
	if got, want := h.text(), "Throw: rock  Food: 0"; got != want {
		t.Errorf("text() = %q; want %q", got, want)
	}
	h = NewThrowItemHUD(func() string { return "food" }, func() int { return 7 }, nil)
	if got, want := h.text(), "Throw: food  Food: 7"; got != want {
		t.Errorf("text() = %q; want %q", got, want)
	}
	selected := "food"
	food := 3
	h = NewThrowItemHUD(func() string { return selected }, func() int { return food }, nil)
	if got, want := h.text(), "Throw: food  Food: 3"; got != want {
		t.Errorf("dynamic text() = %q; want %q", got, want)
	}
	selected = "rock"
	food = 0
	if got, want := h.text(), "Throw: rock  Food: 0"; got != want {
		t.Errorf("updated text() = %q; want %q", got, want)
	}

	screen := ebiten.NewImage(320, 224)
	var nilHUD *ThrowItemHUD
	nilHUD.Draw(screen)
	h.Draw(nil)
	h.Draw(screen)

	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}
	NewThrowItemHUD(func() string { return "food" }, func() int { return 5 }, fontText).Draw(screen)
}
