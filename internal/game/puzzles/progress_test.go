package puzzles

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

func TestProgressAdvanceCapReset(t *testing.T) {
	tests := []struct {
		name         string
		required     int
		steps        []int
		wantCurrent  int
		wantComplete bool
	}{
		{name: "three steps", required: 3, steps: []int{1, 1, 1}, wantCurrent: 3, wantComplete: true},
		{name: "clamps overflow", required: 3, steps: []int{5}, wantCurrent: 3, wantComplete: true},
		{name: "ignores after complete", required: 2, steps: []int{1, 1, 1}, wantCurrent: 2, wantComplete: true},
		{name: "zero required complete", required: 0, steps: nil, wantCurrent: 0, wantComplete: true},
		{name: "negative required complete", required: -2, steps: nil, wantCurrent: 0, wantComplete: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewProgress(tt.required)
			if got := p.Required(); got != max(tt.required, 0) {
				t.Errorf("Required = %d; want %d", got, max(tt.required, 0))
			}
			for _, delta := range tt.steps {
				p.Advance(delta)
			}
			if p.Current() != tt.wantCurrent || p.Complete() != tt.wantComplete {
				t.Errorf("progress = %d/%d complete=%v; want %d/%d %v",
					p.Current(), p.Required(), p.Complete(),
					tt.wantCurrent, max(tt.required, 0), tt.wantComplete)
			}
			p.Reset()
			if p.Current() != 0 || p.Complete() != tt.wantComplete && tt.required <= 0 {
				t.Errorf("after Reset current=%d complete=%v", p.Current(), p.Complete())
			}
			if tt.required > 0 && p.Complete() {
				t.Errorf("after Reset complete = true; want false")
			}
		})
	}
	var nilProgress *Progress
	nilProgress.Advance(1)
	nilProgress.Reset()
	if nilProgress.Current() != 0 || nilProgress.Required() != 0 || nilProgress.Complete() {
		t.Error("nil Progress methods should be zero/false")
	}
}

func TestStepRuleEventsCompletionReset(t *testing.T) {
	rule := NewStepRule("puzzle", "gate", "gate", "", "food")
	if rule.Kind() != "puzzle" {
		t.Errorf("Kind = %q; want puzzle", rule.Kind())
	}
	if report := rule.Report(); report.Progress != 0 || report.Required != 2 || report.Complete {
		t.Errorf("initial report = %+v; want 0/2 incomplete", report)
	}
	if report := rule.Handle(animals.Event{Kind: animals.TriggerStep, Step: "unknown"}); report.Progress != 0 || report.Complete {
		t.Errorf("unknown step report = %+v; want unchanged", report)
	}
	if report := rule.Handle(animals.Event{Kind: animals.TriggerStep, Step: "gate"}); report.Progress != 1 || report.Complete {
		t.Errorf("first step report = %+v; want 1/2 incomplete", report)
	}
	if report := rule.Handle(animals.Event{Kind: animals.TriggerStep, Step: "gate"}); report.Progress != 1 || report.Complete {
		t.Errorf("duplicate step report = %+v; want unchanged", report)
	}
	if report := rule.Handle(animals.Event{Kind: animals.TriggerStep, Step: "food"}); report.Progress != 2 || !report.Complete {
		t.Errorf("second step report = %+v; want 2/2 complete", report)
	}
	if report := rule.Handle(animals.Event{Kind: animals.TriggerStep, Step: "food"}); report.Progress != 2 || !report.Complete {
		t.Errorf("repeat after complete = %+v; want complete unchanged", report)
	}
	if report := rule.Handle(animals.Event{Kind: animals.TriggerFailure}); !report.Reset || report.Complete || report.Progress != 0 {
		t.Errorf("failure report = %+v; want reset incomplete 0", report)
	}
	rule.Handle(animals.Event{Kind: animals.TriggerStep, Step: "gate"})
	if report := rule.Handle(animals.Event{Kind: animals.TriggerReset}); !report.Reset || report.Progress != 0 {
		t.Errorf("reset report = %+v; want reset 0", report)
	}
	if got := NewStepRule("").Kind(); got != "steps" {
		t.Errorf("default Kind = %q; want steps", got)
	}

	var nilRule *StepRule
	nilRule.Reset()
	if nilRule.Kind() != "" || nilRule.Report() != (animals.RuleReport{}) ||
		nilRule.Handle(animals.Event{Kind: animals.TriggerFailure}) != (animals.RuleReport{}) {
		t.Error("nil StepRule methods should be safe zero")
	}
}

func TestPuzzleResetDoesNotUncaptureAnimal(t *testing.T) {
	rule := NewStepRule("puzzle", "gate", "food")
	animal := animals.NewAnimal(animals.Config{
		ID: "deer_1", Location: "sector",
		Behaviour: animals.BehaviourSkittish,
		Use:       animals.UseMount,
		Rule:      rule,
	})
	animal.ApplyTamingEvent(animals.Event{AnimalID: "deer_1", Kind: animals.TriggerStep, Step: "gate"})
	if animal.CanCapture() {
		t.Fatal("CanCapture after partial progress = true; want false")
	}
	// Failure clears partial progress but leaves the animal wild.
	animal.ApplyTamingEvent(animals.Event{AnimalID: "deer_1", Kind: animals.TriggerFailure})
	if report := animal.Progress(); report.Progress != 0 || report.Complete {
		t.Fatalf("progress after failure = %+v; want 0 incomplete", report)
	}
	animal.ApplyTamingEvent(animals.Event{AnimalID: "deer_1", Kind: animals.TriggerStep, Step: "gate"})
	animal.ApplyTamingEvent(animals.Event{AnimalID: "deer_1", Kind: animals.TriggerStep, Step: "food"})
	if !animal.CanCapture() {
		t.Fatal("CanCapture after full puzzle = false; want true")
	}
	if !animal.Capture() {
		t.Fatal("Capture after full puzzle = false")
	}
	// A later reset clears puzzle progress, never the captured lifecycle.
	rule.Handle(animals.Event{Kind: animals.TriggerReset})
	if rule.Report().Progress != 0 || rule.Report().Complete {
		t.Errorf("rule after reset = %+v; want 0 incomplete", rule.Report())
	}
	if animal.Lifecycle() != animals.LifecycleCaptured {
		t.Errorf("lifecycle after puzzle reset = %q; want captured", animal.Lifecycle())
	}
}
