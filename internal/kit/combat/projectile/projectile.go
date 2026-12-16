// internal/engine/combat/projectile/projectile.go
package projectile

import (
	"math"

	contractsbody "github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	contractscombat "github.com/boilerplate/ebiten-template/internal/engine/contracts/combat"
	contractsvfx "github.com/boilerplate/ebiten-template/internal/engine/contracts/vfx"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	enginecombat "github.com/boilerplate/ebiten-template/internal/kit/combat"
)

// factioned is a file-local interface for entities that expose their faction.
type factioned interface {
	Faction() enginecombat.Faction
}

// idable is a file-local interface for entities that have an ID.
type idable interface {
	ID() string
}

// isPassthrough returns true if the body or its owner implements Passthrough.
func isPassthrough(other contractsbody.Collidable) bool {
	if other == nil {
		return false
	}
	if pt, ok := other.(contractsbody.Passthrough); ok && pt.IsPassthrough() {
		return true
	}
	if owner := other.Owner(); owner != nil {
		if pt, ok := owner.(contractsbody.Passthrough); ok && pt.IsPassthrough() {
			return true
		}
	}
	return false
}

// isProjectile checks whether other (or its owner) implements body.Projectile.
// Returns (true, interceptable) when it does, (false, false) otherwise.
func isProjectile(other contractsbody.Collidable) (bool, bool) {
	if other == nil {
		return false, false
	}
	if proj, ok := other.(contractsbody.Projectile); ok {
		return true, proj.Interceptable()
	}
	if owner := other.Owner(); owner != nil {
		if proj, ok := owner.(contractsbody.Projectile); ok {
			return true, proj.Interceptable()
		}
	}
	return false, false
}

// projectileBody wraps a contractsbody.Collidable and adds Interceptable so the
// trait is discoverable directly on the body registered in the physics space.
type projectileBody struct {
	contractsbody.Collidable
	interceptable bool
}

func (pb *projectileBody) Interceptable() bool { return pb.interceptable }

// projectile is the internal state of a spawned projectile.
type projectile struct {
	movable         contractsbody.Movable
	body            contractsbody.Collidable
	space           contractsbody.BodiesSpace
	speedX16        int
	speedY16        int
	vfxManager      contractsvfx.Manager
	impactEffect    string
	despawnEffect   string
	visual          string
	spent           bool
	lifetimeFrames  int // configured total lifetime (0 = infinite)
	currentLifetime int // frames remaining; only meaningful when lifetimeFrames > 0
	damage          int
	faction         enginecombat.Faction
	interceptable   bool
	parabolic       bool
	arcHeight       int
	launchHeight    int
	altitude        int
	landed          bool
	restFrames      int
	bounceElapsed   int
	landX16         int
	landY16         int
	bounceSlideX16  int
	bounceSlideY16  int
	startX16        int
	startY16        int
	easeOutStarted  bool
}

func (p *projectile) Interceptable() bool { return p.interceptable }

func (p *projectile) Update() {
	if p.landed {
		if p.bounceElapsed < RockBounceFrames {
			p.updateBounce()
			return
		}
		if p.restFrames > 0 {
			p.restFrames--
			if p.restFrames == 0 {
				p.spawnVFX(p.despawnEffect)
				p.space.QueueForRemoval(p.body)
			}
		}
		return
	}
	if p.parabolic {
		// Parabolic projectiles ignore collisions in flight and only resolve
		// them once they land at the end of their lifetime. Horizontal motion
		// eases out: quick at launch and slowing down toward landing while
		// covering the same total distance over the same number of frames.
		p.advanceParabolic()
		p.currentLifetime--
		p.updateArcAltitude()
		if p.currentLifetime <= 0 {
			p.altitude = 0
			p.land()
			return
		}
	} else {
		x, y := p.body.GetPosition16()
		x += p.speedX16
		y += p.speedY16
		p.body.SetPosition16(x, y)

		p.space.ResolveCollisions(p.body)

		// Lifetime tick: if lifetimeFrames > 0, decrement and despawn when expired.
		if p.lifetimeFrames > 0 {
			p.currentLifetime--
			if p.currentLifetime <= 0 {
				p.spawnVFX(p.despawnEffect)
				p.space.QueueForRemoval(p.body)
				return
			}
		}
	}

	provider := p.space.GetTilemapDimensionsProvider()
	if provider == nil {
		return
	}
	w := provider.GetTilemapWidth()
	h := provider.GetTilemapHeight()

	// Bounds are in fp16 units (scale factor 16: 1 pixel = 16 units)
	x, y := p.body.GetPosition16()
	if x < 0 || y < 0 || x > w<<4 || y > h<<4 {
		p.space.QueueForRemoval(p.body)
	}
}

