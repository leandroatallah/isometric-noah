// Package world owns the game-layer session that spans location scenes:
// persistent materials, the current location, the pending spawn marker, and
// the active companion slot. Engine and kit packages never import this package;
// the session is attached to the shared AppContext through its generic
// WorldState field.
package world

import (
	"fmt"
	"sync"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
)

// Location identifies a playable isometric location.
type Location string

const (
	// LocationHub is the Kenney Isometric Farm hub and sandbox.
	LocationHub Location = "hub"
	// LocationForest is the forest stub location.
	LocationForest Location = "forest"
	// LocationArkSite is the Ark construction-site stub location.
	LocationArkSite Location = "ark_site"

	// Hub, Forest and ArkSite are short aliases for the location constants.
	Hub     = LocationHub
	Forest  = LocationForest
	ArkSite = LocationArkSite
)

// Phase IDs for the isometric locations. The hub keeps the existing farm phase
// ID 3; the two new locations use phases 4 and 5.
const (
	PhaseIDHub         = 3
	PhaseIDForest      = 4
	PhaseIDArkSite     = 5
	DefaultPhaseID     = PhaseIDHub
	HubMapPath         = "assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj"
	ForestMapPath      = "assets/tilemap/forest.tmj"
	ArkSiteMapPath     = "assets/tilemap/ark_site.tmj"
	DefaultSpawn       = ""
	DefaultCompanionID = "dog_0"
)

// Valid reports whether l is a known location.
func (l Location) Valid() bool {
	_, ok := PhaseIDForLocation(l)
	return ok
}

// ParseLocation converts a raw string into a known Location.
func ParseLocation(raw string) (Location, error) {
	loc := Location(raw)
	if !loc.Valid() {
		return "", fmt.Errorf("world: unknown location %q", raw)
	}
	return loc, nil
}

// PhaseIDForLocation returns the phase ID that loads l's tilemap scene.
func PhaseIDForLocation(l Location) (int, bool) {
	switch l {
	case LocationHub:
		return PhaseIDHub, true
	case LocationForest:
		return PhaseIDForest, true
	case LocationArkSite:
		return PhaseIDArkSite, true
	default:
		return 0, false
	}
}

// LocationForPhaseID returns the location associated with an isometric phase.
func LocationForPhaseID(phaseID int) (Location, bool) {
	switch phaseID {
	case PhaseIDHub:
		return LocationHub, true
	case PhaseIDForest:
		return LocationForest, true
	case PhaseIDArkSite:
		return LocationArkSite, true
	default:
		return "", false
	}
}

// CompanionKind identifies which companion occupies the active slot.
// Future tamed animals can add new kinds without changing the session.
type CompanionKind string

const (
	// CompanionDog is the default companion slot kind: Noah's dog.
	CompanionDog CompanionKind = "dog"
)

// CompanionSlot is the session-owned active companion descriptor. It survives
// scene swaps so a future tamed animal can replace the dog in one place.
type CompanionSlot struct {
	Kind CompanionKind
	ID   string
}

// DefaultCompanionSlot returns the dog companion slot used by a new session.
func DefaultCompanionSlot() CompanionSlot {
	return CompanionSlot{Kind: CompanionDog, ID: DefaultCompanionID}
}

// Session is the persistent world state shared by every location scene.
// Materials are shared by reference so resource items in every scene write to
// the same counters; location, pending spawn and companion slot survive scene
// swaps because the session lives on AppContext, not on a scene.
type Session struct {
	mu sync.RWMutex

	materials    *gameitems.Materials
	location     Location
	pendingSpawn string
	companion    CompanionSlot
	startPressed bool
}

// NewSession returns a session starting at the hub with empty materials and
// the dog as the active companion.
func NewSession() *Session {
	return &Session{
		materials: gameitems.NewMaterials(),
		location:  LocationHub,
		companion: DefaultCompanionSlot(),
	}
}

// Materials returns the shared material counter. A zero-value session lazily
// creates its counter, so the pointer remains stable for the session lifetime.
func (s *Session) Materials() *gameitems.Materials {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.materials == nil {
		s.materials = gameitems.NewMaterials()
	}
	return s.materials
}

