package phaseskit_test

import (
	"testing"

	phaseskit "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases"
)

func TestGenreConstantsAreDistinct(t *testing.T) {
	genres := map[string]int{
		"platformer": int(phaseskit.GenrePlatformer),
		"beatemup":   int(phaseskit.GenreBeatemup),
		"isometric":  int(phaseskit.GenreIsometric),
	}
	seen := make(map[int]string, len(genres))
	for name, v := range genres {
		if v == 0 {
			t.Errorf("genre %q must not be the zero value", name)
		}
		if other, dup := seen[v]; dup {
			t.Errorf("genres %q and %q share value %d", name, other, v)
		}
		seen[v] = name
	}
}
