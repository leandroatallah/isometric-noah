package kitskills

import (
	"math"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/skill"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	kitcombatprojectile "github.com/boilerplate/ebiten-template/internal/kit/combat/projectile"
	"github.com/hajimehoshi/ebiten/v2"
)

type mockThrowActor struct {
	*mockIsoDirBody
	dir         animation.Direction8
	dirResolved bool
}

func (m *mockThrowActor) Direction() (animation.Direction8, bool) {
	return m.dir, m.dirResolved
}

func newMockThrowActor(dir animation.Direction8, resolved bool) *mockThrowActor {
	return &mockThrowActor{
		mockIsoDirBody: newMockIsoDirBody(),
		dir:            dir,
		dirResolved:    resolved,
	}
}

type throwSpawnCall struct {
	projectileType string
	x16, y16       int
	vx16, vy16     int
	damage         int
	owner          interface{}
}

type mockThrowSpawner struct {
	calls []throwSpawnCall
}

func (m *mockThrowSpawner) SpawnProjectile(projectileType string, x16, y16, vx16, vy16, damage int, owner interface{}) {
	m.calls = append(m.calls, throwSpawnCall{
		projectileType: projectileType,
		x16:            x16,
		y16:            y16,
		vx16:           vx16,
		vy16:           vy16,
		damage:         damage,
		owner:          owner,
	})
}

func withThrowTPS(t *testing.T) {
	t.Helper()
	prev := ebiten.TPS()
	ebiten.SetTPS(60)
	t.Cleanup(func() {
		if prev > 0 {
			ebiten.SetTPS(prev)
		} else {
			ebiten.SetTPS(ebiten.DefaultTPS)
		}
	})
}

func withThrowCommands(t *testing.T, get func() input.PlayerCommands) {
	t.Helper()
	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = get
}

var _ skill.ActiveSkill = (*IsoThrowSkill)(nil)

func TestIsoThrowSkill_NewAndAccessors(t *testing.T) {
	s := NewIsoThrowSkill(nil)
	if s == nil {
		t.Fatal("NewIsoThrowSkill returned nil")
	}
	if s.State() != skill.StateReady {
		t.Errorf("state = %s; want ready", s.State())
	}
	if got := s.ActivationKey(); got != ebiten.KeyX {
		t.Errorf("ActivationKey = %v; want KeyX", got)
	}
	if s.IsActive() || s.IsCharging() {
		t.Error("new throw skill must not be charging")
	}
	if got := s.ChargeRatio(); got != 0 {
		t.Errorf("ChargeRatio = %v; want 0", got)
	}
	if got := s.HoldFrames(); got != 0 {
		t.Errorf("HoldFrames = %v; want 0", got)
	}
	// SetProjection with non-positive geometry falls back safely.
	s.SetProjection(0, -1, 0)
	if wx, wy := s.directionWorld(animation.DirectionSE); wx != 1 || wy != 0 {
		t.Errorf("fallback projection direction = (%.1f,%.1f); want (1,0)", wx, wy)
	}
}

func TestThrowTilesForFrames_MappingAndClamps(t *testing.T) {
	tests := []struct {
		name   string
		frames int
		tps    int
		want   float64
	}{
		{name: "zero hold clamps to minimum", frames: 0, tps: 60, want: 0.5},
		{name: "below minimum clamps to min", frames: 8, tps: 60, want: 0.5},
		{name: "minimum hold is min tiles", frames: 9, tps: 60, want: 0.5},
		{name: "maximum hold is 2 tiles", frames: 42, tps: 60, want: 2},
		{name: "above maximum clamps to 2 tiles", frames: 200, tps: 60, want: 2},
		{name: "midpoint maps to 1.25 tiles", frames: 85, tps: 200, want: 1.25},
		{name: "zero tps uses fallback 60", frames: 42, tps: 0, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ThrowTilesForFrames(tt.frames, tt.tps)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("ThrowTilesForFrames(%d,%d) = %v; want %v", tt.frames, tt.tps, got, tt.want)
			}
		})
	}
}

func TestThrowChargeRatioForFrames(t *testing.T) {
	tests := []struct {
		frames int
		tps    int
		want   float64
	}{
		{0, 60, 0},
		{9, 60, 0},
		{85, 200, 0.5},
		{42, 60, 1},
		{120, 60, 1},
	}
	for _, tt := range tests {
		got := ThrowChargeRatioForFrames(tt.frames, tt.tps)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("ThrowChargeRatioForFrames(%d,%d) = %v; want %v", tt.frames, tt.tps, got, tt.want)
		}
	}
}

