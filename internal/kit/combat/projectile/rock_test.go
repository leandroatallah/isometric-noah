package projectile

import (
	"math"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	enginecombat "github.com/boilerplate/ebiten-template/internal/kit/combat"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestManager_SpawnProjectileRockPreset(t *testing.T) {
	space := &mockBodiesSpace{}
	mgr := NewManager(space)

	mgr.SpawnProjectile(ProjectileTypeRock, 100<<4, 50<<4, 8<<4, -4<<4, 0, "player")
	if len(mgr.projectiles) != 1 {
		t.Fatalf("projectiles = %d; want 1", len(mgr.projectiles))
	}
	p := mgr.projectiles[0]
	if p.visual != RockVisual {
		t.Errorf("visual = %q; want %q", p.visual, RockVisual)
	}
	if p.damage != RockDamage {
		t.Errorf("damage = %d; want %d", p.damage, RockDamage)
	}
	if p.impactEffect != RockImpactEffect {
		t.Errorf("impactEffect = %q; want %q", p.impactEffect, RockImpactEffect)
	}
	if p.despawnEffect != RockDespawnEffect {
		t.Errorf("despawnEffect = %q; want %q", p.despawnEffect, RockDespawnEffect)
	}
	if p.lifetimeFrames != RockLifetimeFrames || p.currentLifetime != RockLifetimeFrames {
		t.Errorf("lifetime = %d/%d; want %d/%d",
			p.lifetimeFrames, p.currentLifetime, RockLifetimeFrames, RockLifetimeFrames)
	}
	if !p.parabolic {
		t.Error("rock projectile must be parabolic")
	}
	if p.launchHeight != RockLaunchHeight || p.altitude != RockLaunchHeight {
		t.Errorf("launch height/altitude = %d/%d; want %d/%d",
			p.launchHeight, p.altitude, RockLaunchHeight, RockLaunchHeight)
	}
	wantArc := defaultArcHeight(8<<4, -4<<4, RockLifetimeFrames)
	if p.arcHeight != wantArc {
		t.Errorf("arcHeight = %d; want %d", p.arcHeight, wantArc)
	}
	if w, h := p.body.GetShape().Width(), p.body.GetShape().Height(); w != RockWidth || h != RockHeight {
		t.Errorf("body shape = %dx%d; want %dx%d", w, h, RockWidth, RockHeight)
	}

	img, w, h := projectileImage(p)
	if img == nil || w != RockWidth || h != RockHeight {
		t.Fatalf("rock image = %v (%dx%d); want non-nil %dx%d", img, w, h, RockWidth, RockHeight)
	}
}

func TestManager_SpawnProjectileRockExplicitDamage(t *testing.T) {
	space := &mockBodiesSpace{}
	mgr := NewManager(space)
	mgr.SpawnProjectile(ProjectileTypeRock, 0, 0, 0, 0, 3, nil)
	if len(mgr.projectiles) != 1 {
		t.Fatalf("projectiles = %d; want 1", len(mgr.projectiles))
	}
	if got := mgr.projectiles[0].damage; got != 3 {
		t.Errorf("damage = %d; want 3", got)
	}
}

func TestManager_SpawnProjectileNonRockKeepsDefaultBullet(t *testing.T) {
	space := &mockBodiesSpace{}
	mgr := NewManager(space)
	mgr.SpawnProjectile("bullet", 100<<4, 50<<4, 5<<4, 0, 2, "player")
	if len(mgr.projectiles) != 1 {
		t.Fatalf("projectiles = %d; want 1", len(mgr.projectiles))
	}
	p := mgr.projectiles[0]
	if p.visual != "" {
		t.Errorf("visual = %q; want empty default", p.visual)
	}
	if p.damage != 2 {
		t.Errorf("damage = %d; want 2", p.damage)
	}
	if p.impactEffect != "bullet_impact" || p.despawnEffect != "bullet_despawn" {
		t.Errorf("effects = %q/%q; want bullet_impact/bullet_despawn", p.impactEffect, p.despawnEffect)
	}
	if p.lifetimeFrames != 0 {
		t.Errorf("lifetime = %d; want 0 (infinite)", p.lifetimeFrames)
	}
	if p.parabolic {
		t.Error("default bullet must not be parabolic")
	}
	if w, h := p.body.GetShape().Width(), p.body.GetShape().Height(); w != 2 || h != 1 {
		t.Errorf("body shape = %dx%d; want 2x1", w, h)
	}
}

func TestManager_ProjectileScreenPositionAndDrawProjected(t *testing.T) {
	space := &mockBodiesSpace{}
	mgr := NewManager(space)
	mgr.SpawnProjectile(ProjectileTypeRock, 64<<4, 32<<4, 0, 0, 0, nil)

	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32, OriginX: 100, OriginY: 50, Scale: 1}
	sx, sy := projectileScreenPosition(cfg, mgr.projectiles[0].body)
	wantX, wantY := cfg.WorldToScreenF(
		64+float64(RockWidth)/2,
		32+float64(RockHeight)/2,
		0,
	)
	if math.Abs(sx-wantX) > 1e-9 || math.Abs(sy-wantY) > 1e-9 {
		t.Errorf("projectileScreenPosition = (%.2f,%.2f); want (%.2f,%.2f)", sx, sy, wantX, wantY)
	}

	// DrawProjected shares the same anchor and must honor the camera offset.
	// (Pixel readback is unavailable headless before RunGame.)
	screen := ebiten.NewImage(320, 224)
	mgr.DrawProjected(screen, cfg, 0, 0)
	shifted := ebiten.NewImage(320, 224)
	mgr.DrawProjected(shifted, cfg, 10, 5)
}

