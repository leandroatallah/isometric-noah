package gamehud

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestPriorityPromptHUDShowsLowestPriorityActive(t *testing.T) {
	active := func(label string) InteractionPromptSource {
		return func() (string, bool) { return label, label != "" }
	}
	hud := NewPriorityPromptHUD([]PromptCandidate{
		{Priority: PromptPriorityCall, ActionKey: "F", Source: active("Call cow")},
		{Priority: PromptPriorityInteraction, ActionKey: "E", Source: active("Talk")},
		{Priority: PromptPriorityCompanion, ActionKey: "C", Source: active("Ride mount")},
	}, nil)

	got, ok := hud.ActivePrompt()
	if !ok {
		t.Fatal("ActivePrompt() ok = false; want true")
	}
	if want := "[E] Talk"; got != want {
		t.Errorf("ActivePrompt() = %q; want %q", got, want)
	}

	hud.Draw(ebiten.NewImage(320, 224))
	hud.Draw(nil)
}

func TestPriorityPromptHUDTieKeepsFirstAndSkipsInactive(t *testing.T) {
	hud := NewPriorityPromptHUD([]PromptCandidate{
		{Priority: PromptPriorityInteraction, ActionKey: "E", Source: func() (string, bool) { return "", false }},
		{Priority: PromptPriorityHint, Keyless: true, Source: func() (string, bool) { return "Back away!", true }},
		{Priority: PromptPriorityHint, Keyless: true, Source: func() (string, bool) { return "Second hint", true }},
		{Priority: PromptPriorityCapture, ActionKey: "E", Source: func() (string, bool) { return "Capture cow", true }},
	}, nil)

	got, ok := hud.ActivePrompt()
	if !ok {
		t.Fatal("ActivePrompt() ok = false; want true")
	}
	if want := "Back away!"; got != want {
		t.Errorf("ActivePrompt() = %q; want %q", got, want)
	}

	empty := NewPriorityPromptHUD(nil, nil)
	if got, ok := empty.ActivePrompt(); ok || got != "" {
		t.Errorf("empty ActivePrompt() = (%q, %v); want (\"\", false)", got, ok)
	}
	var nilHUD *PriorityPromptHUD
	if _, ok := nilHUD.ActivePrompt(); ok {
		t.Error("nil ActivePrompt() ok = true; want false")
	}
	nilHUD.Draw(ebiten.NewImage(320, 224))
}
