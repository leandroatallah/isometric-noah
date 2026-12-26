package gamesetup

import (
	"flag"
	"time"

	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/debug"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/timing"
)

const (
	// 16:9 canvas: 480x270 = 4x exact at 1080p, 8x at 4K, zero letterbox bars.
	ScreenWidth   = 480
	ScreenHeight  = 270
	DefaultVolume = 0.5
	MainFontFace  = "assets/fonts/pressstart2p.ttf"
	SmallFontFace = "assets/fonts/tiny5.ttf"
)

func NewConfig() *config.AppConfig {
	defaultPhysics := config.PhysicsConfig{
		SpeedMultiplier:       0.25,
		HorizontalInertia:     2.0,
		AirFrictionMultiplier: 0.5,
		AirControlMultiplier:  0.25,
		CoyoteTimeFrames:      timing.FromDuration(100 * time.Millisecond), // 6 frames
		JumpBufferFrames:      timing.FromDuration(100 * time.Millisecond), // 6 frames
		JumpForce:             4,
		JumpCutMultiplier:     0.5,
		UpwardGravity:         4,
		DownwardGravity:       5,
		MaxFallSpeed:          fp16.To16(2),
	}

	cfg := &config.AppConfig{
		ScreenWidth:  ScreenWidth,
		ScreenHeight: ScreenHeight,
		Physics:      defaultPhysics,

		DefaultVolume: DefaultVolume,

		MainFontFace:        MainFontFace,
		SmallFontFace:       SmallFontFace,
		ScreenFlipSpeed:     1.0 / 60.0,
		FadeHoldDuration:    0,
		FadeVisibleDuration: 0,
		Language:            "en",

		EnableTypingSounds:        true,
		TypingSoundVolume:         0.6,
		TypingSoundCooldownFrames: 15,
	}

	flag.BoolVar(&cfg.CamDebug, "cam-debug", false, "Enable camera debug")
	flag.BoolVar(&cfg.IsoLinearFilter, "iso-linear-filter", false, "Use linear filtering in isometric scenes (default: crisp nearest-neighbor)")
	flag.BoolVar(&cfg.CollisionBox, "collision-box", false, "Enable collision box debug")
	flag.BoolVar(&cfg.IgnoreCollisions, "ignore-collisions", false, "Allow the player to ignore collisions")
	flag.BoolVar(&cfg.SequenceDebug, "sequence-debug", false, "Enable sequence step-through debug (Enter: next, Esc: end)")
	flag.BoolVar(&cfg.NoSound, "no-sound", false, "Disable game sound")
	flag.BoolVar(&cfg.SkipIntro, "skip-intro", false, "Skip all intros and start in phases")
	flag.BoolVar(&cfg.Fullscreen, "fullscreen", false, "Start game in fullscreen mode")
	flag.StringVar(&cfg.Language, "lang", "en", "Initial language (en, pt-br)")
	flag.BoolVar(&cfg.EnableTypingSounds, "typing-sounds", true, "Enable typing sound effects")
	flag.Float64Var(&cfg.TypingSoundVolume, "typing-sound-volume", 0.6, "Typing sound effect volume multiplier")
	flag.IntVar(&cfg.TypingSoundCooldownFrames, "typing-sound-cooldown", 5, "Frames between typing sounds")
	flag.BoolVar(&cfg.SlowMo, "slow-mo", false, "Enable slow-motion debug mode (lowers effective TPS)")
	flag.Float64Var(&cfg.SlowMoFactor, "slow-mo-factor", 0.25, "Slow-motion TPS multiplier (clamped to [0.05, 1.0])")
	flag.BoolVar(&cfg.FastForward, "fast-forward", false, "Enable fast-forward debug mode (raises effective TPS)")
	flag.Float64Var(&cfg.FastForwardFactor, "fast-forward-factor", 4.0, "Fast-forward TPS multiplier (clamped to [1.0, 16.0])")

	return cfg
}

// RegisterDebugFlags binds CLI debug flag pointers (on the global config
// singleton) into the debug registry so the runtime overlay can toggle them.
// Must be called AFTER config.Set so the pointers reference the live config.
func RegisterDebugFlags() {
	c := config.Get()
	debug.Register("cam_debug", &c.CamDebug)
	debug.Register("iso_linear_filter", &c.IsoLinearFilter)
	debug.Register("collision_box", &c.CollisionBox)
	debug.Register("ignore_collisions", &c.IgnoreCollisions)
	debug.Register("sequence_debug", &c.SequenceDebug)
	debug.Register("slow_mo", &c.SlowMo)
	debug.Register("fast_forward", &c.FastForward)
}
