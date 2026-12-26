// internal/engine/combat/projectile/config.go
package projectile

import enginecombat "github.com/boilerplate/ebiten-template/internal/kit/combat"

// ProjectileTypeRock is the projectile type used by Noah's throw skill.
const ProjectileTypeRock = "rock"

// ProjectileTypeFood is the thrown food item used for wolf taming.
const ProjectileTypeFood = "food"

// Rock projectile tuning. The skill layer shares RockLifetimeFrames so a rock
// launched at a given speed travels exactly the intended distance.
const (
	RockWidth           = 3
	RockHeight          = 3
	RockDamage          = 1
	RockVisual          = "rock"
	FoodVisual          = "food"
	RockImpactEffect    = "rock_impact"
	RockDespawnEffect   = "rock_despawn"
	RockLifetimeFrames  = 36
	RockArcHeightFactor = 0.15
	// RockLaunchHeight is the rock's initial height above the ground plane.
	// The rock falls below this height to land at altitude 0.
	RockLaunchHeight = 24
	// RockGroundRestFrames is how long a rock remains visible on the ground
	// after its landing bounce finishes.
	RockGroundRestFrames = 30
	// RockBounceFrames is the small post-landing bounce duration.
	RockBounceFrames = 12
	// RockBounceHeight is the bounce peak altitude in world pixels.
	RockBounceHeight = 12
	// RockBounceSlide is the forward ground travel during the bounce in world
	// pixels.
	RockBounceSlide = 16
)

// ProjectileConfig defines the basic properties for spawning a projectile.
type ProjectileConfig struct {
	Width          int
	Height         int
	Damage         int
	Visual         string               `json:"visual,omitempty"`          // "" = default white bullet
	Faction        enginecombat.Faction `json:"faction,omitempty"`         // default 0 = Neutral
	ImpactEffect   string               `json:"impact_effect,omitempty"`   // VFX type for collision impacts
	DespawnEffect  string               `json:"despawn_effect,omitempty"`  // VFX type for lifetime expiration
	LifetimeFrames int                  `json:"lifetime_frames,omitempty"` // 0 = infinite (backward compat)
	Interceptable  bool                 `json:"interceptable,omitempty"`   // true = can be hit by other projectiles
	Parabolic      bool                 `json:"parabolic,omitempty"`       // true = arc flight, collide only on landing
	ArcHeight      int                  `json:"arc_height,omitempty"`      // peak altitude in world pixels (0 = derived)
	LaunchHeight   int                  `json:"launch_height,omitempty"`   // initial altitude above ground (0 = ground)
}
