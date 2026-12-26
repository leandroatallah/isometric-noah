package kitskills

import (
	"math"
	"time"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	physicsmovement "github.com/boilerplate/ebiten-template/internal/engine/physics/movement"
	"github.com/boilerplate/ebiten-template/internal/engine/skill"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/timing"
	kitcombatprojectile "github.com/boilerplate/ebiten-template/internal/kit/combat/projectile"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// ThrowMinHold is the shortest hold that reaches the minimum throw range.
	ThrowMinHold = 150 * time.Millisecond
	// ThrowMaxHold is the hold at which the throw reaches maximum range.
	ThrowMaxHold = 700 * time.Millisecond
	// ThrowMinTiles and ThrowMaxTiles bound the rock's flight distance.
	ThrowMinTiles = 0.5
	ThrowMaxTiles = 2.0

	// ThrowCooldown is the minimum delay between releasing one throw and
	// starting the next charge.
	ThrowCooldown = 500 * time.Millisecond

	// ThrowReleaseRoot is how long movement stays rooted after a successful
	// throw release, so the player does not walk off together with the rock.
	ThrowReleaseRoot = 200 * time.Millisecond

	// throwFallbackTPS keeps charge timing deterministic when the engine has not
	// reported a TPS yet (for example headless tests).
	throwFallbackTPS = 60
)

// ProjectileSpawner is the subset of the projectile manager the throw skill
// needs. *projectile.Manager satisfies it.
type ProjectileSpawner interface {
	SpawnProjectile(projectileType string, x16, y16, vx16, vy16, damage int, owner interface{})
}

// IsoThrowSkill lets a character hold the shoot key to charge a rock throw and
// release it to fire. Releases shorter than ThrowMinHold cancel the throw.
// The hold duration maps to a flight distance of 0.5-2 tiles between
// ThrowMinHold and ThrowMaxHold; longer holds clamp to 2 tiles. After a throw,
// a ThrowCooldown delay blocks starting the next charge.
type IsoThrowSkill struct {
	skill.SkillBase
	projectiles       ProjectileSpawner
	tileW             int
	tileH             int
	held              bool
	holdFrames        int
	cooldown          int
	releaseRootFrames int
	throwConfig       func() (projectileType string, damage int, allowed bool)
	onRelease         func(projectileType string, landingX, landingY int)
}

// NewIsoThrowSkill creates a throw skill that spawns rocks through spawner.
// A nil spawner is allowed (the skill still tracks charging state).
func NewIsoThrowSkill(spawner ProjectileSpawner) *IsoThrowSkill {
	s := &IsoThrowSkill{
		projectiles: spawner,
		tileW:       1,
		tileH:       1,
	}
	s.SetState(skill.StateReady)
	return s
}

// SetThrowConfig installs the per-frame throw settings. The function returns
// the projectile type, the damage, and whether a throw is allowed. A nil
// function keeps the default rock throw.
func (s *IsoThrowSkill) SetThrowConfig(fn func() (projectileType string, damage int, allowed bool)) {
	s.throwConfig = fn
}

// SetOnRelease installs a callback called after a successful throw release
// with the projectile type and the world-pixel landing point.
func (s *IsoThrowSkill) SetOnRelease(fn func(projectileType string, landingX, landingY int)) {
	s.onRelease = fn
}

// SetProjection configures the isometric tile geometry used to turn the
// character's screen facing into a world-space throw direction.
func (s *IsoThrowSkill) SetProjection(tileW, tileH int, _ float64) {
	if tileW <= 0 {
		tileW = 1
	}
	if tileH <= 0 {
		tileH = 1
	}
	s.tileW = tileW
	s.tileH = tileH
}

// Update delegates to SkillBase; charging is driven entirely by HandleInput.
func (s *IsoThrowSkill) Update(b body.MovableCollidable, model physicsmovement.MovementModel) {
	s.SkillBase.Update(b, model)
}

// ActivationKey returns the key that charges the throw.
func (s *IsoThrowSkill) ActivationKey() ebiten.Key {
	return ebiten.KeyX
}

// IsActive reports whether the throw is currently charging (shoot held).
func (s *IsoThrowSkill) IsActive() bool {
	return s.held
}

// IsCharging reports whether the throw is currently charging.
func (s *IsoThrowSkill) IsCharging() bool {
	return s.held
}

// HoldFrames returns how many frames the throw has been held while charging.
func (s *IsoThrowSkill) HoldFrames() int {
	return s.holdFrames
}

