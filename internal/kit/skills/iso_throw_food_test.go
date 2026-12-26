package kitskills

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	kitcombatprojectile "github.com/boilerplate/ebiten-template/internal/kit/combat/projectile"
)

func TestIsoThrowSkillFoodConfigAndRelease(t *testing.T) {
	withThrowTPS(t)
	var cmds input.PlayerCommands
	withThrowCommands(t, func() input.PlayerCommands { return cmds })

	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	s.SetProjection(256, 128, 0.25)
	s.SetThrowConfig(func() (string, int, bool) {
		return kitcombatprojectile.ProjectileTypeFood, 0, true
	})
	var gotType string
	var gotX, gotY int
	released := 0
	s.SetOnRelease(func(projectileType string, landingX, landingY int) {
		released++
		gotType = projectileType
		gotX, gotY = landingX, landingY
	})
	actor := newMockThrowActor(animation.DirectionSE, true)
	actor.SetPosition(100, 50)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	cmds.Shoot = true
	for i := 0; i < 10; i++ {
		s.HandleInput(actor, model, nil)
	}
	cmds.Shoot = false
	s.HandleInput(actor, model, nil)

	if released != 1 {
		t.Fatalf("release callbacks = %d; want 1", released)
	}
	if gotType != kitcombatprojectile.ProjectileTypeFood {
		t.Errorf("release type = %q; want food", gotType)
	}
	if len(spawner.calls) != 1 {
		t.Fatalf("spawn calls = %d; want 1", len(spawner.calls))
	}
	call := spawner.calls[0]
	if call.projectileType != kitcombatprojectile.ProjectileTypeFood || call.damage != 0 {
		t.Errorf("spawn = %+v; want food damage 0", call)
	}
	if gotX <= 100 || gotY != 50 {
		t.Errorf("landing point = (%d,%d); want a forward landing from (100,50)", gotX, gotY)
	}
	if absThrowDiff(gotX-(call.x16+call.vx16*36)/16) > 2 {
		t.Errorf("landing X = %d; want near projectile travel end", gotX)
	}
	if absThrowDiff(gotY-(call.y16+call.vy16*36)/16) > 2 {
		t.Errorf("landing Y = %d; want near projectile travel end", gotY)
	}
}

func TestIsoThrowSkillDisallowedConfigDoesNotThrow(t *testing.T) {
	withThrowTPS(t)
	var cmds input.PlayerCommands
	withThrowCommands(t, func() input.PlayerCommands { return cmds })

	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	s.SetProjection(256, 128, 0.25)
	s.SetThrowConfig(func() (string, int, bool) {
		return kitcombatprojectile.ProjectileTypeFood, 0, false
	})
	released := 0
	s.SetOnRelease(func(string, int, int) { released++ })
	actor := newMockThrowActor(animation.DirectionSE, true)
	actor.SetPosition(100, 50)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	cmds.Shoot = true
	s.HandleInput(actor, model, nil)
	if s.IsCharging() || s.IsActive() {
		t.Error("disallowed throw must not charge")
	}
	s.HandleInput(actor, model, nil)
	cmds.Shoot = false
	s.HandleInput(actor, model, nil)
	if len(spawner.calls) != 0 || released != 0 {
		t.Errorf("disallowed throw spawned %d calls, released %d; want none", len(spawner.calls), released)
	}
}

func TestIsoThrowSkillDefaultRockReleaseCallback(t *testing.T) {
	withThrowTPS(t)
	var cmds input.PlayerCommands
	withThrowCommands(t, func() input.PlayerCommands { return cmds })

	spawner := &mockThrowSpawner{}
	s := NewIsoThrowSkill(spawner)
	s.SetProjection(256, 128, 0.25)
	var gotType string
	s.SetOnRelease(func(projectileType string, _, _ int) { gotType = projectileType })
	actor := newMockThrowActor(animation.DirectionSE, true)
	actor.SetPosition(100, 50)
	model := physicsmovement.NewBeatEmUpMovementModel(nil)

	cmds.Shoot = true
	for i := 0; i < 10; i++ {
		s.HandleInput(actor, model, nil)
	}
	cmds.Shoot = false
	s.HandleInput(actor, model, nil)

	if len(spawner.calls) != 1 || spawner.calls[0].projectileType != kitcombatprojectile.ProjectileTypeRock {
		t.Fatalf("spawn calls = %+v; want one rock", spawner.calls)
	}
	if spawner.calls[0].damage != kitcombatprojectile.RockDamage {
		t.Errorf("rock damage = %d; want %d", spawner.calls[0].damage, kitcombatprojectile.RockDamage)
	}
	if gotType != kitcombatprojectile.ProjectileTypeRock {
		t.Errorf("release type = %q; want rock", gotType)
	}
}

func absThrowDiff(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