func TestIsoThrowSkill_DirectionWorldMatchesProjection(t *testing.T) {
	s := NewIsoThrowSkill(nil)
	s.SetProjection(256, 128, 0.25)
	cfg := isoTestConfig()

	tests := []struct {
		dir animation.Direction8
		wx  float64
		wy  float64
	}{
		{animation.DirectionSE, 256, 0},
		{animation.DirectionS, 256, 128},
		{animation.DirectionSW, 0, 128},
		{animation.DirectionW, -256, 128},
		{animation.DirectionNW, -256, 0},
		{animation.DirectionN, -256, -128},
		{animation.DirectionNE, 0, -128},
		{animation.DirectionE, 256, -128},
	}

	for _, tt := range tests {
		t.Run(tt.dir.String(), func(t *testing.T) {
			wx, wy := s.directionWorld(tt.dir)
			if wx != tt.wx || wy != tt.wy {
				t.Errorf("directionWorld(%v) = (%.0f,%.0f); want (%.0f,%.0f)", tt.dir, wx, wy, tt.wx, tt.wy)
			}
			// The projected screen vector must snap back to the same facing.
			sx, sy := cfg.ScreenVectorFromWorld(wx, wy)
			gotDir, ok := animation.Direction8FromScreenVector(sx, sy)
			if !ok || gotDir != tt.dir {
				t.Errorf("projection of %v = (%.1f,%.1f) -> %v (ok=%v); want %v", tt.dir, sx, sy, gotDir, ok, tt.dir)
			}
		})
	}
}

func TestIsoThrowSkill_ReleaseBelowMinHoldCancels(t *testing.T) {
	withThrowTPS(t)

	actor := newMockThrowActor(animation.DirectionSE, true)
	actor.SetPosition(100, 50)
	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	s.SetProjection(256, 128, 0.25)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	shoot := false
	withThrowCommands(t, func() input.PlayerCommands {
		return input.PlayerCommands{Shoot: shoot}
	})

	// Idle frame: nothing happens.
	s.HandleInput(actor, model, nil)
	if s.IsActive() || len(spawner.calls) != 0 {
		t.Fatalf("idle frame: active=%v calls=%d; want false/0", s.IsActive(), len(spawner.calls))
	}

	// Hold one frame below the 9-frame minimum at 60 TPS, then release: cancel.
	shoot = true
	for i := 0; i < ThrowMinHoldFrames(60)-1; i++ {
		s.HandleInput(actor, model, nil)
	}
	if !s.IsCharging() || !s.IsActive() {
		t.Fatal("press frame must start charging")
	}
	if got := s.HoldFrames(); got != ThrowMinHoldFrames(60)-1 {
		t.Errorf("HoldFrames = %d; want %d", got, ThrowMinHoldFrames(60)-1)
	}
	if len(spawner.calls) != 0 {
		t.Fatalf("press frame spawned %d rocks; want 0", len(spawner.calls))
	}
	shoot = false
	s.HandleInput(actor, model, nil)
	if s.IsCharging() {
		t.Error("release frame must stop charging")
	}
	if len(spawner.calls) != 0 {
		t.Fatalf("early release spawned %d rocks; want 0", len(spawner.calls))
	}
	if s.CooldownRemaining() != 0 {
		t.Errorf("canceled throw started cooldown = %d; want 0", s.CooldownRemaining())
	}
	if s.ReleaseRootRemaining() != 0 {
		t.Errorf("canceled throw rooted movement = %d; want 0", s.ReleaseRootRemaining())
	}

	// Exactly ThrowMinHoldFrames frames launches at minimum range.
	shoot = true
	for i := 0; i < ThrowMinHoldFrames(60); i++ {
		s.HandleInput(actor, model, nil)
	}
	shoot = false
	s.HandleInput(actor, model, nil)
	if s.IsCharging() {
		t.Error("release frame must stop charging")
	}
	if len(spawner.calls) != 1 {
		t.Fatalf("release spawned %d rocks; want 1", len(spawner.calls))
	}
	call := spawner.calls[0]
	if call.projectileType != kitcombatprojectile.ProjectileTypeRock {
		t.Errorf("projectile type = %q; want %q", call.projectileType, kitcombatprojectile.ProjectileTypeRock)
	}
	if call.damage != kitcombatprojectile.RockDamage {
		t.Errorf("damage = %d; want %d", call.damage, kitcombatprojectile.RockDamage)
	}
	if call.owner != actor {
		t.Errorf("owner = %v; want actor", call.owner)
	}
	if call.x16 != fp16.To16(100) || call.y16 != fp16.To16(50) {
		t.Errorf("spawn = (%d,%d); want (%d,%d)", call.x16, call.y16, fp16.To16(100), fp16.To16(50))
	}

	// Min throw along SE is world +X (TileW) times ThrowMinTiles. Velocity
	// spreads that over the rock lifetime at fp16 scale.
	wantVX := int(math.Round(ThrowMinTiles * 256 * float64(fp16.To16(1)) / float64(kitcombatprojectile.RockLifetimeFrames)))
	if call.vx16 != wantVX || call.vy16 != 0 {
		t.Errorf("velocity = (%d,%d); want (%d,0)", call.vx16, call.vy16, wantVX)
	}
}

