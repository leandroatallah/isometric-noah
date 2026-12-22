package world

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func testBodyAt(x, y, w, h int) *bodyphysics.CollidableBody {
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetPosition(x, y)
	return b
}

func TestSessionAnimalsEmptyAndCaptureValidation(t *testing.T) {
	s := NewSession()
	if got := len(s.CapturedAnimals()); got != 0 {
		t.Errorf("fresh CapturedAnimals = %d; want 0", got)
	}
	if got := s.ActiveAnimalID(); got != "" {
		t.Errorf("fresh ActiveAnimalID = %q; want empty", got)
	}
	if got := s.Companion(); got.Kind != CompanionNone || got.AnimalID != "" {
		t.Errorf("fresh Companion = %+v; want no active companion", got)
	}

	// Capture requires the current location.
	if s.CaptureAnimal("dog_1", animals.UseCompanion, string(LocationForest)) {
		t.Error("CaptureAnimal at wrong location = true; want false")
	}
	s.SetCurrentLocation(LocationForest)
	if s.CaptureAnimal("", animals.UseCompanion, string(LocationForest)) {
		t.Error("CaptureAnimal empty ID = true; want false")
	}
	if s.CaptureAnimal("dog_1", animals.UseKind("bogus"), string(LocationForest)) {
		t.Error("CaptureAnimal invalid use = true; want false")
	}
	if !s.CaptureAnimal("dog_1", animals.UseCompanion, string(LocationForest)) {
		t.Fatal("CaptureAnimal valid = false; want true")
	}
	if s.CaptureAnimal("dog_1", animals.UseCompanion, string(LocationForest)) {
		t.Error("duplicate CaptureAnimal = true; want false")
	}
	record, ok := s.AnimalRecord("dog_1")
	if !ok || record.ID != "dog_1" || record.Location != LocationForest ||
		record.Use != animals.UseCompanion || !record.Captured || record.Active {
		t.Errorf("captured record = %+v ok=%v; want forest companion captured inactive", record, ok)
	}
	if !s.AnimalCaptured("dog_1") || s.AnimalActive("dog_1") {
		t.Error("captured/active flags inconsistent after capture")
	}

	// Capture-only animal is valid and remains inactive.
	if !s.CaptureAnimal("rabbit_1", animals.UseNone, string(LocationForest)) {
		t.Fatal("CaptureAnimal UseNone = false; want true")
	}
	if s.ActivateAnimal("rabbit_1", string(LocationForest)) {
		t.Error("ActivateAnimal non-usable = true; want false")
	}
	if s.AnimalActive("rabbit_1") {
		t.Error("non-usable animal became active")
	}
}

func TestSessionTutorialDogActivationUsesDefaultDogCompanionSlot(t *testing.T) {
	s := NewSession()
	s.SetCurrentLocation(LocationForest)
	if !s.CaptureAnimal(DogCompanionID, animals.UseCompanion, string(LocationForest)) {
		t.Fatal("CaptureAnimal dog_0 = false; want true")
	}
	if got := s.Companion(); got.Kind != CompanionNone {
		t.Fatalf("companion after capture = %+v; want none until activation", got)
	}
	if !s.ActivateAnimal(DogCompanionID, string(LocationForest)) {
		t.Fatal("ActivateAnimal dog_0 = false; want true")
	}
	if got := s.Companion(); got != DefaultCompanionSlot() || got.Kind != CompanionDog {
		t.Errorf("companion after dog_0 activation = %+v; want default dog %+v",
			got, DefaultCompanionSlot())
	}
	if !s.AnimalActive(DogCompanionID) || s.ActiveAnimalID() != DogCompanionID {
		t.Errorf("active dog = %v id=%q; want true dog_0",
			s.AnimalActive(DogCompanionID), s.ActiveAnimalID())
	}
}

func TestSessionTransferActiveAnimalsToFarm(t *testing.T) {
	s := NewSession()
	s.SetCurrentLocation(LocationForest)
	s.CaptureAnimal("dog_1", animals.UseCompanion, string(LocationForest))
	s.CaptureAnimal("rabbit_1", animals.UseNone, string(LocationForest))
	if got := s.TransferActiveAnimalsToFarm(); got != 0 {
		t.Errorf("transfer with no active animal = %d; want 0", got)
	}
	if !s.ActivateAnimal("dog_1", string(LocationForest)) {
		t.Fatal("ActivateAnimal dog_1 = false; want true")
	}
	if got := s.TransferActiveAnimalsToFarm(); got != 1 {
		t.Fatalf("transfer active animal = %d; want 1", got)
	}
	record, ok := s.AnimalRecord("dog_1")
	if !ok || record.Location != LocationHub {
		t.Errorf("active dog record after transfer = %+v ok=%v; want hub", record, ok)
	}
	if rabbit, ok := s.AnimalRecord("rabbit_1"); !ok || rabbit.Location != LocationForest {
		t.Errorf("inactive rabbit record after transfer = %+v ok=%v; want forest", rabbit, ok)
	}
	if got := s.TransferActiveAnimalsToFarm(); got != 0 {
		t.Errorf("repeat transfer = %d; want 0", got)
	}
	if got := (*Session)(nil).TransferActiveAnimalsToFarm(); got != 0 {
		t.Errorf("nil session transfer = %d; want 0", got)
	}
}

