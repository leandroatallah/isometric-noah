package world

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

func TestLocationAt(t *testing.T) {
	area := func(name string, x float64) *tilemap.Obstacle {
		return &tilemap.Obstacle{Name: name, X: x, Width: 100, Height: 100}
	}
	combined := &tilemap.Tilemap{Layers: []*tilemap.Layer{{
		Name: "CameraAreas", Type: "objectgroup",
		Objects: []*tilemap.Obstacle{area("farm", 0), area("forest", 100), area("ark_site", 200), area("cave", 300)},
	}}}
	tests := []struct {
		name string
		tm   *tilemap.Tilemap
		x, y int
		want Location
	}{
		{"farm", combined, 99, 0, LocationHub},
		{"forest edge", combined, 100, 0, LocationForest},
		{"ark site", combined, 250, 99, LocationArkSite},
		{"unknown area", combined, 350, 0, LocationForest},
		{"outside", combined, 50, 100, LocationForest},
		{"no areas", &tilemap.Tilemap{}, 50, 50, LocationForest},
		{"nil map", nil, 50, 50, LocationForest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LocationAt(tt.tm, tt.x, tt.y, LocationForest); got != tt.want {
				t.Errorf("LocationAt(%d,%d) = %q; want %q", tt.x, tt.y, got, tt.want)
			}
		})
	}
}

func TestSessionPendingStartIsTakenOnce(t *testing.T) {
	s := NewSession()
	if _, _, ok := s.TakePendingStart(); ok {
		t.Fatal("fresh session has a pending start")
	}
	s.SetPendingStart(3, 4)
	if x, y, ok := s.TakePendingStart(); !ok || x != 3 || y != 4 {
		t.Fatalf("TakePendingStart = (%d,%d,%v); want (3,4,true)", x, y, ok)
	}
	if _, _, ok := s.TakePendingStart(); ok {
		t.Error("pending start was not cleared")
	}
	s.SetPendingStart(3, 4)
	s.Reset()
	if _, _, ok := s.TakePendingStart(); ok {
		t.Error("pending start survived Reset")
	}
}

func TestSessionWildAnimalUnlocked(t *testing.T) {
	fresh, done := NewSession(), NewSession()
	done.SetCurrentLocation(LocationForest)
	done.CaptureAnimal(DogCompanionID, animals.UseCompanion, string(LocationForest))
	done.ActivateAnimal(DogCompanionID, string(LocationForest))
	done.HomeAtFarm()
	tests := []struct {
		name    string
		s       *Session
		species animals.SpeciesID
		loc     Location
		want    bool
	}{
		{"dog from the start", fresh, animals.SpeciesDog, LocationForest, true},
		{"forest cow waits", fresh, animals.SpeciesCow, LocationForest, false},
		{"nil session waits", nil, animals.SpeciesCow, LocationForest, false},
		{"deep forest wolf from the start", fresh, animals.SpeciesWolf, LocationDeepForest, true},
		{"outside the forest", fresh, animals.SpeciesCow, LocationHub, true},
		{"after the dog tutorial", done, animals.SpeciesCow, LocationForest, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.WildAnimalUnlocked(tt.species, tt.loc); got != tt.want {
				t.Errorf("WildAnimalUnlocked = %v; want %v", got, tt.want)
			}
		})
	}
}
