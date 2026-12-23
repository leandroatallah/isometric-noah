package world

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

func TestSessionAnimalProgressPersistence(t *testing.T) {
	s := NewSession()
	if got := s.AnimalProgress("cow_0"); got != 0 {
		t.Errorf("fresh progress = %d; want 0", got)
	}
	if s.SetAnimalProgress("", 1) || s.SetAnimalProgress("cow_0", -1) {
		t.Error("invalid SetAnimalProgress = true; want false")
	}
	var nilSession *Session
	if nilSession.SetAnimalProgress("cow_0", 1) || nilSession.AnimalProgress("cow_0") != 0 {
		t.Error("nil session progress methods should be safe")
	}
	nilSession.ClearAnimalProgress("cow_0")

	if !s.SetAnimalProgress("cow_0", 2) {
		t.Fatal("SetAnimalProgress(cow_0,2) = false; want true")
	}
	if got := s.AnimalProgress("cow_0"); got != 2 {
		t.Errorf("progress = %d; want 2", got)
	}

	// Progress survives a location change (scene swap).
	s.SetCurrentLocation(LocationForest)
	if got := s.AnimalProgress("cow_0"); got != 2 {
		t.Errorf("progress after location change = %d; want 2", got)
	}

	// Failure/reset clears progress without touching capture records.
	s.ClearAnimalProgress("cow_0")
	if got := s.AnimalProgress("cow_0"); got != 0 {
		t.Errorf("progress after clear = %d; want 0", got)
	}

	// Capture clears any saved progress for the captured animal.
	if !s.SetAnimalProgress("cow_0", 2) {
		t.Fatal("SetAnimalProgress before capture = false")
	}
	if !s.CaptureAnimal("cow_0", animals.UseMount, string(LocationForest)) {
		t.Fatal("CaptureAnimal(cow_0) = false")
	}
	if got := s.AnimalProgress("cow_0"); got != 0 {
		t.Errorf("progress after capture = %d; want 0", got)
	}
	if record, ok := s.AnimalRecord("cow_0"); !ok || record.Use != animals.UseMount || !record.Captured {
		t.Errorf("capture record = %+v ok=%v; want captured mount", record, ok)
	}
}