// CurrentLocation returns the active location. Empty zero-value sessions report
// the hub.
func (s *Session) CurrentLocation() Location {
	if s == nil {
		return LocationHub
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.location == "" {
		return LocationHub
	}
	return s.location
}

// SetCurrentLocation sets the active location if it is known. Unknown
// locations are rejected without changing state.
func (s *Session) SetCurrentLocation(loc Location) error {
	if s == nil {
		return fmt.Errorf("world: nil session")
	}
	if !loc.Valid() {
		return fmt.Errorf("world: unknown location %q", loc)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.location = loc
	return nil
}

// PendingSpawn returns the spawn marker requested for the next scene start.
func (s *Session) PendingSpawn() string {
	if s == nil {
		return DefaultSpawn
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pendingSpawn
}

// SetPendingSpawn records the spawn marker for the next scene start. An empty
// name means the target map's PlayerStart fallback is used.
func (s *Session) SetPendingSpawn(name string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pendingSpawn = name
}

// ConsumePendingSpawn returns the pending spawn marker and clears it. Clearing
// it prevents a stale marker from respawning a later re-entry at old
// coordinates.
func (s *Session) ConsumePendingSpawn() string {
	if s == nil {
		return DefaultSpawn
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.pendingSpawn
	s.pendingSpawn = ""
	return name
}

// BeginTravel validates the destination and records the pending location and
// spawn. Validation errors leave the session untouched.
func (s *Session) BeginTravel(target Location, spawnName string) error {
	if s == nil {
		return fmt.Errorf("world: nil session")
	}
	if _, ok := PhaseIDForLocation(target); !ok {
		return fmt.Errorf("world: unknown location %q", target)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.location = target
	s.pendingSpawn = spawnName
	return nil
}

// RequestTravel is an alias for BeginTravel.
func (s *Session) RequestTravel(target Location, spawnName string) error {
	return s.BeginTravel(target, spawnName)
}

// JumpToLocation moves the session directly to a known location without a
// pending spawn marker (used by debug phase jumps).
func (s *Session) JumpToLocation(target Location) error {
	return s.BeginTravel(target, DefaultSpawn)
}

// ActiveCompanion returns the active companion slot. A zero-value slot defaults
// to the dog so sessions created without NewSession still behave correctly.
func (s *Session) ActiveCompanion() CompanionSlot {
	if s == nil {
		return DefaultCompanionSlot()
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.companion.Kind == "" {
		return DefaultCompanionSlot()
	}
	slot := s.companion
	if slot.ID == "" && slot.Kind == CompanionDog {
		slot.ID = DefaultCompanionID
	}
	return slot
}

// ActiveCompanionSlot is an alias for ActiveCompanion.
func (s *Session) ActiveCompanionSlot() CompanionSlot {
	return s.ActiveCompanion()
}

// SetActiveCompanion replaces the active companion slot. An empty kind restores
// the default dog slot.
func (s *Session) SetActiveCompanion(slot CompanionSlot) {
	if s == nil {
		return
	}
	if slot.Kind == "" {
		slot = DefaultCompanionSlot()
	}
	if slot.ID == "" && slot.Kind == CompanionDog {
		slot.ID = DefaultCompanionID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.companion = slot
}

// MarkInteractionConsumed records that the current interact press was consumed
// by a scene transition. The next scene starts with the interact key latched so
// holding E through the fade never retriggers the destination exit.
func (s *Session) MarkInteractionConsumed() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.startPressed = true
}

// ConsumeStartInteractionHeld returns and clears the cross-scene interaction
// latch.
func (s *Session) ConsumeStartInteractionHeld() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pressed := s.startPressed
	s.startPressed = false
	return pressed
}

// SessionFromContext returns the world session attached to ctx, if any.
func SessionFromContext(ctx *app.AppContext) (*Session, bool) {
	if ctx == nil {
		return nil, false
	}
	session, ok := ctx.WorldState.(*Session)
	return session, ok && session != nil
}

// AttachSession attaches session to ctx so every location scene shares it. A
// nil session detaches the current one.
func AttachSession(ctx *app.AppContext, session *Session) {
	if ctx == nil {
		return
	}
	ctx.WorldState = session
}

// EnsureSession returns the world session attached to ctx, creating and
// attaching one if necessary. This is the only bridge between the engine's
// generic AppContext.WorldState slot and the game-layer Session.
func EnsureSession(ctx *app.AppContext) *Session {
	if ctx == nil {
		return NewSession()
	}
	if session, ok := SessionFromContext(ctx); ok {
		return session
	}
	session := NewSession()
	AttachSession(ctx, session)
	return session
}
