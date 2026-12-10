package gamescenephases

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	phaseskit "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases"
)

func TestSceneTypeForGenre(t *testing.T) {
	cases := []struct {
		name  string
		genre phases.Genre
		want  navigation.SceneType
	}{
		{"platformer", phaseskit.GenrePlatformer, scenestypes.ScenePlatformerPhase},
		{"beatemup", phaseskit.GenreBeatemup, scenestypes.SceneBeatemupPhase},
		{"isometric", phaseskit.GenreIsometric, scenestypes.SceneIsometricPhase},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SceneTypeForGenre(tc.genre); got != tc.want {
				t.Errorf("SceneTypeForGenre(%d) = %v; want %v", tc.genre, got, tc.want)
			}
		})
	}
}

func TestSceneTypeForGenre_PanicsOnUnknown(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for unknown genre")
		}
	}()
	SceneTypeForGenre(phases.Genre(999))
}
