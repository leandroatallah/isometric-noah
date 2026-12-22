package puzzles

import (
	"strings"

	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

const defaultStepRuleKind = "steps"

// StepRule is a reusable puzzle-backed taming rule. Each configured step can
// advance progress once; failure and reset clear progress.
type StepRule struct {
	kind       string
	configured map[string]bool
	seen       map[string]bool
	progress   *Progress
}

// NewStepRule creates a step rule. Empty/whitespace steps and duplicates are
// ignored. An empty kind defaults to "steps".
func NewStepRule(kind string, steps ...string) *StepRule {
	kind = strings.TrimSpace(kind)
	if kind == "" {
		kind = defaultStepRuleKind
	}
	configured := make(map[string]bool, len(steps))
	for _, raw := range steps {
		step := strings.TrimSpace(raw)
		if step == "" || configured[step] {
			continue
		}
		configured[step] = true
	}
	return &StepRule{
		kind:       kind,
		configured: configured,
		seen:       make(map[string]bool, len(configured)),
		progress:   NewProgress(len(configured)),
	}
}

// Kind returns the rule identifier.
func (r *StepRule) Kind() string {
	if r == nil {
		return ""
	}
	return r.kind
}

// Report returns the current progress report.
func (r *StepRule) Report() animals.RuleReport {
	if r == nil || r.progress == nil {
		return animals.RuleReport{}
	}
	return animals.RuleReport{
		Progress: r.progress.Current(),
		Required: r.progress.Required(),
		Complete: r.progress.Complete(),
	}
}

// Handle applies a taming trigger event. Failure or reset clears all progress
// and reports Reset=true. Step events advance once per configured unseen step
// while incomplete; unknown/duplicate steps and post-completion steps are
// no-ops.
func (r *StepRule) Handle(ev animals.Event) animals.RuleReport {
	if r == nil || r.progress == nil {
		return animals.RuleReport{}
	}
	switch ev.Kind {
	case animals.TriggerFailure, animals.TriggerReset:
		r.Reset()
		report := r.Report()
		report.Reset = true
		return report
	case animals.TriggerStep:
		if r.progress.Complete() {
			return r.Report()
		}
		step := strings.TrimSpace(ev.Step)
		if step == "" || !r.configured[step] || r.seen[step] {
			return r.Report()
		}
		r.seen[step] = true
		r.progress.Advance(1)
	}
	return r.Report()
}

// Reset clears seen steps and progress.
func (r *StepRule) Reset() {
	if r == nil {
		return
	}
	for step := range r.seen {
		delete(r.seen, step)
	}
	if r.progress != nil {
		r.progress.Reset()
	}
}
