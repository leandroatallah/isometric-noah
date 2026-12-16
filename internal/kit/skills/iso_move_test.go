package kitskills

import (
	"math"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/skill"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// mockIsoDirBody embeds mockEightDirBody; IsoMovementSkill sets velocity
// directly, and the embedded obstacle rect provides the velocity accessors.
type mockIsoDirBody struct {
	*mockEightDirBody
}

// IsoMovementSkill must satisfy skill.ActiveSkill so Character.Update dispatches
// HandleInput every frame. Without ActivationKey the skill silently receives no
// input and the actor never moves.
var _ skill.ActiveSkill = (*IsoMovementSkill)(nil)

func newMockIsoDirBody() *mockIsoDirBody {
	return &mockIsoDirBody{mockEightDirBody: newMockEightDirBody()}
}

// isoTestConfig is the demo farm projection: 256×128 tiles at Scale 0.25.
func isoTestConfig() isometrickit.IsoConfig {
	return isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
}

// projectedScreenDelta applies the linear part of the isometric projection to a
// world-space velocity, returning the screen displacement for one frame.
func projectedScreenDelta(cfg isometrickit.IsoConfig, vx16, vy16 int) (float64, float64) {
	wx := float64(vx16) / float64(fp16.To16(1))
	wy := float64(vy16) / float64(fp16.To16(1))
	scale := cfg.ScaleOr1()
	sx := (wx/float64(cfg.TileW) - wy/float64(cfg.TileH)) * float64(cfg.TileW) / 2 * scale
	sy := (wx/float64(cfg.TileW) + wy/float64(cfg.TileH)) * float64(cfg.TileH) / 2 * scale
	return sx, sy
}

func TestIsoMovementSkill_New(t *testing.T) {
	s := NewIsoMovementSkill()
	if s == nil {
		t.Fatal("NewIsoMovementSkill returned nil")
	}
	if s.State() != skill.StateReady {
		t.Errorf("expected StateReady; got %s", s.State())
	}
}

// TestIsoMovementSkill_ScreenDirections verifies that every WASD combination
// produces a screen displacement with the requested direction and the
// isometric speed ratio: the tuned pace applies to the horizontal axis,
// vertical motion is half of it (foreshortened), and the tile-line diagonals
// are sqrt(5/8) of it.
func TestIsoMovementSkill_ScreenDirections(t *testing.T) {
	const speed = 4 // horizontal-axis screen px/frame

	// Diagonal pairs follow the tile edges: (aspect,-1)/norm for up-right,
	// (-1,-1/aspect)/norm up-left, (1,1/aspect)/norm down-right, and
	// (-aspect,1)/norm down-left (aspect = 2 here).
	tile := 1 / math.Hypot(2, 1)
	half := float64(speed) / 2
	diag := float64(speed) * math.Sqrt(5.0/8.0)
	tests := []struct {
		name    string
		cmds    input.PlayerCommands
		want    [2]float64 // unit screen direction
		wantMag float64
	}{
		{name: "up", cmds: input.PlayerCommands{Up: true}, want: [2]float64{0, -1}, wantMag: half},
		{name: "down", cmds: input.PlayerCommands{Down: true}, want: [2]float64{0, 1}, wantMag: half},
		{name: "left", cmds: input.PlayerCommands{Left: true}, want: [2]float64{-1, 0}, wantMag: speed},
		{name: "right", cmds: input.PlayerCommands{Right: true}, want: [2]float64{1, 0}, wantMag: speed},
		{name: "up-right", cmds: input.PlayerCommands{Up: true, Right: true}, want: [2]float64{2 * tile, -tile}, wantMag: diag},
		{name: "up-left", cmds: input.PlayerCommands{Up: true, Left: true}, want: [2]float64{-2 * tile, -tile}, wantMag: diag},
		{name: "down-right", cmds: input.PlayerCommands{Down: true, Right: true}, want: [2]float64{2 * tile, tile}, wantMag: diag},
		{name: "down-left", cmds: input.PlayerCommands{Down: true, Left: true}, want: [2]float64{-2 * tile, tile}, wantMag: diag},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actor := newMockIsoDirBody()
			actor.SetSpeed(speed)
			model := physicsmovement.NewBeatEmUpMovementModel(nil)

			restore := input.CommandsReader
			t.Cleanup(func() { input.CommandsReader = restore })
			input.CommandsReader = func() input.PlayerCommands { return tc.cmds }

			s := NewIsoMovementSkill()
			s.SetProjection(256, 128, 0.25)
			s.HandleInput(actor, model, nil)

			vx16, vy16 := actor.Velocity()
			sx, sy := projectedScreenDelta(isoTestConfig(), vx16, vy16)

			magnitude := math.Hypot(sx, sy)
			if math.Abs(magnitude-tc.wantMag) > 0.05 {
				t.Fatalf("screen speed = %.3f; want %.3f (delta %.3f,%.3f)",
					magnitude, tc.wantMag, sx, sy)
			}

			gotX, gotY := sx/magnitude, sy/magnitude
			if math.Abs(gotX-tc.want[0]) > 0.01 || math.Abs(gotY-tc.want[1]) > 0.01 {
				t.Errorf("screen direction = (%.3f,%.3f); want (%.3f,%.3f)",
					gotX, gotY, tc.want[0], tc.want[1])
			}
		})
	}
}

