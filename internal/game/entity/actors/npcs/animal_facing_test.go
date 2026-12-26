package gamenpcs

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

// World +X projects to screen south-east and world +Y to screen south-west.
var worldAxisFacings = []struct { //nolint:gochecknoglobals
	name   string
	dx, dy int
	want   animation.Direction8
}{
	{"world +x", 1, 0, animation.DirectionSE},
	{"world -x", -1, 0, animation.DirectionNW},
	{"world +y", 0, 1, animation.DirectionSW},
	{"world -y", 0, -1, animation.DirectionNE},
}

func TestWildCowFacesItsFleeDirection(t *testing.T) {
	for _, tt := range worldAxisFacings {
		t.Run(tt.name, func(t *testing.T) {
			cow, player, space, _ := newCowTestEnv(t, nil)
			cow.animal.SetMood(animals.MoodHostile)
			cow.wasInSpook = true
			// Noah stands opposite to the wanted flee direction.
			gapX, gapY := footGap(player, cow)
			px, py := player.GetPositionMin()
			player.SetPosition(px+int(gapX)-tt.dx*60, py+int(gapY)-tt.dy*60)
			player.RefreshCollisions()

			startX, startY := cow.GetPositionMin()
			if err := cow.Update(space); err != nil {
				t.Fatalf("Update: %v", err)
			}
			if gotX, gotY := cow.GetPositionMin(); gotX == startX && gotY == startY {
				t.Fatal("cow did not move")
			}
			if got, ok := cow.Direction(); !ok || got != tt.want {
				t.Errorf("Direction() = %v, %v; want %v", got, ok, tt.want)
			}
		})
	}
}

func TestWildWolfFacesItsChaseDirection(t *testing.T) {
	for _, tt := range worldAxisFacings {
		t.Run(tt.name, func(t *testing.T) {
			env := newWolfTestEnv(t)
			gapX, gapY := footGap(env.player, env.wolf)
			px, py := env.player.GetPositionMin()
			env.player.SetPosition(px+int(gapX)+tt.dx*85, py+int(gapY)+tt.dy*85)
			env.player.RefreshCollisions()

			startX, startY := env.wolf.GetPositionMin()
			if err := env.wolf.Update(env.space); err != nil {
				t.Fatalf("Update: %v", err)
			}
			if gotX, gotY := env.wolf.GetPositionMin(); gotX == startX && gotY == startY {
				t.Fatal("wolf did not move")
			}
			if got, ok := env.wolf.Direction(); !ok || got != tt.want {
				t.Errorf("Direction() = %v, %v; want %v", got, ok, tt.want)
			}
		})
	}
}
