// internal/engine/combat/projectile/manager.go
package projectile

import (
	"fmt"
	"image/color"
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	contractsvfx "github.com/boilerplate/ebiten-template/internal/engine/contracts/vfx"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	enginecombat "github.com/boilerplate/ebiten-template/internal/kit/combat"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// getDefaultBulletImg creates and returns a white 2x1 image.
// This is called per Draw to avoid global state.
func getDefaultBulletImg() *ebiten.Image {
	img := ebiten.NewImage(2, 1)
	img.Fill(color.White)
	return img
}

// getRockImg creates and returns the small thrown-rock sprite. The rock is a
// rounded pebble with a dark rim and a small highlight so it reads while in
// flight.
func getRockImg() *ebiten.Image {
	img := ebiten.NewImage(RockWidth, RockHeight)
	cx, cy := float32(RockWidth)/2, float32(RockHeight)/2
	radius := min(cx, cy) - 0.5
	vector.FillCircle(img, cx, cy, radius, color.RGBA{R: 122, G: 116, B: 108, A: 255}, true)
	vector.StrokeCircle(img, cx, cy, radius, 1, color.RGBA{R: 58, G: 54, B: 50, A: 255}, true)
	highlightOffset := radius * 0.4
	vector.FillCircle(img, cx-highlightOffset, cy-highlightOffset, radius*0.4, color.RGBA{R: 178, G: 172, B: 160, A: 255}, true)
	return img
}

// getFoodImg creates a small red-orange food morsel for thrown food.
func getFoodImg() *ebiten.Image {
	img := ebiten.NewImage(4, 4)
	vector.FillRect(img, 0, 0, 4, 4, color.RGBA{R: 214, G: 68, B: 68, A: 255}, false)
	vector.FillRect(img, 1, 0, 2, 1, color.RGBA{R: 244, G: 140, B: 120, A: 255}, false)
	return img
}

// projectileImage returns the draw image and its dimensions for a projectile.
// Non-rock and non-food projectiles keep the original white 2x1 bullet.
func projectileImage(p *projectile) (*ebiten.Image, int, int) {
	switch p.visual {
	case RockVisual:
		return getRockImg(), RockWidth, RockHeight
	case FoodVisual:
		return getFoodImg(), 4, 4
	default:
		return getDefaultBulletImg(), 2, 1
	}
}

// Manager handles the lifecycle of all projectiles in the game.
type Manager struct {
	projectiles   []*projectile
	space         body.BodiesSpace
	counter       int
	vfxManager    contractsvfx.Manager
	impactEffect  string
	despawnEffect string
}

// NewManager creates a new projectile manager.
func NewManager(space body.BodiesSpace) *Manager {
	return &Manager{
		projectiles:   make([]*projectile, 0),
		space:         space,
		impactEffect:  "bullet_impact",
		despawnEffect: "bullet_despawn",
	}
}

// SetVFXManager sets the VFX manager to be used for projectile effects.
func (m *Manager) SetVFXManager(v contractsvfx.Manager) {
	m.vfxManager = v
}

// Spawn creates a new projectile and registers it in the physics space.
func (m *Manager) Spawn(cfg interface{}, x16, y16, vx16, vy16 int, owner interface{}) {
	config, ok := cfg.(ProjectileConfig)
	if !ok {
		return
	}

	m.counter++
	id := fmt.Sprintf("bullet_%d", m.counter)

	baseBody := bodyphysics.NewBody(bodyphysics.NewRect(0, 0, config.Width, config.Height))
	baseBody.SetID(id)
	baseBody.SetPosition16(x16, y16)

	movableBody := bodyphysics.NewMovableBody(baseBody)
	collidableBody := bodyphysics.NewCollidableBody(baseBody)
	collidableBody.SetOwner(owner)

	b := bodyphysics.NewCollidableBodyFromRect(baseBody.GetShape())
	x, y := baseBody.GetPositionMin()
	b.SetPosition(x, y)
	b.SetID(fmt.Sprintf("%v_COLLISION_0", id))
	collidableBody.AddCollision(b)

	lifetime := max(config.LifetimeFrames, 0)

	impactEffect := config.ImpactEffect
	if impactEffect == "" && config.LifetimeFrames == 0 {
		impactEffect = m.impactEffect
	}
	despawnEffect := config.DespawnEffect
	if despawnEffect == "" && config.LifetimeFrames == 0 {
		despawnEffect = m.despawnEffect
	}

	arcHeight := 0
	if config.Parabolic && lifetime > 0 {
		arcHeight = config.ArcHeight
		if arcHeight <= 0 {
			arcHeight = defaultArcHeight(vx16, vy16, lifetime)
		}
	}

	faction := config.Faction
	if faction == enginecombat.FactionNeutral && owner != nil {
		if f, ok := owner.(factioned); ok {
			faction = f.Faction()
		}
	}

	// Wrap the collidable body so the Projectile trait is discoverable on the body itself.
	wrappedBody := &projectileBody{
		Collidable:    collidableBody,
		interceptable: config.Interceptable,
	}

	p := &projectile{
		movable:         movableBody,
		body:            wrappedBody,
		space:           m.space,
		speedX16:        vx16,
		speedY16:        vy16,
		vfxManager:      m.vfxManager,
		impactEffect:    impactEffect,
		despawnEffect:   despawnEffect,
		visual:          config.Visual,
		lifetimeFrames:  lifetime,
		currentLifetime: lifetime,
		damage:          config.Damage,
		faction:         faction,
		interceptable:   config.Interceptable,
		parabolic:       config.Parabolic && lifetime > 0,
		arcHeight:       arcHeight,
		launchHeight:    config.LaunchHeight,
	}
	if p.parabolic && p.launchHeight < 0 {
		p.launchHeight = 0
	}
	if p.parabolic {
		p.altitude = p.launchHeight
	}

	// Register collision callbacks
	wrappedBody.SetTouchable(p)

	m.projectiles = append(m.projectiles, p)
	m.space.AddBody(wrappedBody)
}

// SpawnProjectile implements the ProjectileManager interface. Unknown types
// keep the original white 2x1 bullet behaviour; the rock type gets the tuned
// preset (size, damage, visual, VFX, finite lifetime).
func (m *Manager) SpawnProjectile(projectileType string, x16, y16, vx16, vy16, damage int, owner interface{}) {
	cfg := ProjectileConfig{Width: 2, Height: 1, Damage: damage}
	switch projectileType {
	case ProjectileTypeRock:
		if damage <= 0 {
			damage = RockDamage
		}
		cfg = ProjectileConfig{
			Width:          RockWidth,
			Height:         RockHeight,
			Damage:         damage,
			Visual:         RockVisual,
			ImpactEffect:   RockImpactEffect,
			DespawnEffect:  RockDespawnEffect,
			LifetimeFrames: RockLifetimeFrames,
			Parabolic:      true,
			LaunchHeight:   RockLaunchHeight,
		}
	case ProjectileTypeFood:
		cfg = ProjectileConfig{
			Width:          4,
			Height:         4,
			Damage:         0,
			Visual:         FoodVisual,
			ImpactEffect:   RockImpactEffect,
			DespawnEffect:  RockDespawnEffect,
			LifetimeFrames: RockLifetimeFrames,
			Parabolic:      true,
			LaunchHeight:   RockLaunchHeight,
		}
	}
	m.Spawn(cfg, x16, y16, vx16, vy16, owner)
}

// Update advances all active projectiles and removes those that are despawned.
func (m *Manager) Update() {
	// First, update all projectiles
	for _, p := range m.projectiles {
		p.Update()
	}

	// Process any queued removals
	m.space.ProcessRemovals()

	// Then, remove projectiles whose bodies are no longer in the space
	activeProjectiles := m.projectiles[:0]
	for _, p := range m.projectiles {
		// Check if the body is still managed by the space
		if m.isBodyInSpace(p.body) {
			activeProjectiles = append(activeProjectiles, p)
		}
	}
	m.projectiles = activeProjectiles
}

// isBodyInSpace checks if the given body is still present in the BodiesSpace.
func (m *Manager) isBodyInSpace(b body.Collidable) bool {
	return m.space.Find(b.ID()) != nil
}

// defaultArcHeight derives the peak altitude in world pixels from the
// projectile's total lateral travel, so weak short throws stay low while
// stronger long throws arc higher.
func defaultArcHeight(vx16, vy16, lifetimeFrames int) int {
	if lifetimeFrames <= 0 {
		return 0
	}
	unit := float64(fp16.To16(1))
	dx := float64(vx16) * float64(lifetimeFrames) / unit
	dy := float64(vy16) * float64(lifetimeFrames) / unit
	return int(math.Round(math.Hypot(dx, dy) * RockArcHeightFactor))
}

// Draw renders all active projectiles to the screen.
// Note: As specified in the interface, this does not take a camera.
// For world-space rendering, the caller is expected to provide a translated screen
// or the interface should be updated to include a camera.
func (m *Manager) Draw(screen *ebiten.Image) {
	for _, p := range m.projectiles {
		img, _, _ := projectileImage(p)
		opts := &ebiten.DrawImageOptions{}
		x, y := p.body.GetPositionMin()
		opts.GeoM.Translate(float64(x), float64(y)-float64(p.altitude))
		screen.DrawImage(img, opts)
	}
}

// DrawWithOffset renders all active projectiles with camera offset applied.
func (m *Manager) DrawWithOffset(screen *ebiten.Image, camX, camY float64) {
	for _, p := range m.projectiles {
		img, _, _ := projectileImage(p)
		opts := &ebiten.DrawImageOptions{}
		x, y := p.body.GetPositionMin()
		opts.GeoM.Translate(float64(x)-camX, float64(y)-float64(p.altitude)-camY)
		screen.DrawImage(img, opts)
	}
}

// DrawProjected renders projectiles through the isometric projection and then
// applies the camera offset. It is the isometric scene's draw path; the flat
// Draw/DrawWithOffset methods remain for the other genres.
func (m *Manager) DrawProjected(
	screen *ebiten.Image, cfg isometrickit.IsoConfig, camX, camY float64,
) {
	for _, p := range m.projectiles {
		img, w, h := projectileImage(p)
		sx, sy := projectileScreenPositionAtAltitude(cfg, p.body, float64(p.altitude))
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Translate(sx-float64(w)/2-camX, sy-float64(h)/2-camY)
		screen.DrawImage(img, opts)
	}
}

// projectileScreenPosition projects the center of a projectile body's world
// rectangle into isometric screen space (before camera offset).
func projectileScreenPosition(cfg isometrickit.IsoConfig, b body.Collidable) (float64, float64) {
	return projectileScreenPositionAtAltitude(cfg, b, 0)
}

// projectileScreenPositionAtAltitude projects the projectile center with an
// altitude offset (pixels above the ground plane).
func projectileScreenPositionAtAltitude(cfg isometrickit.IsoConfig, b body.Collidable, altitude float64) (float64, float64) {
	x16, y16 := b.GetPosition16()
	shape := b.GetShape()
	unit := float64(fp16.To16(1))
	wx := float64(x16)/unit + float64(shape.Width())/2
	wy := float64(y16)/unit + float64(shape.Height())/2
	return cfg.WorldToScreenF(wx, wy, altitude)
}

// DrawCollisionBoxesWithOffset renders each active projectile's collision box
// using the given camera-space draw helper. The helper is invoked once per
// active projectile body.
func (m *Manager) DrawCollisionBoxesWithOffset(draw func(b body.Collidable)) {
	if draw == nil {
		return
	}
	for _, p := range m.projectiles {
		draw(p.body)
	}
}

// Clear removes all projectiles and their bodies from the physics space.
func (m *Manager) Clear() {
	for _, p := range m.projectiles {
		m.space.RemoveBody(p.body)
	}
	m.projectiles = m.projectiles[:0]
}