// TestIsoMovementSkill_CardinalWorldVelocity pins the exact world vectors for
// cardinal input so regressions in the ground-speed conversion are obvious.
// Body Speed 4 is a horizontal screen pace, so horizontal input is (16,-8)
// world px/frame and vertical input is half of that on each axis.
func TestIsoMovementSkill_CardinalWorldVelocity(t *testing.T) {
	const speed = 4

	tests := []struct {
		name string
		cmds input.PlayerCommands
		wx   int
		wy   int
	}{
		{name: "up", cmds: input.PlayerCommands{Up: true}, wx: -16, wy: -8},
		{name: "down", cmds: input.PlayerCommands{Down: true}, wx: 16, wy: 8},
		{name: "left", cmds: input.PlayerCommands{Left: true}, wx: -16, wy: 8},
		{name: "right", cmds: input.PlayerCommands{Right: true}, wx: 16, wy: -8},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actor := newMockIsoDirBody()
			actor.SetSpeed(speed)
			model := physicsmovement.NewBeatEmUpMovementModel(nil)

			restore := input.CommandsReader
			t.Cleanup(func() { input.CommandsReader = restore })
			input.CommandsReader = func() input.PlayerCommands { return tc.cmds }

			s := NewIsoMovementSkill()
			s.SetProjection(256, 128, 0.25)
			s.HandleInput(actor, model, nil)

			vx16, vy16 := actor.Velocity()
			if want := tc.wx * fp16.To16(1); vx16 != want {
				t.Errorf("vx16 = %d; want %d", vx16, want)
			}
			if want := tc.wy * fp16.To16(1); vy16 != want {
				t.Errorf("vy16 = %d; want %d", vy16, want)
			}
		})
	}
}

// TestIsoMovementSkill_DiagonalsFollowTileLines verifies diagonal key pairs
// produce a velocity on a single world axis, i.e. parallel to the diamond tile
// edges, rather than a 45° screen diagonal.
func TestIsoMovementSkill_DiagonalsFollowTileLines(t *testing.T) {
	tests := []struct {
		name string
		cmds input.PlayerCommands
	}{
		{name: "up-right", cmds: input.PlayerCommands{Up: true, Right: true}},
		{name: "up-left", cmds: input.PlayerCommands{Up: true, Left: true}},
		{name: "down-right", cmds: input.PlayerCommands{Down: true, Right: true}},
		{name: "down-left", cmds: input.PlayerCommands{Down: true, Left: true}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actor := newMockIsoDirBody()
			actor.SetSpeed(4)
			model := physicsmovement.NewBeatEmUpMovementModel(nil)

			restore := input.CommandsReader
			t.Cleanup(func() { input.CommandsReader = restore })
			input.CommandsReader = func() input.PlayerCommands { return tc.cmds }

			s := NewIsoMovementSkill()
			s.SetProjection(256, 128, 0.25)
			s.HandleInput(actor, model, nil)

			vx16, vy16 := actor.Velocity()
			if vx16 != 0 && vy16 != 0 {
				t.Errorf("velocity = (%d,%d); want one axis zero (tile line)", vx16, vy16)
			}
			if vx16 == 0 && vy16 == 0 {
				t.Error("diagonal input produced zero velocity")
			}
		})
	}
}

