package gamenpcs

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

func TestParseMapAnimalMarkerValid(t *testing.T) {
	marker := tilemap.MarkerPoint{
		ID: "dog_0",
		X:  6400,
		Y:  704,
		Properties: map[string]string{
			"animal_type":   "DOG",
			"behaviour":     "docile",
			"use":           "companion",
			"taming_rule":   "automatic",
			"wander_radius": "96",
		},
	}
	spec, ok := ParseMapAnimalMarker(marker, "forest")
	if !ok {
		t.Fatal("ParseMapAnimalMarker = false; want valid dog")
	}
	if spec.ID != "dog_0" || spec.Location != "forest" || spec.Kind != "dog" {
		t.Errorf("spec identity = %+v; want dog_0 forest dog", spec)
	}
	if spec.Behaviour != animals.BehaviourDocile || spec.Use != animals.UseCompanion {
		t.Errorf("spec behaviour/use = %q/%q; want docile/companion", spec.Behaviour, spec.Use)
	}
	if spec.Rule == nil || spec.Rule.Kind() != "automatic" || !spec.Rule.Report().Complete {
		t.Errorf("spec rule = %v; want complete automatic rule", spec.Rule)
	}
	if spec.WanderRadius != 96 || spec.X != 6400 || spec.Y != 704 {
		t.Errorf("spec geometry = radius %v at (%d,%d); want 96 at (6400,704)",
			spec.WanderRadius, spec.X, spec.Y)
	}
}

func TestParseMapAnimalMarkerDefaultsUnknownBehaviour(t *testing.T) {
	for _, behaviour := range []string{"", "bogus"} {
		marker := tilemap.MarkerPoint{
			ID: "dog_0",
			Properties: map[string]string{
				"animal_type":   "dog",
				"behaviour":     behaviour,
				"use":           "Companion",
				"taming_rule":   "AUTOMATIC",
				"wander_radius": "48",
			},
		}
		spec, ok := ParseMapAnimalMarker(marker, "forest")
		if !ok {
			t.Fatalf("ParseMapAnimalMarker(behaviour=%q) = false; want valid", behaviour)
		}
		if spec.Behaviour != animals.BehaviourDocile {
			t.Errorf("behaviour %q parsed to %q; want docile default", behaviour, spec.Behaviour)
		}
	}
}

func TestParseMapAnimalMarkerRejectsMalformed(t *testing.T) {
	valid := func() tilemap.MarkerPoint {
		return tilemap.MarkerPoint{
			ID: "dog_0",
			Properties: map[string]string{
				"animal_type":   "DOG",
				"behaviour":     "docile",
				"use":           "companion",
				"taming_rule":   "automatic",
				"wander_radius": "96",
			},
		}
	}

	tests := []struct {
		name   string
		mutate func(*tilemap.MarkerPoint)
	}{
		{name: "missing body id", mutate: func(m *tilemap.MarkerPoint) { m.ID = "" }},
		{name: "nil properties", mutate: func(m *tilemap.MarkerPoint) { m.Properties = nil }},
		{name: "missing animal type", mutate: func(m *tilemap.MarkerPoint) { delete(m.Properties, "animal_type") }},
		{name: "unknown animal type", mutate: func(m *tilemap.MarkerPoint) { m.Properties["animal_type"] = "cow" }},
		{name: "missing use", mutate: func(m *tilemap.MarkerPoint) { delete(m.Properties, "use") }},
		{name: "unknown use", mutate: func(m *tilemap.MarkerPoint) { m.Properties["use"] = "pet" }},
		{name: "missing taming rule", mutate: func(m *tilemap.MarkerPoint) { delete(m.Properties, "taming_rule") }},
		{name: "unknown taming rule", mutate: func(m *tilemap.MarkerPoint) { m.Properties["taming_rule"] = "puzzle" }},
		{name: "missing wander radius", mutate: func(m *tilemap.MarkerPoint) { delete(m.Properties, "wander_radius") }},
		{name: "zero wander radius", mutate: func(m *tilemap.MarkerPoint) { m.Properties["wander_radius"] = "0" }},
		{name: "negative wander radius", mutate: func(m *tilemap.MarkerPoint) { m.Properties["wander_radius"] = "-8" }},
		{name: "non-integer wander radius", mutate: func(m *tilemap.MarkerPoint) { m.Properties["wander_radius"] = "wide" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marker := valid()
			tt.mutate(&marker)
			if spec, ok := ParseMapAnimalMarker(marker, "forest"); ok || spec != (MapAnimalSpec{}) {
				t.Errorf("ParseMapAnimalMarker = (%+v,%v); want zero,false", spec, ok)
			}
		})
	}
}