// advanceParabolic moves the projectile to its ease-out position for the next
// frame. The cumulative curve starts fast and decelerates to zero at landing
// while preserving the configured total displacement (speed*lifetime).
func (p *projectile) advanceParabolic() {
	if p.lifetimeFrames <= 0 {
		return
	}
	x, y := p.body.GetPosition16()
	if !p.easeOutStarted {
		p.startX16 = x
		p.startY16 = y
		p.easeOutStarted = true
	}
	elapsed := p.lifetimeFrames - p.currentLifetime + 1
	if elapsed < 0 {
		elapsed = 0
	} else if elapsed > p.lifetimeFrames {
		elapsed = p.lifetimeFrames
	}
	progress := easeOutProgress(float64(elapsed) / float64(p.lifetimeFrames))
	totalX := float64(p.speedX16) * float64(p.lifetimeFrames)
	totalY := float64(p.speedY16) * float64(p.lifetimeFrames)
	p.body.SetPosition16(
		p.startX16+int(math.Round(totalX*progress)),
		p.startY16+int(math.Round(totalY*progress)),
	)
}

// easeOutProgress maps linear flight progress in [0, 1] to a subtle ease-out
// displacement: slightly faster at launch and slightly slower at landing,
// blended with linear motion so the flight still reads naturally.
func easeOutProgress(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	const easeStrength = 0.25
	return t + easeStrength*t*(1-t)
}

// updateArcAltitude raises the projectile from its launch height to the arc
// peak and back down to the ground at landing.
func (p *projectile) updateArcAltitude() {
	if p.lifetimeFrames <= 0 {
		p.altitude = 0
		return
	}
	progress := float64(p.lifetimeFrames-p.currentLifetime) / float64(p.lifetimeFrames)
	if progress < 0 {
		progress = 0
	} else if progress > 1 {
		progress = 1
	}
	base := float64(p.launchHeight) * (1 - progress)
	arc := 4 * float64(p.arcHeight) * progress * (1 - progress)
	p.altitude = int(math.Round(base + arc))
}

// updateBounce animates a small forward slide and hop after landing, then
// leaves the rock at its final resting position.
func (p *projectile) updateBounce() {
	p.bounceElapsed++
	progress := float64(p.bounceElapsed) / float64(RockBounceFrames)
	if progress > 1 {
		progress = 1
	}
	slide := easeOutProgress(progress)
	p.body.SetPosition16(
		p.landX16+int(math.Round(float64(p.bounceSlideX16)*slide)),
		p.landY16+int(math.Round(float64(p.bounceSlideY16)*slide)),
	)
	if p.bounceElapsed >= RockBounceFrames {
		p.altitude = 0
		return
	}
	p.altitude = int(math.Round(4 * float64(RockBounceHeight) * progress * (1 - progress)))
}

// land resolves collisions at the landing position once. A real target hit is
// handled by impact (damage + impact VFX + removal). Otherwise the rock lands
// on the ground (or an ignored passthrough item), rests briefly, and then
// despawns with its despawn VFX.
func (p *projectile) land() {
	if p.spent {
		return
	}
	p.space.ResolveCollisions(p.body)
	if p.spent {
		return
	}
	p.spent = true
	p.landed = true
	p.restFrames = RockGroundRestFrames
	p.bounceElapsed = 0
	p.landX16, p.landY16 = p.body.GetPosition16()
	p.bounceSlideX16, p.bounceSlideY16 = p.bounceSlide()
	if p.restFrames <= 0 && RockBounceFrames <= 0 {
		p.spawnVFX(p.despawnEffect)
		p.space.QueueForRemoval(p.body)
	}
}

