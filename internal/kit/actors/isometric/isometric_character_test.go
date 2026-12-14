package isometric_test

import (
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isomath "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	kitskills "github.com/boilerplate/ebiten-template/internal/kit/skills"
)

// newIsoFixtures returns the minimal valid arguments for NewIsoCharacter.
// Mirrors the fixture pattern from kit/actors/beatemup tests.
func newIsoFixtures() (fstest.MapFS, map[string]animation.SpriteState, schemas.SpriteData, *bodyphysics.Rect) {
	fsys := fstest.MapFS{}
	stateMap := map[string]animation.SpriteState{}
	spriteData := schemas.SpriteData{
		Assets:          map[string]schemas.AssetData{},
		FrameRate:       1,
		FacingDirection: 0,
	}
	bodyRect := bodyphysics.NewRect(0, 0, 8, 8)
	return fsys, stateMap, spriteData, bodyRect
}

// Compile-time interface satisfaction check.
var _ isoactor.IsoActorEntity = (*isoactor.IsoCharacter)(nil)

func TestNewIsoCharacter_ReturnsNonNil(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, isomath.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewIsoCharacter returned error: %v", err)
	}
	if c == nil {
		t.Fatal("NewIsoCharacter returned nil")
	}
	if c.Character == nil {
		t.Error("embedded *actors.Character is nil")
	}
}

func TestNewIsoCharacter_OwnsBeatEmUpMovementModel(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, isomath.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	model := c.MovementModel()
	if _, ok := model.(*physicsmovement.BeatEmUpMovementModel); !ok {
		t.Errorf("expected *BeatEmUpMovementModel, got %T", model)
	}
}

func TestNewIsoCharacter_HasIsoMovementSkill(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, isomath.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	skills := c.Skills()
	found := false
	for _, s := range skills {
		if _, ok := s.(*kitskills.IsoMovementSkill); ok {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("IsoMovementSkill not registered; got skills: %v", skills)
	}
}

func TestNewIsoCharacter_ScreenPosition_AtOrigin(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()
	cfg := isomath.DefaultIsoConfig()

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Body starts at (0,0); ScreenPosition projects the foot anchor
	// (bottom-center), which for the 8x8 fixture is (4,8).
	wantSX, wantSY := cfg.WorldToScreen(4, 8, 0)
	sx, sy := c.ScreenPosition()
	if sx != wantSX || sy != wantSY {
		t.Errorf("ScreenPosition at origin: want (%d,%d), got (%d,%d)", wantSX, wantSY, sx, sy)
	}
}

// TestNewIsoCharacter_ScreenPositionF_SubPixel guards smooth scrolling: the
// fractional projection must keep the 1/16-px world position instead of
// truncating it, so diagonal motion does not quantize into uneven steps.
func TestNewIsoCharacter_ScreenPositionF_SubPixel(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()
	cfg := isomath.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 10.5 world px: the half-pixel must survive projection.
	c.SetPosition16(fp16.To16(10)+8, fp16.To16(20)+8)

	sx, sy := c.ScreenPositionF()
	// Foot anchor: +4 half-width, +8 full height.
	wantX, wantY := cfg.WorldToScreenF(14.5, 28.5, 0)
	if sx != wantX || sy != wantY {
		t.Fatalf("ScreenPositionF = (%.4f,%.4f); want (%.4f,%.4f)", sx, sy, wantX, wantY)
	}
}

func TestNewIsoCharacter_DefaultState(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, isomath.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Default state must be Idle (matches all other character archetypes).
	if c.State() != actors.Idle {
		t.Errorf("expected default state Idle; got %v", c.State())
	}
}

// TestNewIsoCharacter_WiresMovementTransitions guards the walk/idle animation
// path: the isometric actor reuses the beat-em-up movement model, so it must
// also install that model's state transitions or Noah would slide while idling.
func TestNewIsoCharacter_WiresMovementTransitions(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, isomath.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.MovementTransitionHandler == nil {
		t.Fatal("MovementTransitionHandler is nil")
	}

	c.SetVelocity(100, 0)
	c.MovementTransitionHandler(c.Character)
	if c.State() != actors.Walking {
		t.Errorf("moving state = %v; want Walking", c.State())
	}

	c.SetVelocity(0, 0)
	c.MovementTransitionHandler(c.Character)
	if c.State() != actors.Idle {
		t.Errorf("stopped state = %v; want Idle", c.State())
	}
}

func TestNewIsoCharacter_ScreenPosition_AppliesAltitudeOnce(t *testing.T) {
	fsys, stateMap, spriteData, bodyRect := newIsoFixtures()
	cfg := isomath.DefaultIsoConfig()

	c, err := isoactor.NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c.SetPosition16(fp16.To16(30), fp16.To16(40))
	c.SetAltitude(5)

	sx, sy := c.ScreenPosition()
	// Foot anchor is body position + half width, full height (8x8 fixture).
	wantSX, wantSY := cfg.WorldToScreen(34, 48, 5)
	if sx != wantSX || sy != wantSY {
		t.Fatalf("ScreenPosition = (%d,%d); want (%d,%d)", sx, sy, wantSX, wantSY)
	}
}
