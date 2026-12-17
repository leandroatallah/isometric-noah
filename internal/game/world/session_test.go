package world

import "testing"

func TestSessionDefaults(t *testing.T) {
	s := NewSession()
	if s.Materials == nil {
		t.Fatal("Materials = nil; want shared counter")
	}
	if got := s.Materials.Wood(); got != 0 {
		t.Errorf("Wood = %d; want 0", got)
	}
	if got := s.Materials.Stone(); got != 0 {
		t.Errorf("Stone = %d; want 0", got)
	}
	if got := s.CurrentLocation(); got != LocationHub {
		t.Errorf("CurrentLocation = %q; want %q", got, LocationHub)
	}
	if got := s.PendingSpawn(); got != "" {
		t.Errorf("PendingSpawn = %q; want empty", got)
	}
	if got := s.Companion(); got.Kind != CompanionDog {
		t.Errorf("Companion.Kind = %q; want %q", got.Kind, CompanionDog)
	}
}

func TestSessionPersistsStateAcrossMutations(t *testing.T) {
	s := NewSession()

	s.Materials.AddWood(3)
	s.Materials.AddStone(2)
	s.SetCurrentLocation(LocationForest)
	s.SetPendingSpawn("from_hub")
	tamed := CompanionSlot{Kind: CompanionAnimal, AnimalID: "deer_1"}
	s.SetCompanion(tamed)

	if got := s.Materials.Wood(); got != 3 {
		t.Errorf("Wood = %d; want 3", got)
	}
	if got := s.Materials.Stone(); got != 2 {
		t.Errorf("Stone = %d; want 2", got)
	}
	if got := s.CurrentLocation(); got != LocationForest {
		t.Errorf("CurrentLocation = %q; want %q", got, LocationForest)
	}
	if got := s.PendingSpawn(); got != "from_hub" {
		t.Errorf("PendingSpawn = %q; want from_hub", got)
	}
	if got := s.TakePendingSpawn(); got != "from_hub" {
		t.Errorf("TakePendingSpawn = %q; want from_hub", got)
	}
	if got := s.PendingSpawn(); got != "" {
		t.Errorf("PendingSpawn after take = %q; want empty", got)
	}
	if got := s.Companion(); got != tamed {
		t.Errorf("Companion = %+v; want %+v", got, tamed)
	}

	// An empty companion kind restores the default dog slot.
	s.SetCompanion(CompanionSlot{})
	if got := s.Companion(); got.Kind != CompanionDog {
		t.Errorf("Companion after empty set = %+v; want default dog", got)
	}
}

func TestPhaseLocationMappings(t *testing.T) {
	locations := []struct {
		loc   Location
		phase int
	}{
		{LocationHub, PhaseHub},
		{LocationForest, PhaseForest},
		{LocationArkSite, PhaseArkSite},
	}
	for _, tc := range locations {
		gotPhase, ok := PhaseIDForLocation(tc.loc)
		if !ok || gotPhase != tc.phase {
			t.Errorf("PhaseIDForLocation(%q) = (%d,%v); want (%d,true)", tc.loc, gotPhase, ok, tc.phase)
		}
		gotLoc, ok := LocationForPhaseID(tc.phase)
		if !ok || gotLoc != tc.loc {
			t.Errorf("LocationForPhaseID(%d) = (%q,%v); want (%q,true)", tc.phase, gotLoc, ok, tc.loc)
		}
	}

	if _, ok := PhaseIDForLocation(Location("unknown")); ok {
		t.Error("PhaseIDForLocation(unknown) ok = true; want false")
	}
	if _, ok := LocationForPhaseID(99); ok {
		t.Error("LocationForPhaseID(99) ok = true; want false")
	}
}
