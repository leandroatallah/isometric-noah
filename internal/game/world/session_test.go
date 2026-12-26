package world

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/game/ark"
)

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
	if got := s.Companion(); got.Kind != CompanionNone || got.AnimalID != "" {
		t.Errorf("Companion = %+v; want no active companion", got)
	}
	progress := s.ArkProgress()
	if progress == nil {
		t.Fatal("ArkProgress = nil; want default progress")
	}
	if progress != s.Ark {
		t.Error("ArkProgress does not return Session.Ark")
	}
	if got := progress.Requirement(); got != (ark.DefaultRequirement()) {
		t.Errorf("Ark requirement = %+v; want default %+v", got, ark.DefaultRequirement())
	}
	if got := progress.Deposited(); got != (ark.MaterialCost{}) || progress.Complete() {
		t.Errorf("Ark deposited = %+v complete=%v; want zero false", got, progress.Complete())
	}
	woodLimit, woodLimited := s.Materials.WoodLimit()
	stoneLimit, stoneLimited := s.Materials.StoneLimit()
	if !woodLimited || woodLimit != ark.DefaultWoodRequired {
		t.Errorf("wood limit = (%d,%v); want (%d,true)", woodLimit, woodLimited, ark.DefaultWoodRequired)
	}
	if !stoneLimited || stoneLimit != ark.DefaultStoneRequired {
		t.Errorf("stone limit = (%d,%v); want (%d,true)", stoneLimit, stoneLimited, ark.DefaultStoneRequired)
	}

	var nilSession *Session
	if nilSession.ArkProgress() != nil {
		t.Error("nil Session.ArkProgress() != nil")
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

	// An empty companion kind clears the active companion slot.
	s.SetCompanion(CompanionSlot{})
	if got := s.Companion(); got.Kind != CompanionNone || got.AnimalID != "" {
		t.Errorf("Companion after empty set = %+v; want no active companion", got)
	}
}

func TestPhaseLocationMappings(t *testing.T) {
	locations := []struct {
		loc   Location
		phase int
	}{
		{LocationHub, PhaseHub},
		{LocationDeepForest, PhaseDeepForest},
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

	// The first forest is an area of the farm map.
	if id, ok := PhaseIDForLocation(LocationForest); !ok || id != PhaseHub {
		t.Errorf("PhaseIDForLocation(forest) = (%d,%v); want (%d,true)", id, ok, PhaseHub)
	}

	if _, ok := PhaseIDForLocation(Location("unknown")); ok {
		t.Error("PhaseIDForLocation(unknown) ok = true; want false")
	}
	if _, ok := LocationForPhaseID(99); ok {
		t.Error("LocationForPhaseID(99) ok = true; want false")
	}
}