// CooldownRemaining returns how many frames remain before the next charge can
// start.
func (s *IsoThrowSkill) CooldownRemaining() int {
	return s.cooldown
}

// ReleaseRootRemaining returns how many frames movement remains rooted after
// the last successful throw release.
func (s *IsoThrowSkill) ReleaseRootRemaining() int {
	return s.releaseRootFrames
}

// ShouldRootMovement reports whether the throw should suppress movement this
// frame. It predicts a fresh Shoot press (including the frame where cooldown
// reaches zero), stays true through the release frame, and holds briefly after
// release so the thrower stays planted while the rock leaves.
func (s *IsoThrowSkill) ShouldRootMovement() bool {
	if s.held || s.releaseRootFrames > 0 {
		return true
	}
	return s.cooldown <= 1 && input.CommandsReader().Shoot
}

// ChargeRatio returns the current throw strength in [0, 1], where 0 is the
// minimum range and 1 is the maximum range. It is 0 while not charging.
func (s *IsoThrowSkill) ChargeRatio() float64 {
	if !s.held {
		return 0
	}
	return ThrowChargeRatioForFrames(s.holdFrames, timing.TPS())
}

// HandleInput tracks the shoot key: press starts charging, continued hold
// accumulates frames, and release launches the rock in the character's current
// facing direction when the hold reached ThrowMinHold. Earlier releases cancel
// the charge. A ThrowCooldown delay after each throw blocks charging; blocked
// or immobile characters also cancel the charge.
func (s *IsoThrowSkill) HandleInput(b body.MovableCollidable, model physicsmovement.MovementModel, _ body.BodiesSpace) {
	if s.cooldown > 0 {
		s.cooldown--
	}
	if s.releaseRootFrames > 0 {
		s.releaseRootFrames--
	}
	if blocker, ok := model.(physicsmovement.InputBlocker); ok && blocker.IsInputBlocked() {
		s.cancelCharge()
		return
	}
	if b.Immobile() {
		s.cancelCharge()
		return
	}

	cmds := input.CommandsReader()
	if cmds.Shoot {
		if s.cooldown > 0 {
			return
		}
		if !s.held {
			if !s.throwAllowed() {
				return
			}
			s.held = true
			s.holdFrames = 1
			return
		}
		s.holdFrames++
		return
	}

	if !s.held {
		return
	}

	frames := s.holdFrames
	s.held = false
	s.holdFrames = 0
	if !ThrowHasMinHold(frames, timing.TPS()) {
		return
	}
	if s.throwProjectile(b, frames) {
		s.cooldown = ThrowCooldownFrames(timing.TPS())
		s.releaseRootFrames = ThrowReleaseRootFrames(timing.TPS())
	}
}

func (s *IsoThrowSkill) cancelCharge() {
	s.held = false
	s.holdFrames = 0
}

func (s *IsoThrowSkill) throwAllowed() bool {
	if s.throwConfig == nil {
		return true
	}
	_, _, allowed := s.throwConfig()
	return allowed
}

func (s *IsoThrowSkill) throwProjectile(b body.MovableCollidable, holdFrames int) bool {
	if s.projectiles == nil || b == nil {
		return false
	}
	projectileType, damage, allowed := kitcombatprojectile.ProjectileTypeRock, kitcombatprojectile.RockDamage, true
	if s.throwConfig != nil {
		projectileType, damage, allowed = s.throwConfig()
	}
	if !allowed {
		return false
	}

	tiles := ThrowTilesForFrames(holdFrames, timing.TPS())
	dx, dy := s.directionWorld(s.facing(b))
	worldX := dx * tiles
	worldY := dy * tiles

	const lifetime = float64(kitcombatprojectile.RockLifetimeFrames)
	unit := float64(fp16.To16(1))
	vx16 := int(math.Round(worldX * unit / lifetime))
	vy16 := int(math.Round(worldY * unit / lifetime))

	x16, y16 := b.GetPosition16()
	s.projectiles.SpawnProjectile(projectileType, x16, y16, vx16, vy16, damage, b)
	if s.onRelease != nil {
		landX := fp16.From16(x16 + vx16*kitcombatprojectile.RockLifetimeFrames)
		landY := fp16.From16(y16 + vy16*kitcombatprojectile.RockLifetimeFrames)
		s.onRelease(projectileType, landX, landY)
	}
	return true
}

