package animals

import (
	"testing"

	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

type fixedRule struct {
	report RuleReport
}

func (r *fixedRule) Kind() string            { return "fixed" }
func (r *fixedRule) Report() RuleReport      { return r.report }
func (r *fixedRule) Handle(Event) RuleReport { return r.report }
func (r *fixedRule) Reset()                  {}

func TestMoodParseValidAndLabel(t *testing.T) {
	tests := []struct {
		input string
		want  Mood
		valid bool
		label string
	}{
		{"docile", MoodDocile, true, "Docile"},
		{"Stressed", MoodStressed, true, "Stressed"},
		{" HOSTILE ", MoodHostile, true, "Hostile"},
		{"", MoodDocile, true, "Docile"},
		{"angry", MoodDocile, true, "Docile"},
	}
	for _, tt := range tests {
		got := ParseMood(tt.input)
		if got != tt.want || got.Valid() != tt.valid || got.Label() != tt.label {
			t.Errorf("ParseMood(%q) = %q valid=%v label=%q; want %q/%v/%q",
				tt.input, got, got.Valid(), got.Label(), tt.want, tt.valid, tt.label)
		}
	}
}

func TestAnimalMoodDefaultsAndStatusEvents(t *testing.T) {
	a := NewAnimal(Config{ID: "cow_0", Mood: Mood("bogus")})
	if got := a.Mood(); got != MoodDocile {
		t.Errorf("invalid mood = %q; want docile", got)
	}
	if got := a.Name(); got != "" {
		t.Errorf("default Name = %q; want empty", got)
	}

	var events []StatusEvent
	a.OnStatusChange(func(ev StatusEvent) { events = append(events, ev) })
	if a.SetMood(MoodDocile) {
		t.Error("SetMood(same) = true; want false")
	}
	if len(events) != 0 {
		t.Errorf("events after same mood = %d; want 0", len(events))
	}
	if !a.SetMood(MoodStressed) {
		t.Fatal("SetMood(stressed) = false; want true")
	}
	if len(events) != 1 || events[0].Mood != MoodStressed || events[0].Label != "Stressed" {
		t.Errorf("events = %+v; want one stressed status event", events)
	}
	if !a.SetMood(Mood("bogus")) || a.Mood() != MoodDocile {
		t.Errorf("SetMood(bogus) mood = %q; want docile fallback", a.Mood())
	}
	var nilAnimal *Animal
	if nilAnimal.Mood() != MoodDocile || nilAnimal.SetMood(MoodHostile) || nilAnimal.Name() != "" {
		t.Error("nil animal mood methods should be safe zero values")
	}
}

func TestAnimalStatusLabelShowsMoodWithoutCallProgress(t *testing.T) {
	a := NewAnimal(Config{
		ID:   "cow_0",
		Name: "cow",
		Mood: MoodStressed,
		Rule: &fixedRule{report: RuleReport{Progress: 1, Required: 3}},
	})
	if got, want := a.StatusLabel(), "Stressed"; got != want {
		t.Errorf("wild label = %q; want %q", got, want)
	}
	if got := a.Name(); got != "cow" {
		t.Errorf("Name = %q; want cow", got)
	}

	complete := NewAnimal(Config{
		ID:   "cow_0",
		Mood: MoodDocile,
		Rule: &fixedRule{report: RuleReport{Progress: 3, Required: 3, Complete: true}},
	})
	if got, want := complete.StatusLabel(), "Docile"; got != want {
		t.Errorf("complete label = %q; want %q", got, want)
	}
	if !complete.Capture() {
		t.Fatal("Capture of completed rule = false")
	}
	if got, want := complete.StatusLabel(), "Captured (Docile)"; got != want {
		t.Errorf("captured label = %q; want %q", got, want)
	}
}

func TestCapturePromptUsesAnimalName(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	body := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 32, 32))
	body.SetPosition(100, 100)
	near := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16))
	near.SetPosition(110, 100)

	named := NewAnimal(Config{ID: "cow_0", Name: "cow", Rule: NewAutomaticRule()})
	ix := NewInteraction(named, body, cfg, nil)
	if got := ix.CapturePrompt(near); got != "Capture cow" {
		t.Errorf("named CapturePrompt = %q; want Capture cow", got)
	}

	plain := NewAnimal(Config{ID: "dog_0", Rule: NewAutomaticRule()})
	ix = NewInteraction(plain, body, cfg, nil)
	if got := ix.CapturePrompt(near); got != "Capture animal" {
		t.Errorf("plain CapturePrompt = %q; want Capture animal", got)
	}
}