// TestIsoMovementSkill_ScreenSpeedOverride verifies the fractional screen-speed
// override used by the demo, and that clearing it restores the body Speed. The
// value is a horizontal-axis pace: right matches it exactly, up is half.
func TestIsoMovementSkill_ScreenSpeedOverride(t *testing.T) {
	const override = 1.75

	newSkillWithInput := func(cmds input.PlayerCommands) (*IsoMovementSkill, *mockIsoDirBody, physicsmovement.MovementModel) {
		actor := newMockIsoDirBody()
		actor.SetSpeed(4)
		model := physicsmovement.NewBeatEmUpMovementModel(nil)
		input.CommandsReader = func() input.PlayerCommands { return cmds }
		s := NewIsoMovementSkill()
		s.SetProjection(256, 128, 0.25)
		return s, actor, model
	}

	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })

	screenSpeed := func(t *testing.T, s *IsoMovementSkill, actor *mockIsoDirBody, model physicsmovement.MovementModel) float64 {
		t.Helper()
		s.HandleInput(actor, model, nil)
		vx16, vy16 := actor.Velocity()
		sx, sy := projectedScreenDelta(isoTestConfig(), vx16, vy16)
		return math.Hypot(sx, sy)
	}

	// Horizontal: the override is applied verbatim.
	s, actor, model := newSkillWithInput(input.PlayerCommands{Right: true})
	s.SetScreenSpeed(override)
	if got := screenSpeed(t, s, actor, model); math.Abs(got-override) > 0.02 {
		t.Errorf("horizontal screen speed = %.3f; want %.2f", got, override)
	}

	s.SetScreenSpeed(0)
	if got := screenSpeed(t, s, actor, model); math.Abs(got-4) > 0.02 {
		t.Errorf("restored horizontal screen speed = %.3f; want 4", got)
	}

	// Vertical: foreshortened to half the horizontal pace.
	s, actor, model = newSkillWithInput(input.PlayerCommands{Up: true})
	s.SetScreenSpeed(override)
	if got := screenSpeed(t, s, actor, model); math.Abs(got-override/2) > 0.02 {
		t.Errorf("vertical screen speed = %.3f; want %.3f", got, override/2)
	}

	s.SetScreenSpeed(0)
	if got := screenSpeed(t, s, actor, model); math.Abs(got-2) > 0.02 {
		t.Errorf("restored vertical screen speed = %.3f; want 2", got)
	}
}

// runIsoSkill drives a mock body with the given commands and returns the
// projected screen displacement for one frame.
func runIsoSkill(t *testing.T, cmds input.PlayerCommands, speed, factor float64) (float64, float64) {
	t.Helper()

	actor := newMockIsoDirBody()
	actor.SetSpeed(int(speed))
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = func() input.PlayerCommands { return cmds }

	s := NewIsoMovementSkill()
	s.SetProjection(256, 128, 0.25)
	s.SetVerticalSpeedFactor(factor)
	s.HandleInput(actor, model, nil)

	vx16, vy16 := actor.Velocity()
	return projectedScreenDelta(isoTestConfig(), vx16, vy16)
}

