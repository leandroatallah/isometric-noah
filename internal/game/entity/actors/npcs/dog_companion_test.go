package gamenpcs

import (
	"image"
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// stubShape is a body shape for follow targets in tests.
type stubShape struct{ w, h int }

func (s stubShape) Width() int  { return s.w }
func (s stubShape) Height() int { return s.h }

// stubDimensions is a map size large enough that the movement model's play
// area clamp does not move the test actors.
type stubDimensions struct{ w, h int }

func (d stubDimensions) GetTilemapWidth() int  { return d.w }
func (d stubDimensions) GetTilemapHeight() int { return d.h }
func (d stubDimensions) GetCameraBounds() (image.Rectangle, bool) {
	return image.Rectangle{}, false
}

// newTestWorld returns a body space with a map size big enough for the actors.
func newTestWorld() body.BodiesSpace {
	world := space.NewSpace()
	world.SetTilemapDimensionsProvider(stubDimensions{w: 4096, h: 4096})
	return world
}

// stubTarget is a follow target that never moves.
type stubTarget struct{ x, y, w, h int }

func (t stubTarget) GetPositionMin() (int, int) { return t.x, t.y }
func (t stubTarget) GetShape() body.Shape       { return stubShape{w: t.w, h: t.h} }

func newTestDog(t *testing.T) *DogCompanion {
	t.Helper()
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	dog, err := NewDogNPC(ctx, cfg, 120, 240, "dog_0")
	if err != nil {
		t.Fatalf("NewDogNPC: %v", err)
	}
	return dog
}

// relayTarget is a follow target that keeps a fixed world gap to the dog, so a
// test can move the "player" closer and farther without guessing body sizes.
type relayTarget struct {
	dog *DogCompanion
	gap int
}

func (t *relayTarget) GetPositionMin() (int, int) {
	minX, minY := t.dog.GetPositionMin()
	return minX, minY + t.gap
}

func (t *relayTarget) GetShape() body.Shape { return t.dog.GetShape() }

func TestDogCompanionWalksTowardTarget(t *testing.T) {
	dog := newTestDog(t)
	// Target far to the south (world +Y) of the dog's spawn.
	dog.SetTarget(func() (FollowTarget, bool) {
		return stubTarget{x: 120, y: 640, w: 24, h: 24}, true
	})

	world := newTestWorld()
	if err := dog.Update(world); err != nil {
		t.Fatalf("dog.Update: %v", err)
	}

	vx, vy := dog.Velocity()
	if vy <= 0 {
		t.Errorf("velocity = (%d,%d); want +Y motion toward the target", vx, vy)
	}
	if vx != 0 {
		t.Errorf("velocity X = %d; want 0 for a target straight south", vx)
	}
	if got := dog.State(); got != actors.Walking {
		t.Errorf("state = %v; want Walking while following", got)
	}

	// The movement model must actually carry the dog toward the target.
	_, startY := dog.GetPositionMin()
	for range 30 {
		if err := dog.Update(world); err != nil {
			t.Fatalf("dog.Update: %v", err)
		}
	}
	if _, endY := dog.GetPositionMin(); endY <= startY {
		t.Errorf("Y = %d after 30 frames; want more than the start %d", endY, startY)
	}
}

func TestDogCompanionWaitsWhilePlayerIsNear(t *testing.T) {
	dog := newTestDog(t)
	target := &relayTarget{dog: dog, gap: DogFollowStartRange - 1}
	dog.SetTarget(func() (FollowTarget, bool) { return target, true })

	world := newTestWorld()
	for range 10 {
		if err := dog.Update(world); err != nil {
			t.Fatalf("dog.Update: %v", err)
		}
	}
	if dog.Following() {
		t.Error("Following() = true; want false while the player is near")
	}
	if vx, vy := dog.Velocity(); vx != 0 || vy != 0 {
		t.Errorf("velocity = (%d,%d); want zero while the player is near", vx, vy)
	}
	if got := dog.State(); got != actors.Idle {
		t.Errorf("state = %v; want Idle while the player is near", got)
	}
	if _, y := dog.GetPositionMin(); y != 240 {
		t.Errorf("Y = %d; want the spawn 240 while the player is near", y)
	}
}

func TestDogCompanionStartsWhenPlayerIsFar(t *testing.T) {
	dog := newTestDog(t)
	target := &relayTarget{dog: dog, gap: DogFollowStartRange + 100}
	dog.SetTarget(func() (FollowTarget, bool) { return target, true })

	world := newTestWorld()
	if err := dog.Update(world); err != nil {
		t.Fatalf("dog.Update: %v", err)
	}
	if !dog.Following() {
		t.Error("Following() = false; want true when the player is far")
	}
	if _, vy := dog.Velocity(); vy <= 0 {
		t.Errorf("velocity Y = %d; want motion toward the far player", vy)
	}
}

func TestDogCompanionRepeatsTheFollow(t *testing.T) {
	dog := newTestDog(t)
	target := &relayTarget{dog: dog, gap: DogFollowStartRange + 200}
	dog.SetTarget(func() (FollowTarget, bool) { return target, true })

	world := newTestWorld()
	update := func() {
		t.Helper()
		if err := dog.Update(world); err != nil {
			t.Fatalf("dog.Update: %v", err)
		}
	}

	// Round one: the player walks away, the dog follows, then it stops.
	update()
	if !dog.Following() {
		t.Fatal("round 1: Following() = false; want true with a far player")
	}
	target.gap = DogFollowStopRange - 10
	update()
	if dog.Following() {
		t.Error("round 1: Following() = true; want false once the player is close")
	}
	if vx, vy := dog.Velocity(); vx != 0 || vy != 0 {
		t.Errorf("round 1: velocity = (%d,%d); want zero when the dog stops", vx, vy)
	}
	if got := dog.State(); got != actors.Idle {
		t.Errorf("round 1: state = %v; want Idle", got)
	}

	// A gap between the two ranges keeps the dog waiting.
	target.gap = DogFollowStartRange - 1
	update()
	if dog.Following() {
		t.Error("Following() = true; want false between the stop and start ranges")
	}

	// Round two: the same rule fires again.
	target.gap = DogFollowStartRange + 200
	update()
	if !dog.Following() {
		t.Error("round 2: Following() = false; want true with a far player")
	}
	target.gap = DogFollowStopRange - 10
	update()
	if dog.Following() {
		t.Error("round 2: Following() = true; want false once the player is close")
	}
}

func TestDogCompanionSetFollowRanges(t *testing.T) {
	dog := newTestDog(t)

	dog.SetFollowRanges(400, 120)
	if start, stop := dog.FollowRanges(); start != 400 || stop != 120 {
		t.Errorf("FollowRanges() = (%v,%v); want (400,120)", start, stop)
	}

	// Values that invert the leash or drop to zero restore the defaults.
	for _, tc := range []struct{ start, stop float64 }{
		{50, 100},
		{0, 50},
		{200, 0},
		{-10, -10},
	} {
		dog.SetFollowRanges(tc.start, tc.stop)
		start, stop := dog.FollowRanges()
		if start != DogFollowStartRange || stop != DogFollowStopRange {
			t.Errorf("SetFollowRanges(%v,%v) left (%v,%v); want the defaults",
				tc.start, tc.stop, start, stop)
		}
	}
}

func TestDogCompanionStopsNearTarget(t *testing.T) {
	dog := newTestDog(t)
	// Target well inside DogFollowStartRange, so the leash never fires.
	dog.SetTarget(func() (FollowTarget, bool) {
		minX, minY := dog.GetPositionMin()
		return stubTarget{x: minX, y: minY + 8, w: 24, h: 24}, true
	})

	world := newTestWorld()
	if err := dog.Update(world); err != nil {
		t.Fatalf("dog.Update: %v", err)
	}

	if vx, vy := dog.Velocity(); vx != 0 || vy != 0 {
		t.Errorf("velocity = (%d,%d); want zero when the target is close", vx, vy)
	}
	if got := dog.State(); got != actors.Idle {
		t.Errorf("state = %v; want Idle when standing beside the target", got)
	}
}

func TestDogCompanionWithoutTargetStaysIdle(t *testing.T) {
	dog := newTestDog(t)
	dog.SetTarget(func() (FollowTarget, bool) { return nil, false })

	world := newTestWorld()
	if err := dog.Update(world); err != nil {
		t.Fatalf("dog.Update: %v", err)
	}
	if vx, vy := dog.Velocity(); vx != 0 || vy != 0 {
		t.Errorf("velocity = (%d,%d); want zero without a target", vx, vy)
	}
	if got := dog.State(); got != actors.Idle {
		t.Errorf("state = %v; want Idle without a target", got)
	}
}

func TestDogCompanionFacesItsMovement(t *testing.T) {
	dog := newTestDog(t)
	// Target far to the world +X, which projects to the south-east on screen.
	dog.SetTarget(func() (FollowTarget, bool) {
		minX, minY := dog.GetPositionMin()
		return stubTarget{x: minX + 400, y: minY, w: 24, h: 24}, true
	})

	world := newTestWorld()
	if err := dog.Update(world); err != nil {
		t.Fatalf("dog.Update: %v", err)
	}

	dir, ok := dog.Direction()
	if !ok {
		t.Fatal("facing not resolved; want a direction while walking")
	}
	if dir != animation.DirectionSE {
		t.Errorf("facing = %v; want %v for world +X motion", dir, animation.DirectionSE)
	}
}
