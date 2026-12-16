package gameplayer

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	kitcombatprojectile "github.com/boilerplate/ebiten-template/internal/kit/combat/projectile"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	kitskills "github.com/boilerplate/ebiten-template/internal/kit/skills"
	"github.com/hajimehoshi/ebiten/v2"
)

// NoahPlayer must satisfy the kit isometric actor contract the scene registers.
var _ isoactor.IsoActorEntity = (*NoahPlayer)(nil)

func newNoahTestContext() *app.AppContext {
	return &app.AppContext{
		Assets:       os.DirFS("."),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
	}
}

func TestNewNoahPlayer_WiresIsoCharacter(t *testing.T) {
	cfg := isometrickit.DefaultIsoConfig()

	p, err := NewNoahPlayer(newNoahTestContext(), cfg)
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}
	if p == nil {
		t.Fatal("NewNoahPlayer returned nil")
	}
	if p.GetCharacter() == nil {
		t.Fatal("GetCharacter returned nil")
	}
	if p.GetSpriteData() == nil {
		t.Fatal("GetSpriteData returned nil")
	}
	if p.State() != actors.Idle && p.State() != actors.IdleShooting {
		t.Errorf("initial state = %v; want Idle", p.State())
	}
	if p.LastOwner() != p {
		t.Error("owner is not the NoahPlayer instance; physics bodies must resolve to the player")
	}

	// ScreenPosition must project the foot anchor without panicking.
	_, _ = p.ScreenPosition()
}

func TestNoahPlayer_HurtEntersDyingState(t *testing.T) {
	p, err := NewNoahPlayer(newNoahTestContext(), isometrickit.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}

	p.Hurt(1)
	if p.State() != actors.Dying {
		t.Fatalf("state after Hurt = %v; want Dying", p.State())
	}

	// A second hit while dying must not change the state.
	p.Hurt(1)
	if p.State() != actors.Dying {
		t.Fatalf("state after second Hurt = %v; want Dying", p.State())
	}
}

func TestNoahPlayer_InventoryRoundTrip(t *testing.T) {
	p, err := NewNoahPlayer(newNoahTestContext(), isometrickit.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}
	if p.Inventory() != nil {
		t.Fatalf("Inventory() = %v; want nil", p.Inventory())
	}

	inv := struct{ Wood int }{Wood: 3}
	p.SetInventory(inv)
	if p.Inventory() != inv {
		t.Errorf("Inventory() = %v; want %v", p.Inventory(), inv)
	}
}

type recordingProjectileManager struct {
	spawned []string
	damages []int
	owners  []interface{}
}

func (m *recordingProjectileManager) SpawnProjectile(projectileType string, _, _, _, _ int, damage int, owner interface{}) {
	m.spawned = append(m.spawned, projectileType)
	m.damages = append(m.damages, damage)
	m.owners = append(m.owners, owner)
}
func (m *recordingProjectileManager) Update()                                              {}
func (m *recordingProjectileManager) Draw(_ *ebiten.Image)                                 {}
func (m *recordingProjectileManager) DrawWithOffset(_ *ebiten.Image, _, _ float64)         {}
func (m *recordingProjectileManager) DrawCollisionBoxesWithOffset(_ func(body.Collidable)) {}
func (m *recordingProjectileManager) Clear()                                               {}

func TestNoahPlayer_WiresThrowSkill(t *testing.T) {
	ctx := newNoahTestContext()
	manager := &recordingProjectileManager{}
	ctx.ProjectileManager = manager

	p, err := NewNoahPlayer(ctx, isometrickit.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}
	if p.ThrowSkill() == nil {
		t.Fatal("ThrowSkill() is nil; NewNoahPlayer must wire the throw skill")
	}
	found := false
	for _, s := range p.GetCharacter().Skills() {
		if _, ok := s.(*kitskills.IsoThrowSkill); ok {
			found = true
		}
	}
	if !found {
		t.Fatal("throw skill was not registered on the character")
	}
	if p.IsChargingThrow() {
		t.Error("new player must not be charging a throw")
	}
	if p.ThrowChargeRatio() != 0 {
		t.Errorf("ThrowChargeRatio() = %v; want 0", p.ThrowChargeRatio())
	}

	// Hold X for one frame and release: below min hold, cancels with no rock.
	shoot := true
	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = func() input.PlayerCommands {
		return input.PlayerCommands{Shoot: shoot}
	}
	if err := p.Update(ctx.Space); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !p.IsChargingThrow() {
		t.Fatal("expected IsChargingThrow true while shoot held")
	}
	shoot = false
	if err := p.Update(ctx.Space); err != nil {
		t.Fatalf("Update on early release: %v", err)
	}
	if p.IsChargingThrow() {
		t.Error("expected IsChargingThrow false after release")
	}
	if len(manager.spawned) != 0 {
		t.Fatalf("early release spawned %d rocks; want 0", len(manager.spawned))
	}

	// Hold for the minimum duration, then release: rock spawns via manager.
	shoot = true
	for i := 0; i < kitskills.ThrowMinHoldFrames(60); i++ {
		if err := p.Update(ctx.Space); err != nil {
			t.Fatalf("Update while holding: %v", err)
		}
	}
	if len(manager.spawned) != 0 {
		t.Fatalf("spawned %d rocks while still holding; want 0", len(manager.spawned))
	}
	shoot = false
	if err := p.Update(ctx.Space); err != nil {
		t.Fatalf("Update on release: %v", err)
	}
	if p.IsChargingThrow() {
		t.Error("expected IsChargingThrow false after release")
	}
	if len(manager.spawned) != 1 {
		t.Fatalf("spawned %d rocks on release; want 1", len(manager.spawned))
	}
	if manager.spawned[0] != kitcombatprojectile.ProjectileTypeRock {
		t.Errorf("projectile type = %q; want %q", manager.spawned[0], kitcombatprojectile.ProjectileTypeRock)
	}
	if manager.damages[0] != kitcombatprojectile.RockDamage {
		t.Errorf("damage = %d; want %d", manager.damages[0], kitcombatprojectile.RockDamage)
	}
	ownerID := manager.owners[0].(interface{ ID() string }).ID()
	if ownerID != "player" {
		t.Errorf("owner ID = %q; want player", ownerID)
	}
}

