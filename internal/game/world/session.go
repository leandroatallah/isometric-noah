// Package world owns the game-layer session state and routing between the
// hub, forest, and ark-site isometric phases.
package world

import (
	"sort"

	"github.com/boilerplate/ebiten-template/internal/game/ark"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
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
	// CompanionNone means no companion is currently active.
	CompanionNone CompanionKind = ""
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

// AnimalRecord is the session-persistent capture/activation state for one
// authored animal.
type AnimalRecord struct {
	ID       string
	Location Location
	Use      animals.UseKind
	Captured bool
	Active   bool
}

// DefaultCompanionSlot returns the default dog companion slot used once the
// tutorial dog has been activated (or rejoined after delivery).
func DefaultCompanionSlot() CompanionSlot {
	return CompanionSlot{Kind: CompanionDog}
}

// Session holds state that survives scene and location swaps.
type Session struct {
	Materials *gameitems.Materials
	Ark       *ark.Progress

	location       Location
	pendingSpawn   string
	companion      CompanionSlot
	animalRecords  map[string]*AnimalRecord
	animalProgress map[string]int
	activeAnimal   string
}

// NewSession returns a fresh session at the hub with no active companion, no
// captured animals, an empty materials counter, and a fresh Ark progress
// tracker.
func NewSession() *Session {
	materials := gameitems.NewMaterials()
	progress := ark.NewProgress(ark.DefaultRequirement())
	progress.SyncLimits(materials)
	return &Session{
		Materials:      materials,
		Ark:            progress,
		location:       LocationHub,
		companion:      CompanionSlot{},
		animalRecords:  make(map[string]*AnimalRecord),
		animalProgress: make(map[string]int),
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

// Companion returns the active companion slot. A fresh session has no active
// companion.
func (s *Session) Companion() CompanionSlot {
	if s == nil {
		return CompanionSlot{}
	}
	return s.companion
}

// SetCompanion replaces the companion slot. An empty kind clears the slot so
// no companion is active.
func (s *Session) SetCompanion(slot CompanionSlot) {
	if s == nil {
		return
	}
	if slot.Kind == CompanionNone {
		slot = CompanionSlot{}
	}
	s.companion = slot
}

// AnimalCaptured reports whether the session has captured the animal.
func (s *Session) AnimalCaptured(id string) bool {
	record, ok := s.AnimalRecord(id)
	return ok && record.Captured
}

// AnimalActive reports whether the animal is the session's active animal.
func (s *Session) AnimalActive(id string) bool {
	record, ok := s.AnimalRecord(id)
	return ok && record.Active
}

// AnimalRecord returns a copy of the captured animal record.
func (s *Session) AnimalRecord(id string) (AnimalRecord, bool) {
	if s == nil || id == "" {
		return AnimalRecord{}, false
	}
	record, ok := s.animalRecords[id]
	if !ok || record == nil {
		return AnimalRecord{}, false
	}
	return *record, true
}

// CaptureAnimal persists a capture record for an animal at the current
// location. Empty IDs, invalid use kinds, wrong locations, and duplicates are
// rejected without mutating session state.
func (s *Session) CaptureAnimal(id string, use animals.UseKind, location string) bool {
	if s == nil || id == "" || !use.Valid() {
		return false
	}
	if Location(location) != s.location {
		return false
	}
	if s.animalRecords == nil {
		s.animalRecords = make(map[string]*AnimalRecord)
	}
	if _, exists := s.animalRecords[id]; exists {
		return false
	}
	s.animalRecords[id] = &AnimalRecord{
		ID:       id,
		Location: Location(location),
		Use:      use,
		Captured: true,
	}
	delete(s.animalProgress, id)
	return true
}

// AnimalProgress returns the saved taming rule progress for the animal, or 0.
func (s *Session) AnimalProgress(id string) int {
	if s == nil || id == "" {
		return 0
	}
	return s.animalProgress[id]
}

// SetAnimalProgress saves the taming rule progress for the animal. It rejects
// nil sessions, empty IDs, and negative values without mutating state.
func (s *Session) SetAnimalProgress(id string, progress int) bool {
	if s == nil || id == "" || progress < 0 {
		return false
	}
	if s.animalProgress == nil {
		s.animalProgress = make(map[string]int)
	}
	s.animalProgress[id] = progress
	return true
}

// ClearAnimalProgress removes the saved taming progress for the animal.
func (s *Session) ClearAnimalProgress(id string) {
	if s == nil || id == "" {
		return
	}
	delete(s.animalProgress, id)
}

// ActivateAnimal activates a captured usable animal at the current location.
// Previous active animals are deactivated and the companion slot points at the
// newly active animal.
func (s *Session) ActivateAnimal(id, location string) bool {
	if s == nil || id == "" {
		return false
	}
	record, ok := s.animalRecords[id]
	if !ok || record == nil || !record.Captured || !record.Use.Usable() {
		return false
	}
	if Location(location) != s.location || record.Location != s.location {
		return false
	}
	if record.Active {
		return false
	}
	for _, other := range s.animalRecords {
		if other != nil {
			other.Active = false
		}
	}
	record.Active = true
	s.activeAnimal = id
	if id == DogCompanionID {
		s.companion = DefaultCompanionSlot()
	} else {
		s.companion = CompanionSlot{Kind: CompanionAnimal, AnimalID: id}
	}
	return true
}

// TransferActiveAnimalsToFarm moves every active animal record to the farm
// hub. It returns how many records changed location.
func (s *Session) TransferActiveAnimalsToFarm() int {
	if s == nil {
		return 0
	}
	moved := 0
	for _, record := range s.animalRecords {
		if record == nil || !record.Active || record.Location == LocationHub {
			continue
		}
		record.Location = LocationHub
		moved++
	}
	return moved
}

// ActiveAnimalID returns the active animal ID, or "" when none is active.
func (s *Session) ActiveAnimalID() string {
	if s == nil {
		return ""
	}
	return s.activeAnimal
}

// CapturedAnimals returns a defensive, ID-sorted copy of all captured animal
// records.
func (s *Session) CapturedAnimals() []AnimalRecord {
	if s == nil || len(s.animalRecords) == 0 {
		return nil
	}
	records := make([]AnimalRecord, 0, len(s.animalRecords))
	for _, record := range s.animalRecords {
		if record != nil {
			records = append(records, *record)
		}
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].ID < records[j].ID
	})
	return records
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
