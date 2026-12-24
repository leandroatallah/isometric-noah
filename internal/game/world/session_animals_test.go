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
	if s.AnimalActivated("dog_1") || s.AnimalHomed("dog_1") {
		t.Error("fresh capture should not be activated or homed")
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

func TestSessionDogTutorialCompleteRequiresCapturedActivatedHomed(t *testing.T) {
	newSession := func(t *testing.T) *Session {
		t.Helper()
		s := NewSession()
		s.SetCurrentLocation(LocationForest)
		return s
	}
	tests := []struct {
		name string
		seed func(t *testing.T, s *Session)
		want bool
	}{
		{
			name: "fresh",
			seed: func(*testing.T, *Session) {},
			want: false,
		},
		{
			name: "captured only",
			seed: func(t *testing.T, s *Session) {
				t.Helper()
				if !s.CaptureAnimal(DogCompanionID, animals.UseCompanion, string(LocationForest)) {
					t.Fatal("CaptureAnimal dog_0 = false")
				}
			},
			want: false,
		},
		{
			name: "activated not homed",
			seed: func(t *testing.T, s *Session) {
				t.Helper()
				if !s.CaptureAnimal(DogCompanionID, animals.UseCompanion, string(LocationForest)) {
					t.Fatal("CaptureAnimal dog_0 = false")
				}
				if !s.ActivateAnimal(DogCompanionID, string(LocationForest)) {
					t.Fatal("ActivateAnimal dog_0 = false")
				}
			},
			want: false,
		},
		{
			name: "homed not activated",
			seed: func(t *testing.T, s *Session) {
				t.Helper()
				if !s.CaptureAnimal(DogCompanionID, animals.UseCompanion, string(LocationForest)) {
					t.Fatal("CaptureAnimal dog_0 = false")
				}
				s.HomeAtFarm()
			},
			want: false,
		},
		{
			name: "captured activated homed",
			seed: func(t *testing.T, s *Session) {
				t.Helper()
				if !s.CaptureAnimal(DogCompanionID, animals.UseCompanion, string(LocationForest)) {
					t.Fatal("CaptureAnimal dog_0 = false")
				}
				if !s.ActivateAnimal(DogCompanionID, string(LocationForest)) {
					t.Fatal("ActivateAnimal dog_0 = false")
				}
				s.HomeAtFarm()
			},
			want: true,
		},
		{
			name: "other animal complete does not count",
			seed: func(t *testing.T, s *Session) {
				t.Helper()
				if !s.CaptureAnimal("dog_1", animals.UseCompanion, string(LocationForest)) {
					t.Fatal("CaptureAnimal dog_1 = false")
				}
				if !s.ActivateAnimal("dog_1", string(LocationForest)) {
					t.Fatal("ActivateAnimal dog_1 = false")
				}
				s.HomeAtFarm()
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSession(t)
			tt.seed(t, s)
			if got := s.DogTutorialComplete(); got != tt.want {
				t.Errorf("DogTutorialComplete() = %v; want %v", got, tt.want)
			}
		})
	}
	var nilSession *Session
	if nilSession.DogTutorialComplete() {
		t.Error("nil DogTutorialComplete() = true; want false")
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

func TestSessionHomeAtFarmAndRosterQueries(t *testing.T) {
	s := NewSession()
	s.SetCurrentLocation(LocationForest)
	if !s.CaptureAnimal("dog_1", animals.UseCompanion, string(LocationForest)) {
		t.Fatal("CaptureAnimal dog_1 = false")
	}
	if !s.CaptureAnimal("cow_1", animals.UseMount, string(LocationForest)) {
		t.Fatal("CaptureAnimal cow_1 = false")
	}
	if s.AnimalHomed("dog_1") || s.AnimalHomed("cow_1") {
		t.Error("fresh captures should not be homed")
	}
	// Homing with no active animal homes captured records sorted by ID.
	newly := s.HomeAtFarm()
	if len(newly) != 2 || newly[0].ID != "cow_1" || newly[1].ID != "dog_1" {
		t.Fatalf("first HomeAtFarm = %+v; want sorted cow_1,dog_1", newly)
	}
	for _, id := range []string{"cow_1", "dog_1"} {
		rec, ok := s.AnimalRecord(id)
		if !ok || !rec.Homed || rec.Location != LocationHub {
			t.Errorf("record %s after homing = %+v ok=%v; want homed at hub", id, rec, ok)
		}
		if !s.AnimalHomed(id) {
			t.Errorf("AnimalHomed(%s) = false; want true", id)
		}
	}
	if got := s.HomedAnimals(); len(got) != 2 || got[0].ID != "cow_1" || got[1].ID != "dog_1" {
		t.Errorf("HomedAnimals = %+v; want sorted cow_1,dog_1", got)
	}
	// Defensive copy.
	homed := s.HomedAnimals()
	homed[0].Homed = false
	if !s.AnimalHomed("cow_1") {
		t.Error("mutating HomedAnimals copy changed session")
	}
	// Repeat homing returns nothing and keeps roster stable.
	if got := s.HomeAtFarm(); len(got) != 0 {
		t.Errorf("repeat HomeAtFarm = %+v; want empty", got)
	}

	// Already homed records remain homed; a newly captured animal homes once.
	s.SetCurrentLocation(LocationForest)
	if !s.CaptureAnimal("deer_1", animals.UseMount, string(LocationForest)) {
		t.Fatal("CaptureAnimal deer_1 at forest = false")
	}
	if !s.ActivateAnimal("deer_1", string(LocationForest)) {
		t.Fatal("ActivateAnimal deer_1 = false")
	}
	if !s.AnimalActivated("deer_1") {
		t.Error("AnimalActivated(deer_1) = false after activation")
	}
	if _, ok := s.ClearActiveAnimal(); !ok {
		t.Error("ClearActiveAnimal with active deer = false")
	}
	if s.AnimalActive("deer_1") || s.ActiveAnimalID() != "" || s.Companion().Kind != CompanionNone {
		t.Errorf("clear active left active=%v id=%q companion=%+v",
			s.AnimalActive("deer_1"), s.ActiveAnimalID(), s.Companion())
	}
	if !s.AnimalActivated("deer_1") || !s.AnimalCaptured("deer_1") {
		t.Error("ClearActiveAnimal cleared Activated/Captured flags")
	}
	if _, ok := s.ClearActiveAnimal(); ok {
		t.Error("ClearActiveAnimal with no active animal = true; want false")
	}
	if !s.ActivateAnimal("deer_1", string(LocationForest)) {
		t.Fatal("re-activate deer_1 = false")
	}
	if _, ok := s.ClearActiveAnimal(); !ok {
		t.Error("ClearActiveAnimal = false; want true")
	}

	// HomeAtFarm clears active and returns only newly homed records.
	newly = s.HomeAtFarm()
	if len(newly) != 1 || newly[0].ID != "deer_1" {
		t.Fatalf("HomeAtFarm new = %+v; want only deer_1", newly)
	}
	if s.AnimalActive("deer_1") || s.AnimalActive("dog_1") || s.ActiveAnimalID() != "" || s.Companion().Kind != CompanionNone {
		t.Error("HomeAtFarm did not clear active selection")
	}
	if !s.AnimalHomed("deer_1") || !s.AnimalActivated("deer_1") {
		t.Error("deer_1 lost homed/activated after HomeAtFarm")
	}
	if got := s.HomedAnimals(); len(got) != 3 {
		t.Errorf("HomedAnimals len = %d; want 3", len(got))
	}

	var nilSession *Session
	if got := nilSession.HomeAtFarm(); len(got) != 0 {
		t.Errorf("nil HomeAtFarm = %d; want 0", len(got))
	}
	if got := nilSession.HomedAnimals(); len(got) != 0 {
		t.Errorf("nil HomedAnimals = %d; want 0", len(got))
	}
	if id, ok := nilSession.ClearActiveAnimal(); id != "" || ok {
		t.Errorf("nil ClearActiveAnimal = (%q,%v); want empty,false", id, ok)
	}
	if nilSession.AnimalActivated("x") || nilSession.AnimalHomed("x") {
		t.Error("nil activated/homed queries should be false")
	}
}

func TestSessionHomeAtFarmRequiresMountedCowAndResetsUnmountedCapture(t *testing.T) {
	s := NewSession()
	s.SetCurrentLocation(LocationForest)
	if !s.CaptureAnimal(CowMountID, animals.UseMount, string(LocationForest)) {
		t.Fatal("CaptureAnimal cow_0 = false")
	}
	if !s.CowReturnRequiresMount() {
		t.Fatal("CowReturnRequiresMount after unmounted capture = false; want true")
	}
	if !s.SetAnimalProgress(CowMountID, 2) {
		t.Fatal("SetAnimalProgress cow_0 = false")
	}
	if got := s.HomeAtFarm(); len(got) != 0 {
		t.Fatalf("HomeAtFarm with unmounted captured cow = %+v; want empty", got)
	}
	if _, ok := s.AnimalRecord(CowMountID); ok || s.AnimalCaptured(CowMountID) {
		t.Fatal("unmounted captured cow was retained after hub return; want capture reset")
	}
	if got := s.AnimalProgress(CowMountID); got != 0 {
		t.Errorf("cow progress after reset = %d; want 0", got)
	}
	if s.CowReturnRequiresMount() {
		t.Error("CowReturnRequiresMount after reset = true; want false")
	}

	// Mounted cow still homes normally on hub return.
	if !s.CaptureAnimal(CowMountID, animals.UseMount, string(LocationForest)) {
		t.Fatal("recapture cow_0 = false")
	}
	if !s.ActivateAnimal(CowMountID, string(LocationForest)) {
		t.Fatal("ActivateAnimal cow_0 = false")
	}
	if s.CowReturnRequiresMount() {
		t.Error("CowReturnRequiresMount while cow active = true; want false")
	}
	newly := s.HomeAtFarm()
	if len(newly) != 1 || newly[0].ID != CowMountID || !newly[0].Homed {
		t.Fatalf("HomeAtFarm with mounted cow = %+v; want newly homed cow_0", newly)
	}
	record, ok := s.AnimalRecord(CowMountID)
	if !ok || !record.Homed || record.Location != LocationHub || record.Active || !record.Activated {
		t.Errorf("homed cow record = %+v ok=%v; want homed/inactive/activated at hub", record, ok)
	}

	// ResetAnimalCapture clears active state and progress and is idempotent.
	s.SetCurrentLocation(LocationForest)
	if !s.CaptureAnimal("dog_0", animals.UseCompanion, string(LocationForest)) {
		t.Fatal("CaptureAnimal dog_0 = false")
	}
	if !s.ActivateAnimal("dog_0", string(LocationForest)) {
		t.Fatal("ActivateAnimal dog_0 = false")
	}
	if !s.SetAnimalProgress("dog_0", 1) {
		t.Fatal("SetAnimalProgress dog_0 = false")
	}
	if !s.ResetAnimalCapture("dog_0") {
		t.Fatal("ResetAnimalCapture dog_0 = false; want true")
	}
	if s.AnimalCaptured("dog_0") || s.AnimalActive("dog_0") || s.AnimalProgress("dog_0") != 0 ||
		s.ActiveAnimalID() != "" || s.Companion().Kind != CompanionNone {
		t.Error("ResetAnimalCapture left dog state behind")
	}
	if s.ResetAnimalCapture("dog_0") {
		t.Error("repeat ResetAnimalCapture = true; want false")
	}
	var nilSession *Session
	if nilSession.ResetAnimalCapture("dog_0") || nilSession.CowReturnRequiresMount() {
		t.Error("nil session reset/awkward cow queries should be false")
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
	if !s.AnimalActivated("dog_1") {
		t.Error("activation did not mark dog_1 Activated")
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
	if !s.AnimalActive("deer_1") || !s.AnimalActivated("deer_1") {
		t.Error("switching active animal cleared Activated flag")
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
