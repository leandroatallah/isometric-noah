package gamenpcs

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func newTestCow(t *testing.T) *CowNPC {
	t.Helper()
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	cow, err := NewCowNPC(ctx, cfg, 120, 240, "cow_0")
	if err != nil {
		t.Fatalf("NewCowNPC: %v", err)
	}
	return cow
}

func TestNewCowNPC(t *testing.T) {
	cow := newTestCow(t)

	if got := cow.ID(); got != "cow_0" {
		t.Errorf("ID = %q; want cow_0", got)
	}
	if x, y := cow.GetPositionMin(); x != 120 || y != 240 {
		t.Errorf("position = (%d,%d); want (120,240)", x, y)
	}
	if got := cow.State(); got != actors.Idle {
		t.Errorf("state = %v; want Idle", got)
	}
	if cow.MovementModel() == nil {
		t.Error("movement model is nil; wander steering needs it")
	}
	if got := len(cow.Skills()); got != 0 {
		t.Errorf("skills = %d; want 0", got)
	}
	if cow.Moving() {
		t.Error("Moving() = true at spawn; want false while it rests")
	}
	if got := cow.WanderRadius(); got != CowWanderRadius {
		t.Errorf("radius = %v; want %v", got, CowWanderRadius)
	}
	if got := cow.WanderSpeed(); got != CowWanderSpeed {
		t.Errorf("speed = %v; want %v", got, CowWanderSpeed)
	}
	if cow.Image() == nil {
		t.Error("Image() = nil; want idle sprite")
	} else if b := cow.Image().Bounds(); b.Dx() != 32 || b.Dy() != 32 {
		t.Errorf("frame = %dx%d; want 32x32", b.Dx(), b.Dy())
	}
}

func TestCowNPCWandersAndRests(t *testing.T) {
	cow := newTestCow(t)
	cow.SetRandomSeed(1)

	world := newTestWorld()
	startX, startY := cow.GetPositionMin()

	var walked, rested bool
	for range 600 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("cow.Update: %v", err)
		}
		if cow.Moving() {
			walked = true
		} else {
			rested = true
		}
	}

	if !walked {
		t.Error("cow never walked in 600 frames")
	}
	if !rested {
		t.Error("cow never rested in 600 frames")
	}
	if x, y := cow.GetPositionMin(); x == startX && y == startY {
		t.Error("cow did not move from its spawn point")
	}
}

func TestCowNPCShowsWalkingState(t *testing.T) {
	cow := newTestCow(t)
	cow.SetRandomSeed(1)

	world := newTestWorld()
	var walking bool
	for range 600 {
		if err := cow.Update(world); err != nil {
			t.Fatalf("cow.Update: %v", err)
		}
		if cow.State() == actors.Walking {
			walking = true
			break
		}
	}
	if !walking {
		t.Error("state never became Walking; the motion must drive the animation")
	}
}

func TestCowNPCTurnsBackInsideItsPasture(t *testing.T) {
	cow := newTestCow(t)
	// Put the spawn anchor far to the west, past the pasture radius.
	minX, minY := cow.GetPositionMin()
	cow.home = image.Point{X: minX - 2000, Y: minY}

	sx, sy := cow.pickDirection()
	vx16, vy16 := screenVelocityToWorld(cow.cfg, sx, sy)
	dx, dy := cow.gapHome()
	if float64(dx)*float64(vx16)+float64(dy)*float64(vy16) <= 0 {
		t.Errorf("direction (%v,%v) does not head home; want motion toward (%v,%v)",
			vx16, vy16, dx, dy)
	}
}

func TestCowNPCPicksRandomDirections(t *testing.T) {
	cow := newTestCow(t)
	cow.SetRandomSeed(7)

	seen := map[[2]float64]bool{}
	for range 64 {
		sx, sy := cow.pickDirection()
		seen[[2]float64{sx, sy}] = true
	}
	if len(seen) < 3 {
		t.Errorf("distinct directions = %d in 64 picks; want a random walk", len(seen))
	}
}

func TestCowNPCSetWanderRadius(t *testing.T) {
	cow := newTestCow(t)

	cow.SetWanderRadius(96)
	if got := cow.WanderRadius(); got != 96 {
		t.Errorf("radius = %v; want 96", got)
	}

	for _, bad := range []float64{0, -40} {
		cow.SetWanderRadius(bad)
		if got := cow.WanderRadius(); got != CowWanderRadius {
			t.Errorf("SetWanderRadius(%v) left %v; want %v", bad, got, CowWanderRadius)
		}
	}
}

func TestCowSpriteSheetsMatchFrameCell(t *testing.T) {
	root := repoRoot(t)
	body, err := os.ReadFile(filepath.Join(root, "assets/entities/npcs/cow.json"))
	if err != nil {
		t.Fatalf("read cow.json: %v", err)
	}
	var data struct {
		Sprites schemas.SpriteData `json:"sprites"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("parse cow.json: %v", err)
	}

	const cell = 32
	if data.Sprites.BodyRect.Width != cell || data.Sprites.BodyRect.Height != cell {
		t.Fatalf("body_rect = %dx%d; want %dx%d",
			data.Sprites.BodyRect.Width, data.Sprites.BodyRect.Height, cell, cell)
	}

	for state, want := range map[string]int{"idle": 4, "walk": 6} {
		asset, ok := data.Sprites.Assets[state]
		if !ok {
			t.Fatalf("missing state %q", state)
		}
		checkCowSheet(t, root, state, asset.Path, cell, want)
		if len(asset.Directions) != 4 {
			t.Errorf("%s directions = %d; want 4 (e, se, ne, n)", state, len(asset.Directions))
		}
		for _, name := range []string{"e", "se", "ne", "n"} {
			dir, ok := asset.Directions[name]
			if !ok {
				t.Errorf("%s missing direction %q", state, name)
				continue
			}
			checkCowSheet(t, root, state+"/"+name, dir.Path, cell, want)
		}
	}
	for _, banned := range []string{"hurt", "die"} {
		if _, ok := data.Sprites.Assets[banned]; ok {
			t.Errorf("cow state %q must be removed", banned)
		}
	}
}

// checkCowSheet asserts that one sheet is cell-sized and holds want frames.
func checkCowSheet(t *testing.T, root, label, path string, cell, want int) {
	t.Helper()
	f, err := os.Open(filepath.Join(root, path))
	if err != nil {
		t.Fatalf("%s: open %s: %v", label, path, err)
	}
	cfg, _, err := image.DecodeConfig(f)
	f.Close()
	if err != nil {
		t.Fatalf("%s: decode %s: %v", label, path, err)
	}
	if cfg.Height != cell {
		t.Errorf("%s: sheet height = %d; want %d", label, cfg.Height, cell)
	}
	if cfg.Width%cell != 0 {
		t.Errorf("%s: sheet width = %d; not a multiple of %d", label, cfg.Width, cell)
	}
	if got := cfg.Width / cell; got != want {
		t.Errorf("%s: frames = %d; want %d", label, got, want)
	}
}

func TestInitIsometricNpcMapRetiresDogAndKeepsCow(t *testing.T) {
	root := repoRoot(t)
	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
	}
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}

	npcMap := InitIsometricNpcMap(ctx, cfg)
	if _, ok := npcMap[DogNpcType]; ok {
		t.Errorf("npc map still has a DOG factory; the dog is session-spawned")
	}
	factory, ok := npcMap[CowNpcType]
	if !ok {
		t.Fatalf("npc map has no factory for %q", CowNpcType)
	}
	if npc := factory(120, 240, "npc_0"); npc == nil {
		t.Errorf("COW factory returned nil")
	}
}
