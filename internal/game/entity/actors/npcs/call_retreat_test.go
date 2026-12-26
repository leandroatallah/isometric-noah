package gamenpcs

import (
	"image"
	"math"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

// callOnce makes the animal stressed, calls it once, and runs until it stops.
// It returns the start and the end of the walk, and its length in frames.
func callOnce(t *testing.T, cow *WildCowNPC, player *cowDashPlayer, space body.BodiesSpace, playerDX int) (from, to image.Point, frames int) {
	t.Helper()
	placeCowPlayer(cow, player, playerDX)
	cow.animal.SetMood(animals.MoodStressed)
	from.X, from.Y = cow.GetPositionMin()
	cow.call(player, space)
	if got := cow.Animal().Progress().Progress; got != 1 {
		t.Fatalf("progress = %d; want 1", got)
	}
	for cow.mode == cowModeRetreat {
		if frames++; frames > 10*CowRetreatFrames {
			t.Fatal("the retreat never ends")
		}
		cow.advanceRetreat(player, space)
	}
	to.X, to.Y = cow.GetPositionMin()
	return from, to, frames
}

func TestCalmCallSendsTheAnimalAwayAndItStaysThere(t *testing.T) {
	distances := map[animals.SpeciesID]int{}
	data, err := animals.LoadSpeciesData(os.DirFS(repoRoot(t)), animals.SpeciesDataPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []animals.SpeciesID{animals.SpeciesCow, animals.SpeciesGoat, animals.SpeciesHorse} {
		s, _ := data.ByID(id)
		distances[id] = s.Rule.CallRetreatDistance
	}
	if distances[animals.SpeciesHorse] <= distances[animals.SpeciesCow] {
		t.Errorf("distances = %v; want the horse to go farther than the cow", distances)
	}

	for id, want := range distances {
		t.Run(string(id), func(t *testing.T) {
			cow, player, space, _ := newCowTestEnv(t, nil)
			cow.retreatDistance = float64(want)
			cow.SetPosition(3000, 1000)
			from, to, frames := callOnce(t, cow, player, space, -100)
			if got := math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y)); math.Abs(got-float64(want)) > 2 || to.X <= from.X {
				t.Errorf("walked %v -> %v (%.0f px); want %d px away from Noah", from, to, got, want)
			}
			if frames > CowRetreatFrames+5 {
				t.Errorf("walk took %d frames; want about %d", frames, CowRetreatFrames)
			}

			// It does not come back: it wanders around the new spot.
			for range 600 {
				if err := cow.Update(space); err != nil {
					t.Fatal(err)
				}
				x, y := cow.GetPositionMin()
				if d := math.Hypot(float64(x-to.X), float64(y-to.Y)); d > math.Sqrt2*wildCowWanderRadius+2 {
					t.Fatalf("animal is %.0f px from its new spot; want it to stay", d)
				}
			}

			// A failed attempt still resets it.
			cow.failAttempt(player, space)
			if cow.rootDX >= 0 {
				t.Errorf("knockback dx = %.1f; want Noah pushed away from the animal's last spot", cow.rootDX)
			}
			if x, y := cow.GetPositionMin(); x != 400 || y != 400 || cow.homeX != 400 || cow.homeY != 400 {
				t.Errorf("after failure = (%d,%d), home (%d,%d); want the reset point", x, y, cow.homeX, cow.homeY)
			}
		})
	}
}

func TestRetreatTurnsAsideOrStopsAtObstacles(t *testing.T) {
	wall := func(id string, r image.Rectangle) body.Collidable {
		return newTestObstacleBody(id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), true)
	}
	tests := []struct {
		name     string
		walls    []image.Rectangle
		roam     image.Rectangle
		min, max float64
	}{
		{name: "wall behind", walls: []image.Rectangle{image.Rect(3150, 900, 3200, 1150)}, min: 318, max: 322},
		{name: "edge of the region behind", roam: image.Rect(2000, 0, 3100, 2048), min: 318, max: 322},
		{name: "closed in", walls: []image.Rectangle{
			image.Rect(3150, 700, 3200, 1300), image.Rect(2700, 850, 3200, 900), image.Rect(2700, 1150, 3200, 1200),
		}, min: 1, max: 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cow, player, space, _ := newCowTestEnv(t, nil)
			cow.SetPosition(3000, 1000)
			cow.roam = tt.roam
			for i, r := range tt.walls {
				space.AddBody(wall(string(rune('a'+i)), r))
			}
			from, to, _ := callOnce(t, cow, player, space, -100)
			if got := math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y)); got < tt.min || got > tt.max {
				t.Errorf("walked %v -> %v (%.0f px); want %.0f to %.0f", from, to, got, tt.min, tt.max)
			}
			at := image.Rectangle{Min: to, Max: to.Add(image.Pt(cow.GetShape().Width(), cow.GetShape().Height()))}
			if !tt.roam.Empty() && !at.In(tt.roam) {
				t.Errorf("animal %v left its region %v", at, tt.roam)
			}
			for _, r := range tt.walls {
				if at.Overlaps(r) {
					t.Errorf("animal %v stands in the wall %v", at, r)
				}
			}
		})
	}
}
