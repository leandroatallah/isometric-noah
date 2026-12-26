package gamenpcs

import (
	"image"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
)

func TestKnockBackStopsAtObstacles(t *testing.T) {
	push := func(name string, obstructive bool, wantBlocked bool) {
		for _, animal := range []string{"cow", "wolf"} {
			t.Run(animal+" "+name, func(t *testing.T) {
				var player *cowDashPlayer
				var space body.BodiesSpace
				var step func()
				if animal == "cow" {
					cow, p, sp, _ := newCowTestEnv(t, nil)
					player, space = p, sp
					cow.startRoot(player, CowKnockbackFrames, CowKnockbackStepPx, 0)
					step = func() { cow.advanceRoot(player, space) }
				} else {
					env := newWolfTestEnv(t)
					player, space = env.player, env.space
					env.wolf.rootFrames, env.wolf.rootDX = CowKnockbackFrames, CowKnockbackStepPx
					step = func() { env.wolf.advanceRoot(player, space) }
				}
				player.RefreshCollisions()
				start, _ := player.GetPositionMin()
				edge := animalCollisionRects(player)[0]
				wall := newTestObstacleBody("wall", edge.Max.X+5, edge.Min.Y-50, 60, 200, obstructive)
				wall.keepOut = wall.Position()
				space.AddBody(wall)

				for range CowKnockbackFrames {
					step()
				}
				got, _ := player.GetPositionMin()
				if want := start + CowKnockbackFrames*CowKnockbackStepPx; !wantBlocked && got != want {
					t.Errorf("x = %d; want the full push to %d", got, want)
				}
				if wantBlocked {
					if got <= start {
						t.Errorf("x = %d; want a push up to the wall", got)
					}
					if animalCollisionRects(player)[0].Overlaps(wall.Position()) {
						t.Error("Noah was pushed into the wall")
					}
				}
			})
		}
	}
	push("wall", true, true)
	push("gap between trees", false, false)
}

func TestKnockBackLetsNoahLeaveAnObstacle(t *testing.T) {
	_, player, space, _ := newCowTestEnv(t, nil)
	player.RefreshCollisions()
	r := animalCollisionRects(player)[0]
	space.AddBody(newTestObstacleBody("wall", r.Min.X-20, r.Min.Y, 30, r.Dy(), true))
	x, y := player.GetPositionMin()
	if gx, gy := knockBackPosition(space, player, x+2, y); (image.Point{X: gx, Y: gy}) != image.Pt(x+2, y) {
		t.Errorf("position = (%d,%d); want (%d,%d)", gx, gy, x+2, y)
	}
}

func TestBlockedReturnWalkEndsAtTheResetPoint(t *testing.T) {
	cow, player, space, _ := newCowTestEnv(t, nil)
	patch := newTestObstacleBody("trees", 500, 300, 100, 300, false)
	patch.keepOut = patch.Position()
	space.AddBody(patch)
	cow.SetPosition(700, 400)
	cow.RefreshCollisions()
	cow.mode = cowModeReturn

	for range 600 {
		cow.advanceRetreat(player, space)
		if cow.mode == cowModeNormal {
			break
		}
	}
	x, y := cow.GetPositionMin()
	if cow.mode != cowModeNormal || x != 400 || y != 400 {
		t.Errorf("mode = %v at (%d,%d); want normal at the reset point (400,400)", cow.mode, x, y)
	}
}