func TestManager_DrawRockDoesNotPanic(t *testing.T) {
	space := &mockBodiesSpace{}
	mgr := NewManager(space)
	mgr.SpawnProjectile(ProjectileTypeRock, 100<<4, 50<<4, 5<<4, 0, 0, nil)
	screen := ebiten.NewImage(320, 240)
	mgr.Draw(screen)
	mgr.DrawWithOffset(screen, 10, 10)
}

func TestRockProjectile_ImpactsOnceAndEmitsRockVFX(t *testing.T) {
	space := &mockBodiesSpace{}
	vfx := &mockVFXManager{}

	projBody := &mockProjectileBody{id: "rock"}
	projBody.SetPosition16(80, 40)
	targetDamageable := &fakeDamageable{}
	targetBody := fakeCollidableWithOwner(targetDamageable)

	p := newProjectileForTest(projBody, space, vfx, RockDamage, enginecombat.FactionPlayer)
	p.impactEffect = RockImpactEffect

	// A blocking target receives OnTouch then OnBlock in one physics resolve.
	p.OnTouch(targetBody)
	p.OnBlock(targetBody)

	if got := len(targetDamageable.takeDamageCalls); got != 1 {
		t.Errorf("TakeDamage calls = %d; want 1", got)
	}
	if got := targetDamageable.takeDamageCalls[0]; got != RockDamage {
		t.Errorf("TakeDamage amount = %d; want %d", got, RockDamage)
	}
	if got := len(space.queuedForRemoval); got != 1 {
		t.Errorf("QueueForRemoval count = %d; want 1", got)
	}
	if got := len(vfx.spawnPuffCalls); got != 1 {
		t.Errorf("impact VFX calls = %d; want 1", got)
	}
	if got := vfx.lastTypeKey; got != RockImpactEffect {
		t.Errorf("impact VFX type = %q; want %q", got, RockImpactEffect)
	}
}

func TestRockProjectile_ParabolicAltitudeArc(t *testing.T) {
	space := &mockBodiesSpace{
		tilemapProvider: &mockTilemapDimensionsProvider{width: 10000, height: 10000},
	}
	mgr := NewManager(space)
	const lifetime = 4
	mgr.Spawn(ProjectileConfig{
		Width:          RockWidth,
		Height:         RockHeight,
		Damage:         RockDamage,
		Visual:         RockVisual,
		Parabolic:      true,
		ArcHeight:      100,
		LifetimeFrames: lifetime,
		DespawnEffect:  RockDespawnEffect,
	}, 100<<4, 50<<4, 4<<4, 0, "player")
	if len(mgr.projectiles) != 1 {
		t.Fatalf("projectiles = %d; want 1", len(mgr.projectiles))
	}
	p := mgr.projectiles[0]

	wantAltitudes := []int{75, 100, 75, 0}
	for i, want := range wantAltitudes {
		p.Update()
		if p.altitude != want {
			t.Errorf("after update %d altitude = %d; want %d", i+1, p.altitude, want)
		}
		if i < lifetime-1 && p.spent {
			t.Fatalf("projectile spent mid-flight after update %d", i+1)
		}
	}

	// The altitude offset raises the projected draw position on screen.
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32, OriginX: 100, OriginY: 50, Scale: 1}
	bodyX16, bodyY16 := p.body.GetPosition16()
	p.body.SetPosition16(bodyX16, bodyY16)
	groundX, groundY := projectileScreenPositionAtAltitude(cfg, p.body, 0)
	raisedX, raisedY := projectileScreenPositionAtAltitude(cfg, p.body, 100)
	if math.Abs(raisedX-groundX) > 1e-9 {
		t.Errorf("altitude changed screen X: %v -> %v", groundX, raisedX)
	}
	if math.Abs((groundY-raisedY)-100) > 1e-9 {
		t.Errorf("altitude 100 raised screen Y by %v; want 100", groundY-raisedY)
	}
}