func TestIsoThrowSkill_CooldownBlocksRapidChecks(t *testing.T) {
	withThrowTPS(t)

	actor := newMockThrowActor(animation.DirectionSE, true)
	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)
	shoot := true
	withThrowCommands(t, func() input.PlayerCommands {
		return input.PlayerCommands{Shoot: shoot}
	})

	// First valid throw.
	for i := 0; i < ThrowMinHoldFrames(60); i++ {
		s.HandleInput(actor, model, nil)
	}
	shoot = false
	s.HandleInput(actor, model, nil)
	if len(spawner.calls) != 1 {
		t.Fatalf("first throw calls = %d; want 1", len(spawner.calls))
	}
	if got, want := s.CooldownRemaining(), ThrowCooldownFrames(60); got != want {
		t.Errorf("cooldown after throw = %d; want %d", got, want)
	}

	// Holding Shoot during cooldown must not start charging until it expires.
	shoot = true
	for i := 0; i < ThrowCooldownFrames(60)-1; i++ {
		s.HandleInput(actor, model, nil)
		if s.IsCharging() {
			t.Fatalf("charging started during cooldown at frame %d", i+1)
		}
	}
	if len(spawner.calls) != 1 {
		t.Fatalf("spawned during cooldown; calls = %d; want 1", len(spawner.calls))
	}

	// Cooldown expires on the next frame and charging can start.
	s.HandleInput(actor, model, nil)
	if !s.IsCharging() {
		t.Fatal("expected charging to start once cooldown expired")
	}
	if got := s.CooldownRemaining(); got != 0 {
		t.Errorf("cooldown = %d after expiry; want 0", got)
	}

	shoot = false
	s.HandleInput(actor, model, nil)
	if len(spawner.calls) != 1 {
		t.Fatalf("release after only one charge frame spawned %d total; want 1", len(spawner.calls))
	}
}

func TestIsoThrowSkill_ReleaseRootHoldsMovementBriefly(t *testing.T) {
	withThrowTPS(t)

	actor := newMockThrowActor(animation.DirectionSE, true)
	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	s.SetProjection(256, 128, 0.25)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)
	shoot := true
	withThrowCommands(t, func() input.PlayerCommands {
		return input.PlayerCommands{Shoot: shoot}
	})

	// Hold to the minimum charge, then release to launch.
	for i := 0; i < ThrowMinHoldFrames(60); i++ {
		s.HandleInput(actor, model, nil)
	}
	shoot = false
	s.HandleInput(actor, model, nil)
	if len(spawner.calls) != 1 {
		t.Fatalf("spawn calls = %d; want 1", len(spawner.calls))
	}
	if s.IsCharging() {
		t.Fatal("release must stop charging")
	}
	wantRoot := ThrowReleaseRootFrames(60)
	if got := s.ReleaseRootRemaining(); got != wantRoot {
		t.Fatalf("ReleaseRootRemaining after throw = %d; want %d", got, wantRoot)
	}

	// Movement remains rooted for the configured post-release window while
	// Shoot is no longer held, then unroots without starting cooldown again.
	for i := 0; i < wantRoot; i++ {
		if !s.ShouldRootMovement() {
			t.Fatalf("ShouldRootMovement = false on post-release frame %d; want true", i+1)
		}
		s.HandleInput(actor, model, nil)
	}
	if s.ReleaseRootRemaining() != 0 {
		t.Errorf("ReleaseRootRemaining after window = %d; want 0", s.ReleaseRootRemaining())
	}
	if s.ShouldRootMovement() {
		t.Error("ShouldRootMovement = true after post-release root expired; want false")
	}
	if s.CooldownRemaining() <= 1 {
		t.Errorf("test precondition: cooldown = %d; want still active after release root", s.CooldownRemaining())
	}

	// A successful throw after cooldown expires also gets the root window.
	cooldown := s.CooldownRemaining()
	for i := 0; i < cooldown; i++ {
		s.HandleInput(actor, model, nil)
	}
	shoot = true
	for i := 0; i < ThrowMinHoldFrames(60); i++ {
		s.HandleInput(actor, model, nil)
	}
	shoot = false
	s.HandleInput(actor, model, nil)
	if len(spawner.calls) != 2 {
		t.Fatalf("second throw spawn calls = %d; want 2", len(spawner.calls))
	}
	if got := s.ReleaseRootRemaining(); got != wantRoot {
		t.Errorf("second throw ReleaseRootRemaining = %d; want %d", got, wantRoot)
	}
}

