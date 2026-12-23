package puzzles

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

func TestStepRuleNextStepAndRestore(t *testing.T) {
	r := NewStepRule("call", "call_1", "call_2", "call_3", "call_1", " ")

	step, ok := r.NextStep()
	if !ok || step != "call_1" {
		t.Fatalf("NextStep = (%q,%v); want call_1,true", step, ok)
	}
	r.Restore(2)
	if got := r.Report(); got.Progress != 2 || got.Required != 3 || got.Complete {
		t.Fatalf("after Restore(2) = %+v; want 2/3 incomplete", got)
	}
	step, ok = r.NextStep()
	if !ok || step != "call_3" {
		t.Fatalf("NextStep after restore = (%q,%v); want call_3,true", step, ok)
	}
	r.Restore(10)
	if got := r.Report(); got.Progress != 3 || !got.Complete {
		t.Fatalf("after clamped Restore(10) = %+v; want 3/3 complete", got)
	}
	if step, ok := r.NextStep(); ok || step != "" {
		t.Errorf("NextStep complete = (%q,%v); want empty,false", step, ok)
	}
	if got := r.Handle(animals.Event{Kind: animals.TriggerStep, Step: "call_3"}); !got.Complete || got.Progress != 3 {
		t.Errorf("Handle step after complete = %+v; want unchanged complete", got)
	}

	r.Reset()
	r.Restore(0)
	r.Restore(-1)
	if got := r.Report(); got.Progress != 0 || got.Complete {
		t.Errorf("after reset/ignored restores = %+v; want 0/3", got)
	}
	if step, ok := r.NextStep(); !ok || step != "call_1" {
		t.Errorf("NextStep after reset = (%q,%v); want call_1,true", step, ok)
	}

	var nilRule *StepRule
	if step, ok := nilRule.NextStep(); ok || step != "" {
		t.Errorf("nil NextStep = (%q,%v); want empty,false", step, ok)
	}
	nilRule.Restore(2)
}
