package world

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
)

func TestNewSessionDefaults(t *testing.T) {
	s := NewSession()
	if s == nil {
		t.Fatal("NewSession returned nil")
	}
	if got := s.CurrentLocation(); got != LocationHub {
		t.Errorf("CurrentLocation() = %q; want %q", got, LocationHub)
	}
	if got := s.PendingSpawn(); got != "" {
		t.Errorf("PendingSpawn() = %q; want empty", got)
	}
	if got := s.ActiveCompanion(); got.Kind != CompanionDog || got.ID != DefaultCompanionID {
		t.Errorf("ActiveCompanion() = %+v; want dog %q", got, DefaultCompanionID)
	}
	firstMaterials := s.Materials()
	if firstMaterials == nil {
		t.Fatal("Materials() = nil")
	}
	if s.Materials() != firstMaterials {
		t.Error("Materials() pointer must stay stable for the session")
	}
}

func TestZeroValueSessionIsUsable(t *testing.T) {
	var s Session
	if got := s.CurrentLocation(); got != LocationHub {
		t.Errorf("zero session location = %q; want hub", got)
	}
	if got := s.ActiveCompanion(); got.Kind != CompanionDog || got.ID != DefaultCompanionID {
		t.Errorf("zero session companion = %+v; want default dog", got)
	}
	s.Materials().AddWood(2)
	s.Materials().AddStone(1)
	if got := s.Materials().Wood(); got != 2 {
		t.Errorf("Wood() = %d; want 2", got)
	}
	if got := s.Materials().Stone(); got != 1 {
		t.Errorf("Stone() = %d; want 1", got)
	}
}

func TestNilSessionMethodsAreSafe(t *testing.T) {
	var s *Session
	if s.Materials() != nil {
		t.Error("nil session Materials() must be nil")
	}
	if got := s.CurrentLocation(); got != LocationHub {
		t.Errorf("nil session location = %q; want hub", got)
	}
	if err := s.SetCurrentLocation(LocationForest); err == nil {
		t.Error("nil session SetCurrentLocation must fail")
	}
	if got := s.PendingSpawn(); got != "" {
		t.Errorf("nil session PendingSpawn() = %q", got)
	}
	s.SetPendingSpawn("x")
	if got := s.ConsumePendingSpawn(); got != "" {
		t.Errorf("nil session ConsumePendingSpawn() = %q", got)
	}
	if err := s.BeginTravel(LocationForest, "spawn"); err == nil {
		t.Error("nil session BeginTravel must fail")
	}
	if err := s.JumpToLocation(LocationForest); err == nil {
		t.Error("nil session JumpToLocation must fail")
	}
	if got := s.ActiveCompanion(); got.Kind != CompanionDog {
		t.Errorf("nil session companion = %+v; want dog", got)
	}
	s.SetActiveCompanion(CompanionSlot{Kind: CompanionDog})
	s.MarkInteractionConsumed()
	if s.ConsumeStartInteractionHeld() {
		t.Error("nil session interaction latch must be false")
	}
}

func TestSessionLocationValidationAndRoundTrip(t *testing.T) {
	s := NewSession()
	if err := s.SetCurrentLocation(LocationForest); err != nil {
		t.Fatalf("SetCurrentLocation(forest): %v", err)
	}
	if got := s.CurrentLocation(); got != LocationForest {
		t.Errorf("CurrentLocation() = %q; want forest", got)
	}
	if err := s.SetCurrentLocation("bogus"); err == nil {
		t.Fatal("SetCurrentLocation(bogus) must fail")
	}
	if got := s.CurrentLocation(); got != LocationForest {
		t.Errorf("rejected location changed state to %q", got)
	}

	loc, err := ParseLocation("ark_site")
	if err != nil || loc != LocationArkSite {
		t.Fatalf("ParseLocation(ark_site) = %q, %v", loc, err)
	}
	if _, err := ParseLocation("moon"); err == nil {
		t.Error("ParseLocation(moon) must fail")
	}
}

func TestLocationPhaseMappingsCoverLocations(t *testing.T) {
	cases := []struct {
		loc   Location
		phase int
	}{
		{LocationHub, PhaseIDHub},
		{LocationForest, PhaseIDForest},
		{LocationArkSite, PhaseIDArkSite},
	}
	for _, tc := range cases {
		got, ok := PhaseIDForLocation(tc.loc)
		if !ok || got != tc.phase {
			t.Errorf("PhaseIDForLocation(%q) = %d,%v; want %d,true", tc.loc, got, ok, tc.phase)
		}
		back, ok := LocationForPhaseID(tc.phase)
		if !ok || back != tc.loc {
			t.Errorf("LocationForPhaseID(%d) = %q,%v; want %q,true", tc.phase, back, ok, tc.loc)
		}
		if !tc.loc.Valid() {
			t.Errorf("%q.Valid() = false", tc.loc)
		}
	}
	if _, ok := PhaseIDForLocation("bogus"); ok {
		t.Error("PhaseIDForLocation(bogus) must be false")
	}
	if _, ok := LocationForPhaseID(999); ok {
		t.Error("LocationForPhaseID(999) must be false")
	}
	if Location("bogus").Valid() {
		t.Error("bogus.Valid() must be false")
	}
}

