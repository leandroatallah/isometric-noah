// Package puzzles provides reusable puzzle progress and puzzle-backed taming
// rules that plug into the animal taming-rule interface.
package puzzles

// Progress tracks counted puzzle progress with a required total and one-shot
// completion. It has no wall-clock or random state.
type Progress struct {
	current  int
	required int
	complete bool
}

// NewProgress creates progress requiring required steps. Non-positive
// requirements are immediately complete with zero counts.
func NewProgress(required int) *Progress {
	if required < 0 {
		required = 0
	}
	return &Progress{
		required: required,
		complete: required == 0,
	}
}

// Current returns the current progress count.
func (p *Progress) Current() int {
	if p == nil {
		return 0
	}
	return p.current
}

// Required returns the required progress count.
func (p *Progress) Required() int {
	if p == nil {
		return 0
	}
	return p.required
}

// Complete reports whether required progress has been reached.
func (p *Progress) Complete() bool {
	if p == nil {
		return false
	}
	return p.complete
}

// Advance adds delta progress, clamping at the requirement. It ignores
// non-positive deltas and calls after completion. It reports whether the
// progress count changed.
func (p *Progress) Advance(delta int) bool {
	if p == nil || p.complete || p.required <= 0 || delta <= 0 {
		return false
	}
	before := p.current
	p.current += delta
	if p.current >= p.required {
		p.current = p.required
		p.complete = true
	}
	return p.current != before
}

// Reset clears progress. A zero/negative requirement remains complete.
func (p *Progress) Reset() {
	if p == nil {
		return
	}
	p.current = 0
	p.complete = p.required == 0
}
