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

	// Body starts at (0,0), altitude=0.
	// DefaultIsoConfig origin is (0,0), so WorldToScreen(0,0,0) == (0,0).
	sx, sy := c.ScreenPosition()
	if sx != 0 || sy != 0 {
		t.Errorf("ScreenPosition at origin: want (0,0), got (%d,%d)", sx, sy)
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
	wantSX, wantSY := cfg.WorldToScreen(30, 40, 5)
	if sx != wantSX || sy != wantSY {
		t.Fatalf("ScreenPosition = (%d,%d); want (%d,%d)", sx, sy, wantSX, wantSY)
	}
}
