// Package animals provides reusable animal behaviour, capture lifecycle,
// taming-rule wiring, interaction, and world-anchored status feedback.
package animals

import "strings"

// Behaviour controls how an animal reacts in the world. It is independent from
// the capture lifecycle and use kind.
type Behaviour string

const (
	// BehaviourDocile is calm and approaches without fleeing.
	BehaviourDocile Behaviour = "docile"
	// BehaviourSkittish avoids or tests the player before trusting them.
	BehaviourSkittish Behaviour = "skittish"
	// BehaviourHostile reacts aggressively.
	BehaviourHostile Behaviour = "hostile"
)

// ParseBehaviour normalizes a content-authored behaviour value. Empty and
// unknown values fall back to BehaviourDocile.
func ParseBehaviour(value string) Behaviour {
	b := Behaviour(strings.ToLower(strings.TrimSpace(value)))
	if b.Valid() {
		return b
	}
	return BehaviourDocile
}

// Valid reports whether the behaviour is a known behaviour value.
func (b Behaviour) Valid() bool {
	switch b {
	case BehaviourDocile, BehaviourSkittish, BehaviourHostile:
		return true
	default:
		return false
	}
}

// Label returns the human-readable status label for the behaviour.
func (b Behaviour) Label() string {
	switch b {
	case BehaviourSkittish:
		return "Skittish"
	case BehaviourHostile:
		return "Hostile"
	case BehaviourDocile:
		return "Docile"
	default:
		return "Docile"
	}
}

// Lifecycle tracks whether an animal is wild or has been captured.
type Lifecycle string

const (
	// LifecycleWild is an uncaptured animal.
	LifecycleWild Lifecycle = "wild"
	// LifecycleCaptured is a captured animal, regardless of behaviour.
	LifecycleCaptured Lifecycle = "captured"
)

// UseKind describes how a captured animal may be used. It is independent from
// capture and behaviour; captured animals with UseNone stay capture-only.
type UseKind string

const (
	// UseNone marks a capture-only animal with no companion/mount activation.
	UseNone UseKind = "none"
	// UseCompanion marks an animal that can be activated as a companion.
	UseCompanion UseKind = "companion"
	// UseMount marks an animal that can be activated as a mount.
	UseMount UseKind = "mount"
)

// ParseUseKind normalizes a content-authored use value. Empty and unknown
// values fall back to UseNone.
func ParseUseKind(value string) UseKind {
	u := UseKind(strings.ToLower(strings.TrimSpace(value)))
	if u.Valid() {
		return u
	}
	return UseNone
}

// Valid reports whether the use kind is a known value.
func (u UseKind) Valid() bool {
	switch u {
	case UseNone, UseCompanion, UseMount:
		return true
	default:
		return false
	}
}

// Usable reports whether the animal exposes a companion or mount activation.
func (u UseKind) Usable() bool {
	return u == UseCompanion || u == UseMount
}