// TestIsoMovementSkill_VerticalSpeedFactor verifies the tunable horizontal/
// vertical ratio. Factor 1 is equal screen speed; lower values slow vertical
// motion without changing any screen direction.
func TestIsoMovementSkill_VerticalSpeedFactor(t *testing.T) {
	const speed = 4

	tests := []struct {
		name     string
		factor   float64
		cmds     input.PlayerCommands
		wantMag  float64
		wantDirX float64
		wantDirY float64
	}{
		{name: "equal up", factor: 1, cmds: input.PlayerCommands{Up: true}, wantMag: speed, wantDirX: 0, wantDirY: -1},
		{name: "equal right", factor: 1, cmds: input.PlayerCommands{Right: true}, wantMag: speed, wantDirX: 1, wantDirY: 0},
		{name: "damped up", factor: 0.8, cmds: input.PlayerCommands{Up: true}, wantMag: speed * 0.8, wantDirY: -1},
		{name: "horizontal unaffected", factor: 0.8, cmds: input.PlayerCommands{Right: true}, wantMag: speed, wantDirX: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sx, sy := runIsoSkill(t, tc.cmds, speed, tc.factor)
			mag := math.Hypot(sx, sy)
			if math.Abs(mag-tc.wantMag) > 0.02 {
				t.Fatalf("screen speed = %.3f; want %.3f", mag, tc.wantMag)
			}
			if tc.wantMag == 0 {
				return
			}
			if math.Abs(sx/mag-tc.wantDirX) > 0.01 || math.Abs(sy/mag-tc.wantDirY) > 0.01 {
				t.Errorf("screen direction = (%.3f,%.3f); want (%.1f,%.1f)",
					sx/mag, sy/mag, tc.wantDirX, tc.wantDirY)
			}
		})
	}

	// The factor must not skew diagonal movement off the tile line.
	sx, sy := runIsoSkill(t, input.PlayerCommands{Up: true, Right: true}, speed, 0.8)
	if slope := math.Abs(sy / sx); math.Abs(slope-0.5) > 0.01 {
		t.Errorf("diagonal slope = %.3f; want 0.5 (tile edge)", slope)
	}
}

func TestIsoMovementSkill_OppositeKeysDecelerate(t *testing.T) {
	tests := []struct {
		name string
		cmds input.PlayerCommands
	}{
		{name: "up+down", cmds: input.PlayerCommands{Up: true, Down: true}},
		{name: "left+right", cmds: input.PlayerCommands{Left: true, Right: true}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actor := newMockIsoDirBody()
			actor.SetSpeed(4)
			preVX, preVY := fp16.To16(5), fp16.To16(-3)
			actor.SetVelocity(preVX, preVY)
			model := physicsmovement.NewBeatEmUpMovementModel(nil)

			restore := input.CommandsReader
			t.Cleanup(func() { input.CommandsReader = restore })
			input.CommandsReader = func() input.PlayerCommands { return tc.cmds }

			s := NewIsoMovementSkill()
			s.SetProjection(256, 128, 0.25)
			s.HandleInput(actor, model, nil)

			// Cancelling input must not set a new direction; velocity should
			// decay quickly instead of gliding for seconds.
			vx16, vy16 := actor.Velocity()
			if absInt(vx16) >= absInt(preVX) || absInt(vy16) >= absInt(preVY) {
				t.Errorf("velocity = (%d,%d); want magnitude below (%d,%d)",
					vx16, vy16, preVX, preVY)
			}
			if vx16 < 0 || vy16 > 0 {
				t.Errorf("velocity = (%d,%d); sign flipped while decelerating", vx16, vy16)
			}
		})
	}
}

func TestIsoMovementSkill_ImmobileZeroesVelocity(t *testing.T) {
	actor := newMockIsoDirBody()
	actor.SetSpeed(4)
	actor.SetImmobile(true)
	actor.SetVelocity(fp16.To16(5), fp16.To16(3))
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = func() input.PlayerCommands {
		return input.PlayerCommands{Up: true}
	}

	s := NewIsoMovementSkill()
	s.HandleInput(actor, model, nil)

	vx16, vy16 := actor.Velocity()
	if vx16 != 0 || vy16 != 0 {
		t.Errorf("expected zeroed velocity; got (%d,%d)", vx16, vy16)
	}
	ax, ay := actor.Acceleration()
	if ax != 0 || ay != 0 {
		t.Errorf("expected zeroed acceleration; got (%d,%d)", ax, ay)
	}
}

