package animals

import "testing"

func TestOfferFoodRuleStepsFailureAndReset(t *testing.T) {
	r := NewOfferFoodRule(3)
	if r.Kind() != string(TamingRuleOfferFood) {
		t.Errorf("Kind = %q; want %q", r.Kind(), TamingRuleOfferFood)
	}
	if rep := r.Report(); rep.Progress != 0 || rep.Required != 3 || rep.Complete {
		t.Errorf("fresh report = %+v; want 0/3 incomplete", rep)
	}
	for i := 1; i <= 3; i++ {
		rep := r.Handle(Event{Kind: TriggerStep, Step: "food"})
		if rep.Progress != i || rep.Complete != (i == 3) {
			t.Errorf("step %d report = %+v", i, rep)
		}
	}
	if rep := r.Handle(Event{Kind: TriggerStep, Step: "other"}); rep.Progress != 3 {
		t.Errorf("non-food step changed progress: %+v", rep)
	}
	r.Handle(Event{Kind: TriggerFailure})
	if rep := r.Report(); rep.Progress != 0 || rep.Complete {
		t.Errorf("after failure report = %+v; want reset", rep)
	}
	r.Handle(Event{Kind: TriggerStep})
	r.Handle(Event{Kind: TriggerReset})
	if rep := r.Report(); rep.Progress != 0 {
		t.Errorf("after reset report = %+v; want zero", rep)
	}

	if got := NewOfferFoodRule(0).Report().Required; got != 1 {
		t.Errorf("non-positive steps Required = %d; want 1", got)
	}
	var nilRule *OfferFoodRule
	if nilRule.Kind() != "" || nilRule.Report() != (RuleReport{}) {
		t.Error("nil OfferFoodRule accessors must be zero")
	}
	nilRule.Reset()
	if rep := nilRule.Handle(Event{Kind: TriggerStep}); rep != (RuleReport{}) {
		t.Errorf("nil Handle = %+v; want zero", rep)
	}
}

func TestSpeciesForAnimalID(t *testing.T) {
	tests := []struct {
		id   string
		want SpeciesID
		ok   bool
	}{
		{"horse_0", SpeciesHorse, true},
		{"goat_0", SpeciesGoat, true},
		{"wolf_0", SpeciesWolf, true},
		{"cow", SpeciesCow, true},
		{"deer_1", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := SpeciesForAnimalID(tt.id)
		if got != tt.want || ok != tt.ok {
			t.Errorf("SpeciesForAnimalID(%q) = (%q,%v); want (%q,%v)", tt.id, got, ok, tt.want, tt.ok)
		}
	}
}
