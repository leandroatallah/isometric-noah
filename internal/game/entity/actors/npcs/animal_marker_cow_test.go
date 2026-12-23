package gamenpcs

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

func cowMarker() tilemap.MarkerPoint {
	return tilemap.MarkerPoint{
		ID: "cow_0",
		X:  3600,
		Y:  900,
		Properties: map[string]string{
			"animal_type":      "COW",
			"behaviour":        "skittish",
			"use":              "mount",
			"taming_rule":      "call",
			"call_steps":       "call_1, call_2 ,call_3",
			"awareness_radius": "320",
			"interact_radius":  "200",
			"spook_radius":     "80",
			"reset_x":          "3600",
			"reset_y":          "900",
		},
	}
}

func TestParseMapAnimalMarkerValidCow(t *testing.T) {
	spec, ok := ParseMapAnimalMarker(cowMarker(), "forest")
	if !ok {
		t.Fatal("ParseMapAnimalMarker(cow) = false; want valid")
	}
	if spec.ID != "cow_0" || spec.Kind != "cow" || spec.Name != "cow" {
		t.Errorf("cow identity = %+v; want cow_0 cow cow", spec)
	}
	if spec.Behaviour != animals.BehaviourSkittish || spec.Use != animals.UseMount {
		t.Errorf("cow behaviour/use = %q/%q; want skittish/mount", spec.Behaviour, spec.Use)
	}
	if spec.Rule == nil || spec.Rule.Kind() != "call" || spec.Rule.Report().Required != 3 {
		t.Errorf("cow rule = %v; want 3-step call rule", spec.Rule)
	}
	if spec.AwarenessRadius != 320 || spec.InteractRadius != 200 || spec.SpookRadius != 80 {
		t.Errorf("cow radii = %d/%d/%d; want 320/200/80",
			spec.AwarenessRadius, spec.InteractRadius, spec.SpookRadius)
	}
	if spec.ResetX != 3600 || spec.ResetY != 900 || !spec.HasReset {
		t.Errorf("cow reset = (%d,%d) has=%v; want (3600,900) true", spec.ResetX, spec.ResetY, spec.HasReset)
	}
	if spec.X != 3600 || spec.Y != 900 {
		t.Errorf("cow spawn = (%d,%d); want (3600,900)", spec.X, spec.Y)
	}
}

func TestParseMapAnimalMarkerCowResetFallsBackToSpawn(t *testing.T) {
	marker := cowMarker()
	delete(marker.Properties, "reset_x")
	delete(marker.Properties, "reset_y")
	spec, ok := ParseMapAnimalMarker(marker, "forest")
	if !ok {
		t.Fatal("ParseMapAnimalMarker(cow without reset) = false")
	}
	if spec.ResetX != spec.X || spec.ResetY != spec.Y || spec.HasReset {
		t.Errorf("fallback reset = (%d,%d) has=%v; want spawn (%d,%d) false",
			spec.ResetX, spec.ResetY, spec.HasReset, spec.X, spec.Y)
	}
}

func TestParseMapAnimalMarkerRejectsMalformedCow(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*tilemap.MarkerPoint)
	}{
		{"missing call steps", func(m *tilemap.MarkerPoint) { delete(m.Properties, "call_steps") }},
		{"blank call steps", func(m *tilemap.MarkerPoint) { m.Properties["call_steps"] = " , , " }},
		{"missing awareness", func(m *tilemap.MarkerPoint) { delete(m.Properties, "awareness_radius") }},
		{"zero awareness", func(m *tilemap.MarkerPoint) { m.Properties["awareness_radius"] = "0" }},
		{"missing spook", func(m *tilemap.MarkerPoint) { delete(m.Properties, "spook_radius") }},
		{"spook equals awareness", func(m *tilemap.MarkerPoint) { m.Properties["spook_radius"] = "320" }},
		{"spook over awareness", func(m *tilemap.MarkerPoint) { m.Properties["spook_radius"] = "400" }},
		{"missing interact", func(m *tilemap.MarkerPoint) { delete(m.Properties, "interact_radius") }},
		{"interact not above spook", func(m *tilemap.MarkerPoint) { m.Properties["interact_radius"] = "80" }},
		{"interact over awareness", func(m *tilemap.MarkerPoint) { m.Properties["interact_radius"] = "400" }},
		{"cow with automatic rule", func(m *tilemap.MarkerPoint) { m.Properties["taming_rule"] = "automatic" }},
		{"cow with unknown use", func(m *tilemap.MarkerPoint) { m.Properties["use"] = "pet" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marker := cowMarker()
			tt.mutate(&marker)
			if spec, ok := ParseMapAnimalMarker(marker, "forest"); ok || spec != (MapAnimalSpec{}) {
				t.Errorf("ParseMapAnimalMarker = (%+v,%v); want zero,false", spec, ok)
			}
		})
	}

	dogWithCall := tilemap.MarkerPoint{
		ID: "dog_0",
		Properties: map[string]string{
			"animal_type":   "dog",
			"use":           "companion",
			"taming_rule":   "call",
			"wander_radius": "96",
		},
	}
	if _, ok := ParseMapAnimalMarker(dogWithCall, "forest"); ok {
		t.Error("dog marker with call rule = true; want false")
	}
}
