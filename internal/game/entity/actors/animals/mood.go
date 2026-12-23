package animals

import "strings"

// Mood is the runtime emotional state of a wild animal. It is separate from
// the authored behaviour profile and from the capture lifecycle.
type Mood string

const (
	// MoodDocile is calm and unafraid.
	MoodDocile Mood = "docile"
	// MoodStressed is alert because Noah is close, but can be calmed.
	MoodStressed Mood = "stressed"
	// MoodHostile is spooked and fleeing or charging; it ignores calming.
	MoodHostile Mood = "hostile"
)

// ParseMood normalizes a mood value. Empty and unknown values fall back to
// MoodDocile.
func ParseMood(value string) Mood {
	m := Mood(strings.ToLower(strings.TrimSpace(value)))
	if m.Valid() {
		return m
	}
	return MoodDocile
}

// Valid reports whether the mood is a known value.
func (m Mood) Valid() bool {
	switch m {
	case MoodDocile, MoodStressed, MoodHostile:
		return true
	default:
		return false
	}
}

// Label returns the human-readable status label for the mood.
func (m Mood) Label() string {
	switch m {
	case MoodStressed:
		return "Stressed"
	case MoodHostile:
		return "Hostile"
	case MoodDocile:
		return "Docile"
	default:
		return "Docile"
	}
}