func TestSessionAnimalActivationAndPersistence(t *testing.T) {
	s := NewSession()
	s.SetCurrentLocation(LocationForest)
	s.CaptureAnimal("dog_1", animals.UseCompanion, string(LocationForest))
	s.CaptureAnimal("deer_1", animals.UseMount, string(LocationForest))

	if s.ActivateAnimal("unknown", string(LocationForest)) {
		t.Error("ActivateAnimal unknown = true")
	}
	if s.ActivateAnimal("dog_1", string(LocationHub)) {
		t.Error("ActivateAnimal wrong location = true")
	}
	if s.AnimalActive("dog_1") {
		t.Error("wrong-location activation mutated active state")
	}
	if !s.ActivateAnimal("dog_1", string(LocationForest)) {
		t.Fatal("ActivateAnimal dog = false; want true")
	}
	if !s.AnimalActive("dog_1") || s.ActiveAnimalID() != "dog_1" {
		t.Errorf("active state after dog = %v id=%q; want true dog_1", s.AnimalActive("dog_1"), s.ActiveAnimalID())
	}
	if got := s.Companion(); got.Kind != CompanionAnimal || got.AnimalID != "dog_1" {
		t.Errorf("companion after activation = %+v; want animal dog_1", got)
	}
	if s.ActivateAnimal("dog_1", string(LocationForest)) {
		t.Error("duplicate ActivateAnimal = true; want false")
	}

	// Switching active animal clears the previous active flag and keeps records.
	if !s.ActivateAnimal("deer_1", string(LocationForest)) {
		t.Fatal("ActivateAnimal deer = false; want true")
	}
	if s.AnimalActive("dog_1") || !s.AnimalActive("deer_1") || s.ActiveAnimalID() != "deer_1" {
		t.Errorf("active switch dog=%v deer=%v id=%q; want false/true/deer_1",
			s.AnimalActive("dog_1"), s.AnimalActive("deer_1"), s.ActiveAnimalID())
	}
	if got := s.Companion(); got.AnimalID != "deer_1" {
		t.Errorf("companion after switch = %+v; want deer_1", got)
	}
	records := s.CapturedAnimals()
	if len(records) != 2 || records[0].ID != "deer_1" || records[1].ID != "dog_1" {
		t.Errorf("CapturedAnimals = %+v; want sorted deer_1,dog_1", records)
	}
	// Returned records are a defensive copy.
	records[0].Active = false
	if !s.AnimalActive("deer_1") {
		t.Error("mutating CapturedAnimals copy changed session")
	}

	// Persistence across a "scene swap" is the same session state.
	s.SetCurrentLocation(LocationHub)
	if !s.AnimalCaptured("dog_1") || !s.AnimalActive("deer_1") {
		t.Error("capture/active state did not persist across location change")
	}

	var nilSession *Session
	if nilSession.AnimalCaptured("x") || nilSession.AnimalActive("x") ||
		nilSession.CaptureAnimal("x", animals.UseCompanion, "hub") ||
		nilSession.ActivateAnimal("x", "hub") || nilSession.ActiveAnimalID() != "" {
		t.Error("nil session animal methods should be safe false/empty")
	}
	if rec, ok := nilSession.AnimalRecord("x"); ok || rec != (AnimalRecord{}) {
		t.Error("nil session AnimalRecord should return zero,false")
	}
	if got := nilSession.CapturedAnimals(); len(got) != 0 {
		t.Errorf("nil session CapturedAnimals = %d; want 0", len(got))
	}
}

func TestSessionImplementsAnimalStoreThroughInteraction(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	s := NewSession()
	s.SetCurrentLocation(LocationForest)
	animalBody := testBodyAt(100, 100, 32, 32)
	near := testBodyAt(110, 100, 16, 16)
	animal := animals.NewAnimal(animals.Config{
		ID: "dog_1", Location: string(LocationForest),
		Behaviour: animals.BehaviourDocile,
		Use:       animals.UseCompanion,
		Rule:      animals.NewAutomaticRule(),
	})
	ix := animals.NewInteraction(animal, animalBody, cfg, s)

	ix.HandleInput(near, input.PlayerCommands{})
	if s.AnimalCaptured("dog_1") {
		t.Fatal("passive proximity captured animal in session")
	}
	if res := ix.HandleInput(near, input.PlayerCommands{Interact: true}); !res.Captured {
		t.Fatal("E capture through session store failed")
	}
	if !s.AnimalCaptured("dog_1") || s.AnimalActive("dog_1") {
		t.Errorf("session after capture captured=%v active=%v", s.AnimalCaptured("dog_1"), s.AnimalActive("dog_1"))
	}
	ix.HandleInput(near, input.PlayerCommands{})
	if res := ix.HandleInput(near, input.PlayerCommands{CompanionAction: true}); !res.Activated {
		t.Fatal("companion activation through session store failed")
	}
	if !s.AnimalActive("dog_1") {
		t.Error("session not active after companion activation")
	}
	if got := s.Companion(); got.Kind != CompanionAnimal || got.AnimalID != "dog_1" {
		t.Errorf("session companion = %+v; want animal dog_1", got)
	}
}
