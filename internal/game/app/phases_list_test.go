package gamesetup

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	phaseskit "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases"
)

func TestGetPhasesRegistersLocationsAndKeepsSamples(t *testing.T) {
	byID := map[int]phases.Phase{}
	for _, p := range GetPhases() {
		byID[p.ID] = p
	}

	// Sample platformer and beat-em-up phases remain registered.
	if p, ok := byID[1]; !ok || p.TilemapPath == "" || p.Genre != phaseskit.GenrePlatformer {
		t.Errorf("phase 1 = %+v; want platformer sample", p)
	}
	if p, ok := byID[2]; !ok || p.TilemapPath == "" || p.Genre != phaseskit.GenreBeatemup {
		t.Errorf("phase 2 = %+v; want beat-em-up sample", p)
	}

	cases := []struct {
		id      int
		loc     world.Location
		mapPath string
	}{
		{world.PhaseIDHub, world.LocationHub, world.HubMapPath},
		{world.PhaseIDForest, world.LocationForest, world.ForestMapPath},
		{world.PhaseIDArkSite, world.LocationArkSite, world.ArkSiteMapPath},
	}
	for _, tc := range cases {
		p, ok := byID[tc.id]
		if !ok {
			t.Fatalf("phase %d (%s) not registered", tc.id, tc.loc)
		}
		if p.TilemapPath != tc.mapPath {
			t.Errorf("phase %d tilemap = %q; want %q", tc.id, p.TilemapPath, tc.mapPath)
		}
		if p.Genre != phaseskit.GenreIsometric {
			t.Errorf("phase %d genre = %v; want isometric", tc.id, p.Genre)
		}
		if p.SceneType != scenestypes.SceneIsometricPhase {
			t.Errorf("phase %d scene type = %v; want isometric scene", tc.id, p.SceneType)
		}
		idForLoc, ok := world.PhaseIDForLocation(tc.loc)
		if !ok || idForLoc != tc.id {
			t.Errorf("location %q phase = %d,%v; want %d,true", tc.loc, idForLoc, ok, tc.id)
		}
	}
}