func TestRockProjectile_ParabolicIgnoresFlightCollisionsAndLandsOnTarget(t *testing.T) {
	space := &mockBodiesSpace{
		tilemapProvider: &mockTilemapDimensionsProvider{width: 10000, height: 10000},
	}
	vfx := &mockVFXManager{}
	mgr := NewManager(space)
	mgr.SetVFXManager(vfx)
	mgr.SpawnProjectile(ProjectileTypeRock, 100<<4, 50<<4, 4<<4, 0, 0, "player")
	if len(mgr.projectiles) != 1 {
		t.Fatalf("projectiles = %d; want 1", len(mgr.projectiles))
	}
	p := mgr.projectiles[0]

	targetDamageable := &fakeDamageable{}
	targetBody := fakeCollidableWithOwner(targetDamageable)
	space.ResolveCollisionsFn = func(_ body.Collidable) (bool, bool) {
		// Simulate touching and being blocked by a target in one resolve.
		p.OnTouch(targetBody)
		p.OnBlock(targetBody)
		return true, true
	}

	for i := 0; i < RockLifetimeFrames-1; i++ {
		p.Update()
	}
	if space.resolveCalls != 0 {
		t.Errorf("flight resolve calls = %d; want 0", space.resolveCalls)
	}
	if len(targetDamageable.takeDamageCalls) != 0 {
		t.Errorf("damage calls in flight = %d; want 0", len(targetDamageable.takeDamageCalls))
	}
	if len(vfx.spawnPuffCalls) != 0 {
		t.Errorf("VFX calls in flight = %d; want 0", len(vfx.spawnPuffCalls))
	}

	p.Update() // landing frame
	if space.resolveCalls != 1 {
		t.Errorf("landing resolve calls = %d; want 1", space.resolveCalls)
	}
	if len(targetDamageable.takeDamageCalls) != 1 || targetDamageable.takeDamageCalls[0] != RockDamage {
		t.Errorf("damage calls = %v; want [%d]", targetDamageable.takeDamageCalls, RockDamage)
	}
	if len(space.queuedForRemoval) != 1 || space.queuedForRemoval[0] != p.body {
		t.Errorf("queuedForRemoval = %v; want projectile body once", space.queuedForRemoval)
	}
	if len(vfx.spawnPuffCalls) != 1 || vfx.lastTypeKey != RockImpactEffect {
		t.Errorf("impact VFX = %v (last %q); want one %q", vfx.spawnPuffCalls, vfx.lastTypeKey, RockImpactEffect)
	}
}

