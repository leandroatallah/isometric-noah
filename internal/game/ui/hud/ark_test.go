package gamehud

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/boilerplate/ebiten-template/internal/game/ark"
	"github.com/hajimehoshi/ebiten/v2"
)

type stubArkStatus struct {
	requirement ark.MaterialCost
	deposited   ark.MaterialCost
	complete    bool
}

func (s *stubArkStatus) Requirement() ark.MaterialCost { return s.requirement }
func (s *stubArkStatus) Deposited() ark.MaterialCost   { return s.deposited }
func (s *stubArkStatus) Complete() bool                { return s.complete }

func TestArkHUDText(t *testing.T) {
	tests := []struct {
		name   string
		status ArkStatus
		want   string
	}{
		{
			name: "incomplete requirement list",
			status: &stubArkStatus{
				requirement: ark.MaterialCost{Wood: 6, Stone: 3},
				deposited:   ark.MaterialCost{Wood: 2, Stone: 1},
			},
			want: "Ark: Wood 2/6  Stone 1/3",
		},
		{
			name: "wood only requirement",
			status: &stubArkStatus{
				requirement: ark.MaterialCost{Wood: 4},
				deposited:   ark.MaterialCost{Wood: 2},
			},
			want: "Ark: Wood 2/4",
		},
		{
			name: "complete",
			status: &stubArkStatus{
				requirement: ark.MaterialCost{Wood: 6, Stone: 3},
				deposited:   ark.MaterialCost{Wood: 6, Stone: 3},
				complete:    true,
			},
			want: "Ark: Complete",
		},
		{
			name:   "zero requirement",
			status: &stubArkStatus{},
			want:   "Ark: Complete",
		},
		{
			name:   "nil status",
			status: nil,
			want:   "Ark: 0/0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewArkHUD(tc.status, nil)
			if got := h.text(); got != tc.want {
				t.Errorf("text() = %q; want %q", got, tc.want)
			}
		})
	}
}

func TestArkHUDDrawDoesNotPanic(t *testing.T) {
	screen := ebiten.NewImage(320, 224)

	var nilHUD *ArkHUD
	nilHUD.Draw(screen)

	h := NewArkHUD(nil, nil)
	h.Draw(nil)
	h.Draw(screen)

	fontText, err := font.NewFontText(os.DirFS("."), "assets/fonts/pressstart2p.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}
	h = NewArkHUD(&stubArkStatus{
		requirement: ark.MaterialCost{Wood: 6, Stone: 3},
		deposited:   ark.MaterialCost{Wood: 2, Stone: 1},
	}, fontText)
	h.Draw(screen)

	h = NewArkHUD(&stubArkStatus{
		requirement: ark.MaterialCost{Wood: 6, Stone: 3},
		deposited:   ark.MaterialCost{Wood: 6, Stone: 3},
		complete:    true,
	}, fontText)
	h.Draw(screen)
}
