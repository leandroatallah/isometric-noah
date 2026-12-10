package isometric_test

import (
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isomath "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// TestIsoCharacter_MovesWithInput drives a real IsoCharacter through
// Character.Update with a scripted Right command. It guards the ActiveSkill
// dispatch contract: IsoMovementSkill must satisfy skill.ActiveSkill, otherwise
// Character.Update never calls HandleInput and the actor stays put.
func TestIsoCharacter_MovesWithInput(t *testing.T) {
	fsys := fstest.MapFS{}
	stateMap := map[string]animation.SpriteState{}
	spriteData := schemas.SpriteData{Assets: map[string]schemas.AssetData{}, FrameRate: 1}

	c, err := isoactor.NewIsoCharacter(
		nil, fsys, stateMap, spriteData,
		bodyphysics.NewRect(0, 0, 8, 8), nil, isomath.DefaultIsoConfig(),
	)
	if err != nil {
		t.Fatalf("NewIsoCharacter: %v", err)
	}
	c.SetID("player")
	c.SetMaxHealth(100)
	c.SetHealth(100)
	if err := c.SetSpeed(4); err != nil {
		t.Fatalf("SetSpeed: %v", err)
	}
	if err := c.SetMaxSpeed(4); err != nil {
		t.Fatalf("SetMaxSpeed: %v", err)
	}

	orig := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = orig })
	input.CommandsReader = func() input.PlayerCommands {
		return input.PlayerCommands{Right: true}
	}

	sp := space.NewSpace()
	sp.AddBody(c)

	startX, startY := c.GetPositionMin()
	for i := 0; i < 5; i++ {
		if err := c.Update(sp); err != nil {
			t.Fatalf("Update frame %d: %v", i, err)
		}
	}

	gotX, gotY := c.GetPositionMin()
	if gotX <= startX && gotY <= startY {
		t.Fatalf("character did not move: start=(%d,%d) end=(%d,%d)", startX, startY, gotX, gotY)
	}
}