func TestRockProjectile_ParabolicLandsOnGroundWithDespawnVFX(t *testing.T) {
	space := &mockBodiesSpace{
		tilemapProvider: &mockTilemapDimensionsProvider{width: 10000, height: 10000},
	}
	vfx := &mockVFXManager{}
	mgr := NewManager(space)
	mgr.SetVFXManager(vfx)
	mgr.SpawnProjectile(ProjectileTypeRock, 100<<4, 50<<4, 4<<4, 0, 0, "player")
	p := mgr.projectiles[0]

	for i := 0; i < RockLifetimeFrames; i++ {
		p.Update()
	}
	if space.resolveCalls != 1 {
		t.Errorf("resolve calls = %d; want 1 only at landing", space.resolveCalls)
	}
	if !p.landed {
		t.Fatal("rock must be on the ground after landing")
	}
	if p.altitude != 0 {
		t.Errorf("landing altitude = %d; want 0", p.altitude)
	}
	if len(space.queuedForRemoval) != 0 {
		t.Errorf("queuedForRemoval at landing = %v; want none until rest ends", space.queuedForRemoval)
	}
	if len(vfx.spawnPuffCalls) != 0 {
		t.Errorf("VFX at landing = %v; want none until rest ends", vfx.spawnPuffCalls)
	}
	landedX, landedY := p.body.GetPosition16()

	// The landing bounce moves the rock a little forward and hops briefly.
	for i := 0; i < RockBounceFrames; i++ {
		p.Update()
		if i == RockBounceFrames/2 && p.altitude <= 0 {
			t.Errorf("bounce mid-frame altitude = %d; want > 0", p.altitude)
		}
		if i < RockBounceFrames-1 && p.altitude <= 0 {
			t.Errorf("bounce frame %d altitude = %d; want hop in progress", i+1, p.altitude)
		}
	}
	finalX, finalY := p.body.GetPosition16()
	if finalX <= landedX {
		t.Errorf("bounce did not slide forward: (%d,%d) -> (%d,%d)", landedX, landedY, finalX, finalY)
	}
	if p.altitude != 0 {
		t.Errorf("final bounce altitude = %d; want 0", p.altitude)
	}
	if len(space.queuedForRemoval) != 0 || len(vfx.spawnPuffCalls) != 0 {
		t.Fatal("rock despawned before rest elapsed")
	}

	for i := 0; i < RockGroundRestFrames-1; i++ {
		p.Update()
	}
	if x, y := p.body.GetPosition16(); x != finalX || y != finalY {
		t.Errorf("resting rock moved to (%d,%d); want frozen (%d,%d)", x, y, finalX, finalY)
	}
	if p.altitude != 0 {
		t.Errorf("resting altitude = %d; want 0", p.altitude)
	}
	if len(space.queuedForRemoval) != 0 || len(vfx.spawnPuffCalls) != 0 {
		t.Fatal("resting rock despawned before RockGroundRestFrames elapsed")
	}

	p.Update()
	if len(space.queuedForRemoval) != 1 || space.queuedForRemoval[0] != p.body {
		t.Errorf("queuedForRemoval = %v; want projectile body once after rest", space.queuedForRemoval)
	}
	if len(vfx.spawnPuffCalls) != 1 || vfx.lastTypeKey != RockDespawnEffect {
		t.Errorf("despawn VFX = %v (last %q); want one %q after rest", vfx.spawnPuffCalls, vfx.lastTypeKey, RockDespawnEffect)
	}
	if space.resolveCalls != 1 {
		t.Errorf("resolve calls = %d; want 1 only at landing", space.resolveCalls)
	}
}

type passthroughDamageable struct {
	mockCollidable
	takeDamageCalls int
}

func (p *passthroughDamageable) IsPassthrough() bool { return true }

func (p *passthroughDamageable) TakeDamage(_ int) { p.takeDamageCalls++ }

func TestRockProjectile_ParabolicLandingOnResourceItemNoDamage(t *testing.T) {
	space := &mockBodiesSpace{
		tilemapProvider: &mockTilemapDimensionsProvider{width: 10000, height: 10000},
	}
	vfx := &mockVFXManager{}
	mgr := NewManager(space)
	mgr.SetVFXManager(vfx)
	mgr.SpawnProjectile(ProjectileTypeRock, 100<<4, 50<<4, 4<<4, 0, 0, "player")
	p := mgr.projectiles[0]

	item := &passthroughDamageable{mockCollidable: mockCollidable{id: "resource-item"}}
	space.ResolveCollisionsFn = func(_ body.Collidable) (bool, bool) {
		p.OnTouch(item)
		p.OnBlock(item)
		return true, false
	}

	for i := 0; i < RockLifetimeFrames; i++ {
		p.Update()
	}
	if item.takeDamageCalls != 0 {
		t.Errorf("resource item damage calls = %d; want 0", item.takeDamageCalls)
	}
	if len(space.queuedForRemoval) != 0 || len(vfx.spawnPuffCalls) != 0 {
		t.Fatal("resource-landed rock must rest on the ground before disappearing")
	}
	for i := 0; i < RockBounceFrames+RockGroundRestFrames; i++ {
		p.Update()
	}
	if item.takeDamageCalls != 0 {
		t.Errorf("resource item damage calls after rest = %d; want 0", item.takeDamageCalls)
	}
	if len(space.queuedForRemoval) != 1 || space.queuedForRemoval[0] != p.body {
		t.Errorf("queuedForRemoval = %v; want projectile body once", space.queuedForRemoval)
	}
	if len(vfx.spawnPuffCalls) != 1 || vfx.lastTypeKey != RockDespawnEffect {
		t.Errorf("landing VFX = %v (last %q); want one %q", vfx.spawnPuffCalls, vfx.lastTypeKey, RockDespawnEffect)
	}
}