func TestNoahPlayer_ChargingThrowRootsMovementButRotatesFacing(t *testing.T) {
	prevTPS := ebiten.TPS()
	ebiten.SetTPS(60)
	t.Cleanup(func() {
		if prevTPS > 0 {
			ebiten.SetTPS(prevTPS)
		} else {
			ebiten.SetTPS(ebiten.DefaultTPS)
		}
	})

	ctx := newNoahTestContext()
	manager := &recordingProjectileManager{}
	ctx.ProjectileManager = manager

	p, err := NewNoahPlayer(ctx, isometrickit.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}
	p.SetPosition(120, 120)

	cmds := input.PlayerCommands{Right: true}
	restore := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = restore })
	input.CommandsReader = func() input.PlayerCommands { return cmds }

	beforeX, beforeY := p.GetPosition16()
	// Walk right first so the actor is moving and facing E.
	for i := 0; i < 8; i++ {
		if err := p.Update(ctx.Space); err != nil {
			t.Fatalf("Update walking frame %d: %v", i, err)
		}
	}
	if dir, ok := p.Direction(); !ok || dir != animation.DirectionE {
		t.Fatalf("walking facing = (%v,%v); want (E,true)", dir, ok)
	}
	startX, startY := p.GetPosition16()
	if startX == beforeX && startY == beforeY {
		t.Fatal("walking frames did not move the player")
	}

	// Press Shoot while holding Right: charging starts and movement stops on
	// the same frame.
	cmds = input.PlayerCommands{Right: true, Shoot: true}
	if err := p.Update(ctx.Space); err != nil {
		t.Fatalf("Update press frame: %v", err)
	}
	if !p.IsChargingThrow() {
		t.Fatal("expected IsChargingThrow true on Shoot press frame")
	}
	if x, y := p.GetPosition16(); x != startX || y != startY {
		t.Errorf("charging position = (%d,%d); want planted at (%d,%d)", x, y, startX, startY)
	}

	// Holding Shoot + Up still rotates the facing to N while staying planted.
	cmds = input.PlayerCommands{Up: true, Shoot: true}
	for i := 0; i < kitskills.ThrowMinHoldFrames(60); i++ {
		if err := p.Update(ctx.Space); err != nil {
			t.Fatalf("Update charging frame %d: %v", i, err)
		}
		if x, y := p.GetPosition16(); x != startX || y != startY {
			t.Fatalf("charging moved on frame %d to (%d,%d); want (%d,%d)", i, x, y, startX, startY)
		}
	}
	if dir, ok := p.Direction(); !ok || dir != animation.DirectionN {
		t.Fatalf("charging facing = (%v,%v); want (N,true)", dir, ok)
	}
	if len(manager.spawned) != 0 {
		t.Fatalf("spawned %d rocks while still charging; want 0", len(manager.spawned))
	}

	// Release while holding Up: rock launches and movement can resume.
	cmds = input.PlayerCommands{Up: true}
	if err := p.Update(ctx.Space); err != nil {
		t.Fatalf("Update release frame: %v", err)
	}
	if p.IsChargingThrow() {
		t.Error("expected IsChargingThrow false after release")
	}
	if len(manager.spawned) != 1 {
		t.Fatalf("release spawned %d rocks; want 1", len(manager.spawned))
	}
	releaseX, releaseY := p.GetPosition16()
	if releaseX != startX || releaseY != startY {
		t.Errorf("release frame moved to (%d,%d); want still planted at (%d,%d)", releaseX, releaseY, startX, startY)
	}
	releaseRootFrames := kitskills.ThrowReleaseRootFrames(60)
	if got := p.ThrowSkill().ReleaseRootRemaining(); got != releaseRootFrames {
		t.Fatalf("post-release root frames = %d; want %d", got, releaseRootFrames)
	}
	// Movement stays rooted briefly after release so the player does not walk
	// off together with the rock.
	for i := 0; i < releaseRootFrames; i++ {
		if err := p.Update(ctx.Space); err != nil {
			t.Fatalf("Update post-release root frame %d: %v", i, err)
		}
		if x, y := p.GetPosition16(); x != startX || y != startY {
			t.Errorf("post-release frame %d moved to (%d,%d); want planted at (%d,%d)", i+1, x, y, startX, startY)
		}
	}
	if got := p.ThrowSkill().ReleaseRootRemaining(); got != 0 {
		t.Fatalf("post-release root remaining = %d; want 0", got)
	}
	if err := p.Update(ctx.Space); err != nil {
		t.Fatalf("Update after release root: %v", err)
	}
	if x, y := p.GetPosition16(); x == startX && y == startY {
		t.Error("movement did not resume after the post-release root delay")
	}
}