func TestIsoThrowSkill_ChargeScalesDistanceAndClamps(t *testing.T) {
	withThrowTPS(t)

	// Hold for 42 frames = 0.7s = max 2 tiles in direction E: (TileW,-TileH)*2.
	actor := newMockThrowActor(animation.DirectionE, true)
	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	s.SetProjection(256, 128, 0.25)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)
	withThrowCommands(t, func() input.PlayerCommands {
		return input.PlayerCommands{Shoot: true}
	})

	for i := 0; i < 42; i++ {
		s.HandleInput(actor, model, nil)
	}
	if !s.IsCharging() || s.HoldFrames() != 42 {
		t.Fatalf("after 42 frames charging=%v hold=%d; want true/42", s.IsCharging(), s.HoldFrames())
	}
	if got := s.ChargeRatio(); math.Abs(got-1) > 1e-9 {
		t.Errorf("ChargeRatio at max = %v; want 1", got)
	}

	// Switch to release and assert max-range velocity.
	input.CommandsReader = func() input.PlayerCommands { return input.PlayerCommands{} }
	s.HandleInput(actor, model, nil)
	if len(spawner.calls) != 1 {
		t.Fatalf("spawn calls = %d; want 1", len(spawner.calls))
	}
	call := spawner.calls[0]
	wantVX := int(math.Round(ThrowMaxTiles * 256 * float64(fp16.To16(1)) / float64(kitcombatprojectile.RockLifetimeFrames)))
	wantVY := int(math.Round(-ThrowMaxTiles * 128 * float64(fp16.To16(1)) / float64(kitcombatprojectile.RockLifetimeFrames)))
	if call.vx16 != wantVX || call.vy16 != wantVY {
		t.Errorf("max velocity = (%d,%d); want (%d,%d)", call.vx16, call.vy16, wantVX, wantVY)
	}

	// Holding far past the max still clamps to 2 tiles.
	s.cancelCharge()
	shoot := true
	input.CommandsReader = func() input.PlayerCommands { return input.PlayerCommands{Shoot: shoot} }
	for i := 0; i < 200; i++ {
		s.HandleInput(actor, model, nil)
	}
	shoot = false
	s.HandleInput(actor, model, nil)
	if len(spawner.calls) != 2 {
		t.Fatalf("spawn calls = %d; want 2", len(spawner.calls))
	}
	if got := spawner.calls[1]; got.vx16 != wantVX || got.vy16 != wantVY {
		t.Errorf("over-max velocity = (%d,%d); want (%d,%d)", got.vx16, got.vy16, wantVX, wantVY)
	}
}

func TestIsoThrowSkill_FacingFallsBackToEast(t *testing.T) {
	withThrowTPS(t)

	actor := newMockThrowActor(animation.DirectionW, false)
	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	s.SetProjection(256, 128, 0.25)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)
	withThrowCommands(t, func() input.PlayerCommands { return input.PlayerCommands{Shoot: true} })

	for i := 0; i < ThrowMinHoldFrames(60); i++ {
		s.HandleInput(actor, model, nil)
	}
	input.CommandsReader = func() input.PlayerCommands { return input.PlayerCommands{} }
	s.HandleInput(actor, model, nil)

	if len(spawner.calls) != 1 {
		t.Fatalf("spawn calls = %d; want 1", len(spawner.calls))
	}
	call := spawner.calls[0]
	wantVX := int(math.Round(ThrowMinTiles * 256 * float64(fp16.To16(1)) / float64(kitcombatprojectile.RockLifetimeFrames)))
	wantVY := int(math.Round(-ThrowMinTiles * 128 * float64(fp16.To16(1)) / float64(kitcombatprojectile.RockLifetimeFrames)))
	if call.vx16 != wantVX || call.vy16 != wantVY {
		t.Errorf("fallback E velocity = (%d,%d); want (%d,%d)", call.vx16, call.vy16, wantVX, wantVY)
	}
}

