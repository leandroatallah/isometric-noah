package gamenpcs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find go.mod")
		}
		dir = parent
	}
}

func TestNewDogNPC(t *testing.T) {
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}

	dog, err := NewDogNPC(ctx, cfg, 120, 240, "dog_0")
	if err != nil {
		t.Fatalf("NewDogNPC error: %v", err)
	}
	if dog == nil {
		t.Fatal("NewDogNPC returned nil")
	}
	if got := dog.ID(); got != "dog_0" {
		t.Errorf("ID = %q; want dog_0", got)
	}
	if x, y := dog.GetPositionMin(); x != 120 || y != 240 {
		t.Errorf("position = (%d,%d); want (120,240)", x, y)
	}
	if got := dog.State(); got != actors.Idle {
		t.Errorf("state = %v; want Idle", got)
	}
	if dog.MovementModel() == nil {
		t.Error("dog movement model is nil; follow steering needs it")
	}
	if got := len(dog.Skills()); got != 0 {
		t.Errorf("dog skills = %d; want 0", got)
	}
	if dog.Image() == nil {
		t.Error("dog Image() = nil; want idle sprite")
	} else if b := dog.Image().Bounds(); b.Dx() != 32 || b.Dy() != 32 {
		t.Errorf("dog frame = %dx%d; want 32x32", b.Dx(), b.Dy())
	}
	start, stop := dog.FollowRanges()
	if start != DogFollowStartRange || stop != DogFollowStopRange {
		t.Errorf("follow ranges = (%v,%v); want (%d,%d)", start, stop,
			DogFollowStartRange, DogFollowStopRange)
	}
	if dog.Following() {
		t.Error("Following() = true at spawn; want false until the player is far")
	}

	// With no player registered the dog has nothing to follow and must stay at
	// its Tiled spawn position.
	world := newTestWorld()
	if err := dog.Update(world); err != nil {
		t.Fatalf("dog.Update error: %v", err)
	}
	if x, y := dog.GetPositionMin(); x != 120 || y != 240 {
		t.Errorf("position after update = (%d,%d); want (120,240)", x, y)
	}
}
