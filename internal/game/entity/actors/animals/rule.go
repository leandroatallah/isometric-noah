package animals

// TriggerKind identifies a taming mechanic event.
type TriggerKind string

const (
	// TriggerStep reports puzzle/mechanic progress.
	TriggerStep TriggerKind = "step"
	// TriggerFailure fails the current taming attempt.
	TriggerFailure TriggerKind = "failure"
	// TriggerReset resets taming progress.
	TriggerReset TriggerKind = "reset"
)

// Event is the generic input a mechanic sends into a taming rule. AnimalID
// scopes the event to one animal; an empty AnimalID means the animal already
// targeted by the caller.
type Event struct {
	AnimalID string
	Kind     TriggerKind
	Step     string
}

// RuleReport describes taming progress after a rule update.
type RuleReport struct {
	Progress int
	Required int
	Complete bool
	Reset    bool
}

// TamingRule is the replaceable event-driven taming contract. Concrete rules
// (automatic, step/puzzle, area, food, etc.) implement it without changing
// Animal behaviour or lifecycle code.
type TamingRule interface {
	Kind() string
	Report() RuleReport
	Handle(Event) RuleReport
	Reset()
}

// AutomaticRule completes immediately with no puzzle steps.
type AutomaticRule struct{}

// NewAutomaticRule returns an automatic taming rule.
func NewAutomaticRule() *AutomaticRule {
	return &AutomaticRule{}
}

// Kind returns the rule identifier.
func (r *AutomaticRule) Kind() string {
	return "automatic"
}

// Report always reports completed automatic taming.
func (r *AutomaticRule) Report() RuleReport {
	return RuleReport{Progress: 1, Required: 1, Complete: true}
}

// Handle ignores mechanic events and keeps the rule complete.
func (r *AutomaticRule) Handle(Event) RuleReport {
	return r.Report()
}

// Reset is a no-op because automatic taming has no puzzle progress.
func (r *AutomaticRule) Reset() {}
