// Package world owns the game-layer session state and routing between the
// hub, forest, and ark-site isometric phases.
package world

import (
	"github.com/boilerplate/ebiten-template/internal/game/ark"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
)

// Location identifies a named world location backed by a phase.
type Location string

const (
	// LocationHub is the farm hub.
	LocationHub Location = "hub"
	// LocationForest is the forest stub location.
	LocationForest Location = "forest"
	// LocationArkSite is the ark construction site stub location.
	LocationArkSite Location = "ark_site"
)

// Phase IDs backing each world location.
const (
	PhaseHub     = 3
	PhaseForest  = 4
	PhaseArkSite = 5
)

// CompanionKind identifies the active companion slot content.
type CompanionKind string

const (
	// CompanionDog is the default dog companion.
	CompanionDog CompanionKind = "dog"
	// CompanionAnimal is a tamed animal occupying the companion slot.
	CompanionAnimal CompanionKind = "animal"
)

// DogCompanionID is the stable actor ID of the session-spawned dog.
const DogCompanionID = "dog_0"

// CompanionSlot describes which companion accompanies Noah.
type CompanionSlot struct {
	Kind     CompanionKind
	AnimalID string
}

// DefaultCompanionSlot returns the default dog companion slot.
func DefaultCompanionSlot() CompanionSlot {
	return CompanionSlot{Kind: CompanionDog}
}

// Session holds state that survives scene and location swaps.
type Session struct {
	Materials *gameitems.Materials
	Ark       *ark.Progress

	location     Location
	pendingSpawn string
	companion    CompanionSlot
}

// NewSession returns a fresh session at the hub with the default dog, an
// empty materials counter, and a fresh Ark progress tracker.
func NewSession() *Session {
	materials := gameitems.NewMaterials()
	progress := ark.NewProgress(ark.DefaultRequirement())
	progress.SyncLimits(materials)
	return &Session{
		Materials: materials,
		Ark:       progress,
		location:  LocationHub,
		companion: DefaultCompanionSlot(),
	}
}

// ArkProgress returns the session's Ark progress tracker, or nil for a nil
// session.
func (s *Session) ArkProgress() *ark.Progress {
	if s == nil {
		return nil
	}
	return s.Ark
}

// CurrentLocation returns the active location.
func (s *Session) CurrentLocation() Location {
	if s == nil {
		return LocationHub
	}
	return s.location
}

// SetCurrentLocation updates the active location.
func (s *Session) SetCurrentLocation(loc Location) {
	if s == nil {
		return
	}
	s.location = loc
}

// PendingSpawn returns the spawn marker waiting for the next scene start.
func (s *Session) PendingSpawn() string {
	if s == nil {
		return ""
	}
	return s.pendingSpawn
}

// SetPendingSpawn stores the spawn marker for the next scene start.
func (s *Session) SetPendingSpawn(name string) {
	if s == nil {
		return
	}
	s.pendingSpawn = name
}

// TakePendingSpawn returns and clears the pending spawn marker.
func (s *Session) TakePendingSpawn() string {
	if s == nil {
		return ""
	}
	name := s.pendingSpawn
	s.pendingSpawn = ""
	return name
}

// Companion returns the active companion slot.
func (s *Session) Companion() CompanionSlot {
	if s == nil {
		return DefaultCompanionSlot()
	}
	return s.companion
}

// SetCompanion replaces the companion slot. An empty kind restores the default
// dog.
func (s *Session) SetCompanion(slot CompanionSlot) {
	if s == nil {
		return
	}
	if slot.Kind == "" {
		slot = DefaultCompanionSlot()
	}
	s.companion = slot
}

// PhaseIDForLocation maps a location to its phase ID.
func PhaseIDForLocation(loc Location) (int, bool) {
	switch loc {
	case LocationHub:
		return PhaseHub, true
	case LocationForest:
		return PhaseForest, true
	case LocationArkSite:
		return PhaseArkSite, true
	default:
		return 0, false
	}
}

// LocationForPhaseID maps a phase ID back to its location.
func LocationForPhaseID(id int) (Location, bool) {
	switch id {
	case PhaseHub:
		return LocationHub, true
	case PhaseForest:
		return LocationForest, true
	case PhaseArkSite:
		return LocationArkSite, true
	default:
		return "", false
	}
}