type directionReader interface {
	Direction() (animation.Direction8, bool)
}

func (s *IsoThrowSkill) facing(b body.MovableCollidable) animation.Direction8 {
	if reader, ok := b.(directionReader); ok {
		if dir, resolved := reader.Direction(); resolved {
			return dir
		}
	}
	return animation.DirectionE
}

// directionWorld converts an isometric screen facing to one world-space tile
// step. The vectors are the inverse of IsoConfig.ScreenVectorFromWorld: for
// example world +X projects to screen SE, world +Y to SW, and +X-Y to E.
func (s *IsoThrowSkill) directionWorld(dir animation.Direction8) (float64, float64) {
	tw := float64(s.tileWidthOr1())
	th := float64(s.tileHeightOr1())
	switch dir {
	case animation.DirectionSE:
		return tw, 0
	case animation.DirectionS:
		return tw, th
	case animation.DirectionSW:
		return 0, th
	case animation.DirectionW:
		return -tw, th
	case animation.DirectionNW:
		return -tw, 0
	case animation.DirectionN:
		return -tw, -th
	case animation.DirectionNE:
		return 0, -th
	default: // DirectionE
		return tw, -th
	}
}

func (s *IsoThrowSkill) tileWidthOr1() int {
	if s.tileW <= 0 {
		return 1
	}
	return s.tileW
}

func (s *IsoThrowSkill) tileHeightOr1() int {
	if s.tileH <= 0 {
		return 1
	}
	return s.tileH
}

// ThrowChargeSeconds converts a hold frame count to seconds at tps, falling
// back to 60 TPS when tps is not positive.
func ThrowChargeSeconds(frames, tps int) float64 {
	tps = throwTPS(tps)
	if frames < 0 {
		frames = 0
	}
	return float64(frames) / float64(tps)
}

func throwTPS(tps int) int {
	if tps <= 0 {
		return throwFallbackTPS
	}
	return tps
}

func throwFramesCeil(d time.Duration, tps int) int {
	tps = throwTPS(tps)
	ns := int64(d) * int64(tps)
	second := int64(time.Second)
	return int((ns + second - 1) / second)
}

// ThrowMinHoldFrames returns the minimum hold in frames at tps (rounded up).
func ThrowMinHoldFrames(tps int) int {
	return throwFramesCeil(ThrowMinHold, tps)
}

// ThrowCooldownFrames returns the throw cooldown in frames at tps (rounded up).
func ThrowCooldownFrames(tps int) int {
	return throwFramesCeil(ThrowCooldown, tps)
}

// ThrowReleaseRootFrames returns the post-release movement root duration in
// frames at tps (rounded up).
func ThrowReleaseRootFrames(tps int) int {
	return throwFramesCeil(ThrowReleaseRoot, tps)
}

// ThrowHasMinHold reports whether a hold of frames at tps is long enough to
// launch a rock instead of canceling the charge.
func ThrowHasMinHold(frames, tps int) bool {
	return frames >= ThrowMinHoldFrames(tps)
}

// ThrowTilesForFrames maps a held duration to a throw distance in tiles.
// Durations below ThrowMinHold clamp to ThrowMinTiles; durations above
// ThrowMaxHold clamp to ThrowMaxTiles; between them the range scales linearly.
func ThrowTilesForFrames(frames, tps int) float64 {
	seconds := ThrowChargeSeconds(frames, tps)
	minSeconds := ThrowMinHold.Seconds()
	maxSeconds := ThrowMaxHold.Seconds()
	if seconds <= minSeconds {
		return ThrowMinTiles
	}
	if seconds >= maxSeconds {
		return ThrowMaxTiles
	}
	t := (seconds - minSeconds) / (maxSeconds - minSeconds)
	return ThrowMinTiles + t*(ThrowMaxTiles-ThrowMinTiles)
}

// ThrowChargeRatioForFrames maps a held duration to [0, 1] charge strength
// over the ThrowMinHold..ThrowMaxHold window.
func ThrowChargeRatioForFrames(frames, tps int) float64 {
	seconds := ThrowChargeSeconds(frames, tps)
	minSeconds := ThrowMinHold.Seconds()
	maxSeconds := ThrowMaxHold.Seconds()
	if seconds <= minSeconds {
		return 0
	}
	if seconds >= maxSeconds {
		return 1
	}
	return (seconds - minSeconds) / (maxSeconds - minSeconds)
}