func TestSessionPendingSpawnConsumesOnce(t *testing.T) {
	s := NewSession()
	if got := s.ConsumePendingSpawn(); got != "" {
		t.Errorf("initial ConsumePendingSpawn() = %q", got)
	}
	s.SetPendingSpawn("from_forest")
	if got := s.PendingSpawn(); got != "from_forest" {
		t.Errorf("PendingSpawn() = %q; want from_forest", got)
	}
	if got := s.ConsumePendingSpawn(); got != "from_forest" {
		t.Errorf("ConsumePendingSpawn() = %q; want from_forest", got)
	}
	if got := s.PendingSpawn(); got != "" {
		t.Errorf("PendingSpawn after consume = %q; want empty", got)
	}
}

func TestSessionBeginTravelAndAliases(t *testing.T) {
	s := NewSession()
	// Invalid travel leaves location and pending spawn unchanged.
	s.SetPendingSpawn("keep_me")
	if err := s.BeginTravel("bogus", "next"); err == nil {
		t.Fatal("BeginTravel(bogus) must fail")
	}
	if got := s.CurrentLocation(); got != LocationHub {
		t.Errorf("rejected travel changed location to %q", got)
	}
	if got := s.PendingSpawn(); got != "keep_me" {
		t.Errorf("rejected travel changed pending spawn to %q", got)
	}

	if err := s.RequestTravel(LocationForest, "from_hub"); err != nil {
		t.Fatalf("RequestTravel(forest): %v", err)
	}
	if got := s.CurrentLocation(); got != LocationForest {
		t.Errorf("CurrentLocation() = %q; want forest", got)
	}
	if got := s.PendingSpawn(); got != "from_hub" {
		t.Errorf("PendingSpawn() = %q; want from_hub", got)
	}

	if err := s.JumpToLocation(LocationArkSite); err != nil {
		t.Fatalf("JumpToLocation(ark_site): %v", err)
	}
	if got := s.CurrentLocation(); got != LocationArkSite {
		t.Errorf("CurrentLocation() = %q; want ark_site", got)
	}
	if got := s.PendingSpawn(); got != "" {
		t.Errorf("JumpToLocation left pending spawn %q; want empty", got)
	}
}

func TestSessionCompanionSlotReplacementAndDefault(t *testing.T) {
	s := NewSession()
	s.SetActiveCompanion(CompanionSlot{Kind: "tamed_animal", ID: "lion_0"})
	got := s.ActiveCompanion()
	if got.Kind != "tamed_animal" || got.ID != "lion_0" {
		t.Errorf("ActiveCompanion() = %+v; want tamed_animal/lion_0", got)
	}
	if alias := s.ActiveCompanionSlot(); alias != got {
		t.Errorf("ActiveCompanionSlot() = %+v; want %+v", alias, got)
	}
	// Empty kind restores the default dog slot; dog with empty ID gets the
	// canonical id.
	s.SetActiveCompanion(CompanionSlot{Kind: CompanionDog})
	if got := s.ActiveCompanion(); got.ID != DefaultCompanionID {
		t.Errorf("dog slot ID = %q; want %q", got.ID, DefaultCompanionID)
	}
	s.SetActiveCompanion(CompanionSlot{Kind: ""})
	if got := s.ActiveCompanion(); got != DefaultCompanionSlot() {
		t.Errorf("empty slot = %+v; want default %+v", got, DefaultCompanionSlot())
	}
}

func TestSessionInteractionLatch(t *testing.T) {
	s := NewSession()
	if s.ConsumeStartInteractionHeld() {
		t.Fatal("fresh session latch must be false")
	}
	s.MarkInteractionConsumed()
	if !s.ConsumeStartInteractionHeld() {
		t.Fatal("marked latch must be true")
	}
	if s.ConsumeStartInteractionHeld() {
		t.Fatal("latch must clear after consume")
	}
}

func TestSessionSharedMaterialsPersist(t *testing.T) {
	s := NewSession()
	m := s.Materials()
	m.AddWood(4)
	m.AddStone(2)
	if s.Materials() != m {
		t.Fatal("session replaced materials pointer")
	}
	if m.Wood() != 4 || m.Stone() != 2 {
		t.Errorf("materials = wood %d stone %d; want 4/2", m.Wood(), m.Stone())
	}
}

func TestSessionContextAttachAndEnsure(t *testing.T) {
	if got := EnsureSession(nil); got == nil || got.CurrentLocation() != LocationHub {
		t.Fatalf("EnsureSession(nil) = %+v", got)
	}
	ctx := &app.AppContext{}
	if session, ok := SessionFromContext(ctx); ok || session != nil {
		t.Fatalf("empty context session = %v,%v; want nil,false", session, ok)
	}
	if session, ok := SessionFromContext(nil); ok || session != nil {
		t.Fatalf("nil context session = %v,%v; want nil,false", session, ok)
	}
	first := EnsureSession(ctx)
	if first == nil {
		t.Fatal("EnsureSession returned nil")
	}
	if second := EnsureSession(ctx); second != first {
		t.Error("EnsureSession must return the attached session")
	}
	if got, ok := SessionFromContext(ctx); !ok || got != first {
		t.Errorf("SessionFromContext = %v,%v; want attached session", got, ok)
	}
	AttachSession(ctx, nil)
	if got, ok := SessionFromContext(ctx); ok || got != nil {
		t.Errorf("detached context still has session %v,%v", got, ok)
	}
	AttachSession(nil, first)
	// Typed nil pointer in WorldState must be treated as absent.
	ctx.WorldState = (*Session)(nil)
	if got, ok := SessionFromContext(ctx); ok || got != nil {
		t.Errorf("typed nil session = %v,%v; want nil,false", got, ok)
	}
}
