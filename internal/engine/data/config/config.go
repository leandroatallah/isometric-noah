package config

import "time"

type PhysicsConfig struct {
	// SpeedMultiplier is a global multiplier for all actor speeds.
	SpeedMultiplier float64
	// HorizontalInertia controls the smoothness of horizontal movement. Higher values lead to more sliding.
	// 0.0 means instant movement.
	HorizontalInertia float64
	// AirFrictionMultiplier controls how much friction is applied in the air, as a factor of ground friction.
	// 0.0 means no air friction; 1.0 means same as ground.
	AirFrictionMultiplier float64
	// AirControlMultiplier controls how much acceleration is applied in the air.
	// < 1.0 for less air control, > 1.0 for more.
	AirControlMultiplier float64
	// CoyoteTimeFrames is the number of frames the player can still jump after leaving a ledge.
	CoyoteTimeFrames int
	// JumpBufferFrames is the number of frames a jump input is remembered before landing.
	JumpBufferFrames int
	// JumpForce is the initial vertical velocity applied when jumping.
	JumpForce int
	// JumpCutMultiplier is the factor applied to vertical velocity when the jump button is released mid-air.
	// Should be between 0.0 and 1.0.
	JumpCutMultiplier float64
	// UpwardGravity is the gravity force applied when the actor is moving up.
	UpwardGravity int
	// DownwardGravity is the gravity force applied when the actor is falling. A higher value than UpwardGravity creates a snappier jump.
	DownwardGravity int
	// MaxFallSpeed is the terminal velocity for falling.
	MaxFallSpeed int
}

type AppConfig struct {
	ScreenWidth  int
	ScreenHeight int
	Physics      PhysicsConfig

	// ResolutionN is the windowed resolution preset: N is the integer
	// multiple of the base canvas (ScreenWidth×ScreenHeight) applied via
	// ebiten.SetWindowSize and cycled by the options-menu Resolution row.
	// Values below 1 are treated as 1 (see window.ScaleN).
	ResolutionN int

	DefaultVolume float64

	MainFontFace  string
	SmallFontFace string

	CamDebug         bool
	IsoLinearFilter  bool // isometric scenes use linear filtering instead of crisp nearest-neighbor
	CollisionBox     bool
	IgnoreCollisions bool // player movement ignores obstacle collisions for debugging
	SequenceDebug    bool
	NoSound          bool
	SkipIntro        bool
	SkipSequences    bool
	Fullscreen       bool
	Language         string

	// DisableDebugHotkeys turns off all F-key debug handlers in the engine
	// Update loop (F1 debug overlay, F2 phase overlay, F3 slow-mo, F4
	// fast-forward, F5 actor inspector, F6 pause). Useful for release builds
	// or capture/streaming where the keys must reach the game.
	DisableDebugHotkeys bool

	SlowMo       bool    // when true, lower effective TPS by SlowMoFactor
	SlowMoFactor float64 // multiplier on ebiten.DefaultTPS, valid range (0,1]; clamped at apply time

	FastForward       bool    // when true, raise effective TPS by FastForwardFactor
	FastForwardFactor float64 // multiplier on ebiten.DefaultTPS, valid range [1,∞); clamped at apply time

	EnableTypingSounds        bool
	TypingSoundVolume         float64
	TypingSoundCooldownFrames int

	// Transition
	ScreenFlipSpeed     float64
	FadeHoldDuration    time.Duration // black screen before scene change
	FadeVisibleDuration time.Duration // black screen after scene change (before fade in)

	// HubGateMode controls how unavailable hub interactables are surfaced:
	// "hide" (default) suppresses the prompt, "disable" shows it but blocks
	// confirmation.
	HubGateMode string
}

// Package-level config singleton: loaded once at startup
//
//nolint:gochecknoglobals
var cfg AppConfig

func Set(newCfg *AppConfig) {
	if newCfg != nil {
		cfg = *newCfg
	}
}

func Get() *AppConfig {
	return &cfg
}