func TestIsoThrowSkill_BlockedAndImmobileCancelCharge(t *testing.T) {
	withThrowTPS(t)
	actor := newMockThrowActor(animation.DirectionSE, true)
	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	model := physicsmovement.NewBeatEmUpMovementModel(&mockPlayerMovementBlocker{blocked: true})
	withThrowCommands(t, func() input.PlayerCommands { return input.PlayerCommands{Shoot: true} })

	// Blocked model: no charge starts.
	s.HandleInput(actor, model, nil)
	if s.IsCharging() || len(spawner.calls) != 0 {
		t.Fatalf("blocked input: charging=%v calls=%d; want false/0", s.IsCharging(), len(spawner.calls))
	}

	// Start charging with unblocked input, then become blocked: charge resets and
	// release must not fire.
	model = physicsmovement.NewBeatEmUpMovementModel(&mockPlayerMovementBlocker{})
	s.HandleInput(actor, model, nil)
	if !s.IsCharging() {
		t.Fatal("expected charging to start")
	}
	blocked := physicsmovement.NewBeatEmUpMovementModel(&mockPlayerMovementBlocker{blocked: true})
	s.HandleInput(actor, blocked, nil)
	if s.IsCharging() || len(spawner.calls) != 0 {
		t.Fatalf("blocked while charging: charging=%v calls=%d; want false/0", s.IsCharging(), len(spawner.calls))
	}

	// Immobile body: no charge starts.
	immobileActor := newMockThrowActor(animation.DirectionSE, true)
	immobileActor.SetImmobile(true)
	s.HandleInput(immobileActor, physicsmovement.NewBeatEmUpMovementModel(nil), nil)
	if s.IsCharging() || len(spawner.calls) != 0 {
		t.Fatalf("immobile input: charging=%v calls=%d; want false/0", s.IsCharging(), len(spawner.calls))
	}

	// Nil spawner: a valid press/release must not panic or enter cooldown.
	nilSkill := NewIsoThrowSkill(nil)
	input.CommandsReader = func() input.PlayerCommands { return input.PlayerCommands{Shoot: true} }
	for i := 0; i < ThrowMinHoldFrames(60); i++ {
		nilSkill.HandleInput(actor, physicsmovement.NewBeatEmUpMovementModel(nil), nil)
	}
	input.CommandsReader = func() input.PlayerCommands { return input.PlayerCommands{} }
	nilSkill.HandleInput(actor, physicsmovement.NewBeatEmUpMovementModel(nil), nil)
	if nilSkill.IsCharging() {
		t.Error("nil-spawner release must stop charging")
	}
	if nilSkill.CooldownRemaining() != 0 {
		t.Errorf("nil-spawner cooldown = %d; want 0", nilSkill.CooldownRemaining())
	}
}

func TestThrowTimingHelpers(t *testing.T) {
	if got := ThrowMinHoldFrames(60); got != 9 {
		t.Errorf("ThrowMinHoldFrames(60) = %d; want 9", got)
	}
	if got := ThrowMinHoldFrames(0); got != 9 {
		t.Errorf("ThrowMinHoldFrames(0) = %d; want 9 fallback", got)
	}
	if got := ThrowCooldownFrames(60); got != 30 {
		t.Errorf("ThrowCooldownFrames(60) = %d; want 30", got)
	}
	if got := ThrowCooldownFrames(200); got != 100 {
		t.Errorf("ThrowCooldownFrames(200) = %d; want 100", got)
	}
	if got := ThrowReleaseRootFrames(60); got != 12 {
		t.Errorf("ThrowReleaseRootFrames(60) = %d; want 12", got)
	}
	if got := ThrowReleaseRootFrames(0); got != 12 {
		t.Errorf("ThrowReleaseRootFrames(0) = %d; want 12 fallback", got)
	}
	if ThrowHasMinHold(8, 60) {
		t.Error("8 frames at 60 TPS must not meet min hold")
	}
	if !ThrowHasMinHold(9, 60) {
		t.Error("9 frames at 60 TPS must meet min hold")
	}
}