// bounceSlide returns the fp16 forward displacement for the landing bounce
// along the projectile's travel direction.
func (p *projectile) bounceSlide() (dx16, dy16 int) {
	if p.lifetimeFrames <= 0 || RockBounceSlide <= 0 {
		return 0, 0
	}
	totalX := float64(p.speedX16) * float64(p.lifetimeFrames)
	totalY := float64(p.speedY16) * float64(p.lifetimeFrames)
	mag := math.Hypot(totalX, totalY)
	if mag == 0 {
		return 0, 0
	}
	slide := float64(RockBounceSlide * fp16.To16(1))
	return int(math.Round(totalX / mag * slide)), int(math.Round(totalY / mag * slide))
}

func (p *projectile) OnTouch(other contractsbody.Collidable) {
	p.impact(other)
}

func (p *projectile) OnBlock(other contractsbody.Collidable) {
	p.impact(other)
}

// impact handles the first non-ignored collision in a frame. A blocking body
// receives both OnTouch and OnBlock during one physics resolve, so the spent
// guard prevents applying damage and spawning the impact VFX twice.
func (p *projectile) impact(other contractsbody.Collidable) {
	if p.spent {
		return
	}
	if p.isOwner(other) {
		return
	}
	if isPassthrough(other) {
		return
	}
	if isProj, interceptable := isProjectile(other); isProj && !interceptable {
		return
	}
	p.spent = true
	p.applyDamage(other)
	p.spawnVFX(p.impactEffect)
	p.space.QueueForRemoval(p.body)
}

// isOwner returns true if the other body is the projectile's owner or belongs to it.
func (p *projectile) isOwner(other contractsbody.Collidable) bool {
	if other == nil {
		return false
	}
	owner := p.body.Owner()
	if owner == nil {
		return false
	}

	// Direct equality check
	if other == owner {
		return true
	}

	// Check if other's owner is our owner
	otherOwner := other.Owner()
	if otherOwner != nil && otherOwner == owner {
		return true
	}

	// Robust check via ID if available
	if ownerID, ok := owner.(idable); ok {
		targetID := ""
		if otherID, ok := other.(idable); ok {
			targetID = otherID.ID()
		} else if otherOwner != nil {
			if ooID, ok := otherOwner.(idable); ok {
				targetID = ooID.ID()
			}
		}

		if targetID != "" && targetID == ownerID.ID() {
			return true
		}
	}

	return false
}

// applyDamage resolves a Damageable from the hit body and calls TakeDamage,
// honouring faction and zero-damage guards. Safe on nil / non-damageable others.
func (p *projectile) applyDamage(other contractsbody.Collidable) {
	if p.damage == 0 {
		return
	}
	if other == nil {
		return
	}

	target, tFaction, ok := p.resolveDamageable(other)
	if !ok {
		return
	}

	// Faction gate: skip only when both sides are non-neutral AND equal.
	if p.faction != enginecombat.FactionNeutral &&
		tFaction != enginecombat.FactionNeutral &&
		p.faction == tFaction {
		return
	}

	target.TakeDamage(p.damage)
}

// resolveDamageable tries (1) the body itself, then (2) body.Owner().
// Returns the Damageable, the target's faction (FactionNeutral when not factioned),
// and whether resolution succeeded.
func (p *projectile) resolveDamageable(other contractsbody.Collidable) (contractscombat.Damageable, enginecombat.Faction, bool) {
	// Step 1: body itself.
	if d, ok := other.(contractscombat.Damageable); ok {
		f := enginecombat.FactionNeutral
		if fac, ok := other.(factioned); ok {
			f = fac.Faction()
		}
		return d, f, true
	}

	// Step 2: body.Owner().
	owner := other.Owner()
	if owner == nil {
		return nil, enginecombat.FactionNeutral, false
	}
	if d, ok := owner.(contractscombat.Damageable); ok {
		f := enginecombat.FactionNeutral
		if fac, ok := owner.(factioned); ok {
			f = fac.Faction()
		}
		return d, f, true
	}

	return nil, enginecombat.FactionNeutral, false
}

func (p *projectile) spawnVFX(typeKey string) {
	if p.vfxManager == nil || typeKey == "" {
		return
	}
	x16, y16 := p.body.GetPosition16()
	p.vfxManager.SpawnPuff(typeKey, float64(x16)/16.0, float64(y16)/16.0, 1, 0.0)
}