func TestRockProjectile_EaseOutCoversDistanceQuicklyThenSlowsAtLanding(t *testing.T) {
	space := &mockBodiesSpace{
		tilemapProvider: &mockTilemapDimensionsProvider{width: 10000, height: 10000},
	}
	mgr := NewManager(space)
	const startX, startY = 100 << 4, 50 << 4
	const vx16, vy16 = 8 << 4, -4 << 4
	mgr.SpawnProjectile(ProjectileTypeRock, startX, startY, vx16, vy16, 0, "player")
	if len(mgr.projectiles) != 1 {
		t.Fatalf("projectiles = %d; want 1", len(mgr.projectiles))
	}
	p := mgr.projectiles[0]
	if p.altitude != RockLaunchHeight {
		t.Errorf("initial altitude = %d; want launch height %d", p.altitude, RockLaunchHeight)
	}
	prevX, prevY := p.body.GetPosition16()

	var firstDX, firstDY, lastDX, lastDY int
	for i := 0; i < RockLifetimeFrames; i++ {
		p.Update()
		x, y := p.body.GetPosition16()
		dx, dy := x-prevX, y-prevY
		if i == 0 {
			firstDX, firstDY = dx, dy
		}
		if i == RockLifetimeFrames-1 {
			lastDX, lastDY = dx, dy
		}
		prevX, prevY = x, y
	}

	wantX := startX + vx16*RockLifetimeFrames
	wantY := startY + vy16*RockLifetimeFrames
	if prevX != wantX || prevY != wantY {
		t.Errorf("landing position = (%d,%d); want (%d,%d)", prevX, prevY, wantX, wantY)
	}
	if p.altitude != 0 {
		t.Errorf("landing altitude = %d; want 0 (below launch height %d)", p.altitude, RockLaunchHeight)
	}
	if firstDX <= 0 || firstDY >= 0 {
		t.Errorf("first step = (%d,%d); want positive X and negative Y", firstDX, firstDY)
	}
	if lastDX < 0 || lastDY > 0 {
		t.Errorf("last step = (%d,%d); want non-negative X and non-positive Y", lastDX, lastDY)
	}
	if firstDX <= lastDX {
		t.Errorf("first X step = %d, last X step = %d; want launch faster than landing", firstDX, lastDX)
	}
	if firstDX >= lastDX*2 {
		t.Errorf("first X step = %d, last X step = %d; want subtle ease-out, not abrupt", firstDX, lastDX)
	}
}

func TestRockProjectile_ArcHeightScalesWithThrowStrength(t *testing.T) {
	weakVX := int(math.Round(0.5 * 256 * float64(1<<4) / float64(RockLifetimeFrames)))
	strongVX := int(math.Round(2.0 * 256 * float64(1<<4) / float64(RockLifetimeFrames)))
	weakArc := defaultArcHeight(weakVX, -weakVX/2, RockLifetimeFrames)
	strongArc := defaultArcHeight(strongVX, -strongVX/2, RockLifetimeFrames)

	if weakArc <= 0 {
		t.Errorf("weak arc height = %d; want > 0", weakArc)
	}
	if strongArc <= weakArc*2 {
		t.Errorf("strong arc height = %d, weak = %d; want strong arc much higher", strongArc, weakArc)
	}

	for _, tc := range []struct {
		t    float64
		want float64
	}{
		{t: -0.1, want: 0},
		{t: 0, want: 0},
		{t: 0.5, want: 0.5625},
		{t: 1, want: 1},
		{t: 1.5, want: 1},
	} {
		if got := easeOutProgress(tc.t); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("easeOutProgress(%v) = %v; want %v", tc.t, got, tc.want)
		}
	}
}