func TestIsoMovementSkill_BlockedLeavesVelocity(t *testing.T) {
	actor := newMockIsoDirBody()
	actor.SetSpeed(4)
	actor.SetVelocity(fp16.To16(7), fp16.To16(4))
	model := physicsmovement.NewBeatEmUpMovementModel(&mockPlayerMovementBlocker{blocked: true})

	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = func() input.PlayerCommands {
		return input.PlayerCommands{Up: true}
	}

	s := NewIsoMovementSkill()
	s.HandleInput(actor, model, nil)

	vx16, vy16 := actor.Velocity()
	if vx16 != fp16.To16(7) || vy16 != fp16.To16(4) {
		t.Errorf("velocity = (%d,%d); want unchanged (%d,%d)",
			vx16, vy16, fp16.To16(7), fp16.To16(4))
	}
}

// TestIsoMovementSkill_NoInputDecaysToZero ensures the stop factor eventually
// zeroes velocity instead of leaving sub-pixel drift forever.
func TestIsoMovementSkill_NoInputDecaysToZero(t *testing.T) {
	actor := newMockIsoDirBody()
	actor.SetSpeed(4)
	actor.SetVelocity(fp16.To16(36), fp16.To16(-36))
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = func() input.PlayerCommands { return input.PlayerCommands{} }

	s := NewIsoMovementSkill()
	s.SetProjection(256, 128, 0.25)

	const frames = 30
	for i := 0; i < frames; i++ {
		s.HandleInput(actor, model, nil)
	}
	vx16, vy16 := actor.Velocity()
	if vx16 != 0 || vy16 != 0 {
		t.Errorf("velocity after %d idle frames = (%d,%d); want (0,0)", frames, vx16, vy16)
	}
}

func TestIsoMovementSkill_RootedSuppressesTranslationButUpdatesFacing(t *testing.T) {
	actor := newMockIsoDirBody()
	actor.SetSpeed(4)
	actor.SetVelocity(fp16.To16(5), fp16.To16(3))
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	cmds := input.PlayerCommands{Right: true}
	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = func() input.PlayerCommands { return cmds }

	s := NewIsoMovementSkill()
	s.SetProjection(256, 128, 0.25)
	rooted := true
	s.SetRootedSource(func() bool { return rooted })

	s.HandleInput(actor, model, nil)
	vx16, vy16 := actor.Velocity()
	if vx16 != 0 || vy16 != 0 {
		t.Errorf("rooted velocity = (%d,%d); want (0,0)", vx16, vy16)
	}
	if ax, ay := actor.Acceleration(); ax != 0 || ay != 0 {
		t.Errorf("rooted acceleration = (%d,%d); want (0,0)", ax, ay)
	}
	dir, ok := s.InputFacing()
	if !ok || dir != animation.DirectionE {
		t.Errorf("rooted facing = (%v,%v); want (E,true)", dir, ok)
	}

	// Changing movement direction while rooted keeps translation stopped but
	// rotates the stored facing so the actor can aim in place.
	cmds = input.PlayerCommands{Up: true}
	s.HandleInput(actor, model, nil)
	if vx16, vy16 = actor.Velocity(); vx16 != 0 || vy16 != 0 {
		t.Errorf("rooted up velocity = (%d,%d); want (0,0)", vx16, vy16)
	}
	dir, ok = s.InputFacing()
	if !ok || dir != animation.DirectionN {
		t.Errorf("rooted facing after up = (%v,%v); want (N,true)", dir, ok)
	}

	// Releasing the root resumes movement.
	rooted = false
	s.HandleInput(actor, model, nil)
	if vx16, vy16 = actor.Velocity(); vx16 == 0 && vy16 == 0 {
		t.Error("released root left velocity at zero; want movement to resume")
	}
}

func TestIsoMovementSkill_Update_NoOp(t *testing.T) {
	actor := newMockIsoDirBody()
	model := physicsmovement.NewBeatEmUpMovementModel(nil)
	s := NewIsoMovementSkill()
	preState := s.State()

	s.Update(actor, model)

	if s.State() != preState {
		t.Errorf("state changed during Update: %s → %s", preState, s.State())
	}
	if actor.onMoveLeftCalls+actor.onMoveRightCalls+actor.onMoveUpCalls+actor.onMoveDownCalls != 0 {
		t.Errorf("unexpected OnMove* calls during Update")
	}
}
