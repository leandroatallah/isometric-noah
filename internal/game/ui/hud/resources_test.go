package gamehud

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/hajimehoshi/ebiten/v2"
)

type stubMaterials struct {
	wood  int
	stone int
}

func (s *stubMaterials) Wood() int  { return s.wood }
func (s *stubMaterials) Stone() int { return s.stone }

func TestResourcesHUDText(t *testing.T) {
	var nilHUD *ResourcesHUD
	if got := nilHUD; got != nil {
		t.Fatal("expected nil HUD")
	}

	h := NewResourcesHUD(nil, nil)
	if got, want := h.text(), "Wood: 0  Stone: 0"; got != want {
		t.Errorf("text() = %q; want %q", got, want)
	}

	materials := &stubMaterials{wood: 3, stone: 2}
	h = NewResourcesHUD(materials, nil)
	if got, want := h.text(), "Wood: 3  Stone: 2"; got != want {
		t.Errorf("text() = %q; want %q", got, want)
	}

	materials.wood = 12
	materials.stone = 7
	if got, want := h.text(), "Wood: 12  Stone: 7"; got != want {
		t.Errorf("text() after update = %q; want %q", got, want)
	}
}

func TestResourcesHUDDrawDoesNotPanic(t *testing.T) {
	screen := ebiten.NewImage(320, 224)

	var nilHUD *ResourcesHUD
	nilHUD.Draw(screen)

	h := NewResourcesHUD(nil, nil)
	h.Draw(nil)
	h.Draw(screen)

	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}
	h = NewResourcesHUD(&stubMaterials{wood: 4, stone: 1}, fontText)
	h.Draw(screen)
}

func TestResourcesHUDDynamicWidth(t *testing.T) {
	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}
	screen := ebiten.NewImage(320, 224)
	h := NewResourcesHUD(&stubMaterials{wood: 100, stone: 100}, fontText)
	h.Draw(screen)
}
