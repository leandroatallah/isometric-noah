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

// CowMountID is the stable actor ID of the cow mount.
const CowMountID = "cow_0"

// DefaultFoodCount is the starting finite food count for a new session.
const DefaultFoodCount = 99

// ThrowItem identifies the item Noah throws on X.
type ThrowItem string

const (
	// ThrowItemRock is the default throw item.
	ThrowItemRock ThrowItem = "rock"
	// ThrowItemFood is the food throw item used for wolf taming.
	ThrowItemFood ThrowItem = "food"
)

// CompanionSlot describes which companion accompanies Noah.
type CompanionSlot struct {
	Kind     CompanionKind
	AnimalID string
}

// AnimalRecord is the session-persistent capture/activation state for one
// authored animal.
type AnimalRecord struct {
	ID        string
	Location  Location
	Use       animals.UseKind
	Captured  bool
	Active    bool
	Activated bool
	Homed     bool
}

// DefaultCompanionSlot returns the default dog companion slot used once the
// tutorial dog has been activated (or rejoined after delivery).
func DefaultCompanionSlot() CompanionSlot {
	return CompanionSlot{Kind: CompanionDog}
}

// startPosition is an exact world position for the next scene start.
type startPosition struct{ x, y int }

// Session holds state that survives scene and location swaps.
type Session struct {
	Materials *gameitems.Materials
	Ark       *ark.Progress

	location       Location
	pendingSpawn   string
	pendingStart   *startPosition
	companion      CompanionSlot
	animalRecords  map[string]*AnimalRecord
	animalProgress map[string]int
	activeAnimal   string
	talkedNPCs     map[string]bool
	brokenBarriers map[string]bool
	food           int
	throwItem      ThrowItem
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
		talkedNPCs:     make(map[string]bool),
		brokenBarriers: make(map[string]bool),
		food:           DefaultFoodCount,
		throwItem:      ThrowItemRock,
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

// SetPendingStart stores an exact world position (left edge and foot line) for
// the next scene start. It takes priority over the pending spawn marker.
func (s *Session) SetPendingStart(x, y int) {
	if s == nil {
		return
	}
	s.pendingStart = &startPosition{x: x, y: y}
}

// TakePendingStart returns and clears the pending start position.
func (s *Session) TakePendingStart() (x, y int, ok bool) {
	if s == nil || s.pendingStart == nil {
		return 0, 0, false
	}
	start := *s.pendingStart
	s.pendingStart = nil
	return start.x, start.y, true
}

// Reset returns the whole session to its NewSession state. The Materials and
// Ark pointers are kept, because scenes and HUDs hold on to them.
func (s *Session) Reset() {
	if s == nil {
		return
	}
	materials, progress := s.Materials, s.Ark
	*s = *NewSession()
	if materials != nil {
		materials.Reset()
		s.Materials = materials
	}
	if progress != nil {
		progress.Reset()
		s.Ark = progress
	}
	s.Ark.SyncLimits(s.Materials)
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
	record.Activated = true
	s.activeAnimal = id
	if id == DogCompanionID {
		s.companion = DefaultCompanionSlot()
	} else {
		s.companion = CompanionSlot{Kind: CompanionAnimal, AnimalID: id}
	}
	return true
}

// AnimalActivated reports whether the animal has ever been activated.
func (s *Session) AnimalActivated(id string) bool {
	record, ok := s.AnimalRecord(id)
	return ok && record.Activated
}

// AnimalHomed reports whether the animal belongs to the farm roster.
func (s *Session) AnimalHomed(id string) bool {
	record, ok := s.AnimalRecord(id)
	return ok && record.Homed
}

// DogTutorialComplete reports whether the tutorial dog has been captured,
// activated, and homed at the farm.
func (s *Session) DogTutorialComplete() bool {
	record, ok := s.AnimalRecord(DogCompanionID)
	return ok && record.Captured && record.Activated && record.Homed
}

// WildAnimalUnlocked reports whether a wild animal of the species appears at
// the location. Forest animals other than the dog wait for the dog tutorial.
func (s *Session) WildAnimalUnlocked(species animals.SpeciesID, loc Location) bool {
	return species == animals.SpeciesDog || loc != LocationForest || s.DogTutorialComplete()
}

// CowReturnRequiresMount reports whether the cow was captured but has not
// been brought home yet and is not currently being ridden. The forest exit to
// the farm stays locked until Noah mounts the captured cow.
func (s *Session) CowReturnRequiresMount() bool {
	record, ok := s.AnimalRecord(CowMountID)
	return ok && record.Captured && record.Use == animals.UseMount && !record.Active && !record.Homed
}

// ResetAnimalCapture removes one captured animal record and its saved taming
// progress so the animal reverts to wild on the next scene load. If the
// animal was active, the active selection is cleared.
func (s *Session) ResetAnimalCapture(id string) bool {
	if s == nil || id == "" {
		return false
	}
	record, ok := s.animalRecords[id]
	if !ok || record == nil {
		return false
	}
	if s.activeAnimal == id || record.Active ||
		(s.companion.Kind == CompanionAnimal && s.companion.AnimalID == id) {
		s.ClearActiveAnimal()
	}
	delete(s.animalRecords, id)
	delete(s.animalProgress, id)
	return true
}

// ClearActiveAnimal clears every active flag, the active animal ID, and the
// companion slot. It returns the previous active animal ID and whether one was
// active.
func (s *Session) ClearActiveAnimal() (string, bool) {
	if s == nil {
		return "", false
	}
	id := s.activeAnimal
	for _, record := range s.animalRecords {
		if record != nil {
			record.Active = false
		}
	}
	s.activeAnimal = ""
	s.companion = CompanionSlot{}
	return id, id != ""
}

// HomeAtFarm clears the active selection and moves every captured animal to
// the farm hub roster. It returns copies of records that transitioned from
// un-homed to homed, sorted by ID.
func (s *Session) HomeAtFarm() []AnimalRecord {
	if s == nil {
		return nil
	}
	cowReturnedMounted := false
	if record, ok := s.AnimalRecord(CowMountID); ok && record.Captured &&
		record.Use == animals.UseMount && record.Active && !record.Homed {
		cowReturnedMounted = true
	}
	s.ClearActiveAnimal()
	var newlyHomed []AnimalRecord
	for _, record := range s.animalRecords {
		if record == nil || !record.Captured {
			continue
		}
		if record.ID == CowMountID && !record.Homed && !cowReturnedMounted {
			// Returning from the forest on foot resets an unreturned cow
			// capture instead of homing it.
			s.ResetAnimalCapture(record.ID)
			continue
		}
		record.Location = LocationHub
		if record.Homed {
			continue
		}
		record.Homed = true
		newlyHomed = append(newlyHomed, *record)
	}
	sort.Slice(newlyHomed, func(i, j int) bool {
		return newlyHomed[i].ID < newlyHomed[j].ID
	})
	return newlyHomed
}

// HomedAnimals returns defensive, ID-sorted copies of captured animals that
// belong to the farm roster.
func (s *Session) HomedAnimals() []AnimalRecord {
	if s == nil || len(s.animalRecords) == 0 {
		return nil
	}
	records := make([]AnimalRecord, 0, len(s.animalRecords))
	for _, record := range s.animalRecords {
		if record != nil && record.Captured && record.Homed {
			records = append(records, *record)
		}
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].ID < records[j].ID
	})
	return records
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

