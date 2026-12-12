package isometric_test

import (
	"image"
	"math"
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

// bigDims keeps clampToPlayArea away from the test actor.
type bigDims struct{}

func (bigDims) GetTilemapWidth() int                     { return 100000 }
func (bigDims) GetTilemapHeight() int                    { return 100000 }
func (bigDims) GetCameraBounds() (image.Rectangle, bool) { return image.Rectangle{}, false }

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// groundDelta converts a screen-space displacement back into ground tiles using
// the inverse of the isometric projection's linear part.
func groundDelta(cfg isomath.IsoConfig, dsx, dsy float64) (float64, float64) {
	scale := cfg.ScaleOr1()
	diff := dsx / (float64(cfg.TileW) / 2 * scale) // col - row
	sum := dsy / (float64(cfg.TileH) / 2 * scale)  // col + row
	return (diff + sum) / 2, (sum - diff) / 2
}

// TestIsoCharacter_MovesOnScreenAxes drives a real IsoCharacter through
// Character.Update with each WASD command and checks the projected screen
// movement. The isometric projection must be foreshortened, not compensated:
// every direction covers the same ground distance per frame, which shows up as
// half the horizontal screen speed when walking up/down and sqrt(5/8) of it
// along the diagonal tile edges. This guards ActiveSkill dispatch, the
// ground-speed conversion, and the direct-velocity path through the movement
// model.
func TestIsoCharacter_MovesOnScreenAxes(t *testing.T) {
	const (
		screenSpeed = 4 // horizontal screen px/frame
		frames      = 12
	)
	cfg := isomath.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	groundSpeed := screenSpeed * math.Sqrt2 / (cfg.ScaleOr1() * float64(cfg.TileW))
	wantGround := groundSpeed * frames
	diagSpeed := screenSpeed * math.Sqrt(5.0/8.0)

	tests := []struct {
		name    string
		cmds    input.PlayerCommands
		wantSX  int
		wantSY  int
		wantMag float64
	}{
		{name: "up", cmds: input.PlayerCommands{Up: true}, wantSY: -1, wantMag: screenSpeed / 2},
		{name: "down", cmds: input.PlayerCommands{Down: true}, wantSY: 1, wantMag: screenSpeed / 2},
		{name: "left", cmds: input.PlayerCommands{Left: true}, wantSX: -1, wantMag: screenSpeed},
		{name: "right", cmds: input.PlayerCommands{Right: true}, wantSX: 1, wantMag: screenSpeed},
		{name: "up-right", cmds: input.PlayerCommands{Up: true, Right: true}, wantSX: 1, wantSY: -1, wantMag: diagSpeed},
		{name: "up-left", cmds: input.PlayerCommands{Up: true, Left: true}, wantSX: -1, wantSY: -1, wantMag: diagSpeed},
		{name: "down-right", cmds: input.PlayerCommands{Down: true, Right: true}, wantSX: 1, wantSY: 1, wantMag: diagSpeed},
		{name: "down-left", cmds: input.PlayerCommands{Down: true, Left: true}, wantSX: -1, wantSY: 1, wantMag: diagSpeed},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			stateMap := map[string]animation.SpriteState{}
			spriteData := schemas.SpriteData{Assets: map[string]schemas.AssetData{}, FrameRate: 1}

			c, err := isoactor.NewIsoCharacter(
				nil, fsys, stateMap, spriteData,
				bodyphysics.NewRect(0, 0, 8, 8), nil, cfg,
			)
			if err != nil {
				t.Fatalf("NewIsoCharacter: %v", err)
			}
			c.SetID("player")
			c.SetMaxHealth(100)
			c.SetHealth(100)
			if err := c.SetSpeed(screenSpeed); err != nil {
				t.Fatalf("SetSpeed: %v", err)
			}
			// The iso skill sets velocity directly and MaxSpeed 0 disables the
			// scalar world cap that would otherwise shorten screen-up vectors.
			if err := c.SetMaxSpeed(0); err != nil {
				t.Fatalf("SetMaxSpeed: %v", err)
			}
			// Start away from the play-area edges so clamping cannot skew the
			// measured direction.
			c.SetPosition(1000, 1000)

			orig := input.CommandsReader
			t.Cleanup(func() { input.CommandsReader = orig })
			input.CommandsReader = func() input.PlayerCommands { return tc.cmds }

			sp := space.NewSpace()
			sp.SetTilemapDimensionsProvider(bigDims{})
			sp.AddBody(c)

			sx0, sy0 := c.ScreenPosition()
			for i := 0; i < frames; i++ {
				if err := c.Update(sp); err != nil {
					t.Fatalf("Update frame %d: %v", i, err)
				}
			}
			sx1, sy1 := c.ScreenPosition()

			dx, dy := sx1-sx0, sy1-sy0
			if tc.wantSX != 0 && dx*tc.wantSX <= 0 {
				t.Fatalf("screen dx = %d; want sign %d", dx, tc.wantSX)
			}
			if tc.wantSY != 0 && dy*tc.wantSY <= 0 {
				t.Fatalf("screen dy = %d; want sign %d", dy, tc.wantSY)
			}

			distance := math.Hypot(float64(dx), float64(dy))
			if want := tc.wantMag * frames; math.Abs(distance-want) > 1.5 {
				t.Errorf("screen distance = %.1f; want ~%.1f", distance, want)
			}

			// The invariant: every direction covers the same ground distance.
			ga, gb := groundDelta(cfg, float64(dx), float64(dy))
			if got := math.Hypot(ga, gb); math.Abs(got-wantGround) > 0.05 {
				t.Errorf("ground distance = %.3f tiles; want ~%.3f", got, wantGround)
			}

			// The orthogonal axis must stay put for cardinal input (allow 2 px
			// of rounding). Diagonals follow a tile edge, whose screen slope is
			// TileH/TileW (0.5 for this 2:1 map).
			if tc.wantSX != 0 && tc.wantSY == 0 && absInt(dy) > 2 {
				t.Errorf("moved along X but drifted %d px vertically", dy)
			}
			if tc.wantSY != 0 && tc.wantSX == 0 && absInt(dx) > 2 {
				t.Errorf("moved along Y but drifted %d px horizontally", dx)
			}
			if tc.wantSX != 0 && tc.wantSY != 0 {
				wantSlope := 0.5 * float64(tc.wantSY) / float64(tc.wantSX)
				slope := float64(dy) / float64(dx)
				if math.Abs(slope-wantSlope) > 0.08 {
					t.Errorf("diagonal slope = %.3f; want %.3f (tile edge)", slope, wantSlope)
				}
			}
		})
	}
}
