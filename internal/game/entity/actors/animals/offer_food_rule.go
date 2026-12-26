package animals

// OfferFoodRule completes after a fixed number of accepted food offers.
// TriggerStep with an empty or "food" step counts one offer; a failure or
// reset event clears the progress.
type OfferFoodRule struct {
	required int
	progress int
}

// NewOfferFoodRule returns an offer-food rule that needs steps accepted food
// offers. Non-positive values fall back to one offer.
func NewOfferFoodRule(steps int) *OfferFoodRule {
	if steps <= 0 {
		steps = 1
	}
	return &OfferFoodRule{required: steps}
}

// Kind returns the rule identifier.
func (r *OfferFoodRule) Kind() string {
	if r == nil {
		return ""
	}
	return string(TamingRuleOfferFood)
}

// Report returns the current offer progress.
func (r *OfferFoodRule) Report() RuleReport {
	if r == nil {
		return RuleReport{}
	}
	return RuleReport{
		Progress: r.progress,
		Required: r.required,
		Complete: r.progress >= r.required,
	}
}

// Handle processes one taming event.
func (r *OfferFoodRule) Handle(ev Event) RuleReport {
	if r == nil {
		return RuleReport{}
	}
	switch ev.Kind {
	case TriggerFailure, TriggerReset:
		r.progress = 0
	case TriggerStep:
		if ev.Step == "" || ev.Step == "food" {
			if r.progress < r.required {
				r.progress++
			}
		}
	}
	return r.Report()
}

// Restore sets the saved offer progress, clamped to the required count.
func (r *OfferFoodRule) Restore(progress int) {
	if r != nil {
		r.progress = min(max(progress, 0), r.required)
	}
}

// Reset clears the offer progress.
func (r *OfferFoodRule) Reset() {
	if r != nil {
		r.progress = 0
	}
}