// MarkNPCTalked records that Noah talked to the NPC. It rejects nil sessions
// and empty IDs without mutating state.
func (s *Session) MarkNPCTalked(id string) bool {
	if s == nil || id == "" {
		return false
	}
	if s.talkedNPCs == nil {
		s.talkedNPCs = make(map[string]bool)
	}
	s.talkedNPCs[id] = true
	return true
}

// NPCTalked reports whether Noah has talked to the NPC in this session.
func (s *Session) NPCTalked(id string) bool {
	if s == nil || id == "" {
		return false
	}
	return s.talkedNPCs[id]
}

// MarkBarrierBroken records that the barrier was broken. It rejects nil
// sessions and empty IDs without mutating state.
func (s *Session) MarkBarrierBroken(id string) bool {
	if s == nil || id == "" {
		return false
	}
	if s.brokenBarriers == nil {
		s.brokenBarriers = make(map[string]bool)
	}
	s.brokenBarriers[id] = true
	return true
}

// BarrierBroken reports whether the barrier was broken in this session.
func (s *Session) BarrierBroken(id string) bool {
	if s == nil || id == "" {
		return false
	}
	return s.brokenBarriers[id]
}

// Food returns the current food count.
func (s *Session) Food() int {
	if s == nil {
		return 0
	}
	return s.food
}

// AddFood adds n food and returns how much was added. Non-positive n is
// ignored.
func (s *Session) AddFood(n int) int {
	if s == nil || n <= 0 {
		return 0
	}
	s.food += n
	return n
}

// UseFood spends one food. It returns false when the count is zero.
func (s *Session) UseFood() bool {
	if s == nil || s.food <= 0 {
		return false
	}
	s.food--
	return true
}

// SelectedThrowItem returns the currently selected throw item. A fresh or nil
// session selects rock.
func (s *Session) SelectedThrowItem() ThrowItem {
	if s == nil || s.throwItem == "" {
		return ThrowItemRock
	}
	return s.throwItem
}

// CycleThrowItem switches between rock and food and returns the new selection.
func (s *Session) CycleThrowItem() ThrowItem {
	if s == nil {
		return ThrowItemRock
	}
	if s.SelectedThrowItem() == ThrowItemFood {
		s.throwItem = ThrowItemRock
	} else {
		s.throwItem = ThrowItemFood
	}
	return s.throwItem
}

// SetSelectedThrowItem selects rock or food. Unknown values are rejected.
func (s *Session) SetSelectedThrowItem(item ThrowItem) bool {
	if s == nil || (item != ThrowItemRock && item != ThrowItemFood) {
		return false
	}
	s.throwItem = item
	return true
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
