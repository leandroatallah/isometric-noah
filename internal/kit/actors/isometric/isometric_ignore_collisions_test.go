package isometric_test

import (
	"testing"
	"testing/fstest"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isomath "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func TestIsoCharacter_IgnoreCollisionsDebugFlag(t *testing.T) {
	tests := []struct {
		name       string
		actorID    string
		flag       bool
		wantPassed bool
	}{
		{name: "player passes through wall when flag enabled", actorID: "player", flag: true, wantPassed: true},
		{name: "player blocked when flag disabled", actorID: "player", flag: false, wantPassed: false},
		{name: "non-player still blocked when flag enabled", actorID: "npc", flag: true, wantPassed: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oldCfg := *config.Get()
			t.Cleanup(func() { config.Set(&oldCfg) })
			config.Set(&config.AppConfig{
				ScreenWidth:      320,
				ScreenHeight:     240,
				IgnoreCollisions: tc.flag,
				Physics:          config.PhysicsConfig{SpeedMultiplier: 1},
			})

			stateMap := map[string]animation.SpriteState{}
			spriteData := schemas.SpriteData{Assets: map[string]schemas.AssetData{}, FrameRate: 1}
			c, err := isoactor.NewIsoCharacter(
				nil, fstest.MapFS{}, stateMap, spriteData,
				bodyphysics.NewRect(0, 0, 8, 8), nil,
				isomath.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25},
			)
			if err != nil {
				t.Fatalf("NewIsoCharacter: %v", err)
			}
			c.SetID(tc.actorID)
			c.SetMaxHealth(100)
			c.SetHealth(100)
			if err := c.SetSpeed(4); err != nil {
				t.Fatalf("SetSpeed: %v", err)
			}
			if err := c.SetMaxSpeed(0); err != nil {
				t.Fatalf("SetMaxSpeed: %v", err)
			}
			c.SetPosition(100, 100)

			const wallX = 112
			wall := bodyphysics.NewObstacleRect(bodyphysics.NewRect(0, 0, 40, 120))
			wall.SetID("wall")
			wall.SetIsObstructive(true)
			wall.SetPosition(wallX, 40)
			wall.AddCollisionBodies()

			sp := space.NewSpace()
			sp.SetTilemapDimensionsProvider(bigDims{})
			sp.AddBody(c)
			sp.AddBody(wall)

			orig := input.CommandsReader
			t.Cleanup(func() { input.CommandsReader = orig })
			input.CommandsReader = func() input.PlayerCommands {
				return input.PlayerCommands{Right: true}
			}

			for frame := range 4 {
				if err := c.Update(sp); err != nil {
					t.Fatalf("Update frame %d: %v", frame, err)
				}
			}

			x, _ := c.GetPositionMin()
			if tc.wantPassed && x <= wallX {
				t.Errorf("player x = %d; want past wall at x=%d", x, wallX)
			}
			if !tc.wantPassed && x > wallX-8 {
				t.Errorf("actor x = %d; want blocked at or before x=%d", x, wallX-8)
			}
		})
	}
}
