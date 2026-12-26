package gameplayer

import (
	"image"
	"image/color"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	"github.com/boilerplate/ebiten-template/internal/engine/render/sprites"
	kitactors "github.com/boilerplate/ebiten-template/internal/kit/actors"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	kitskills "github.com/boilerplate/ebiten-template/internal/kit/skills"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// NoahSpritePath is the Noah sprite/stats definition shared by all genres.
	NoahSpritePath = "assets/entities/player/noah.json"

	// NoahMountSpritePath is the cow mount sprite definition.
	NoahMountSpritePath = "assets/entities/npcs/cow.json"

	// NoahHorseMountSpritePath is the horse mount sprite definition.
	NoahHorseMountSpritePath = "assets/entities/npcs/horse.json"

	// HorseMountScreenSpeed is the faster horizontal-screen pace while riding
	// the horse mount.
	HorseMountScreenSpeed = 2.0

	// NoahScreenSpeed is the tuned pace on the horizontal screen axis, in
	// pixels per frame. Diagonal and vertical movement are scaled from it.
	NoahScreenSpeed = 1.45

	// MountScreenSpeed is the slower horizontal-screen pace while riding the
	// cow mount.
	MountScreenSpeed = 0.9

	// Mount composite layout: 32x32 cow and rider frames stacked into a taller
	// canvas so the rider sits above the cow without clipping.
	mountFrameSize       = 32
	mountCompositeHeight = 40
	mountCowOffsetY      = 8
	mountRiderOffsetY    = 0

	// NoahVerticalSpeedFactor keeps vertical movement a little slower than
	// horizontal. 1 makes both equal; TileH/TileW (0.5 for the demo map) would
	// be physically constant ground speed.
	NoahVerticalSpeedFactor = 0.8
)

// NoahPlayer is the game-layer isometric Noah actor. It embeds the kit
// IsoCharacter (IsoMovementSkill on the beat-em-up movement model) and adds the
// player-facing wiring shared with CodyPlayer and ClimberPlayer: inventory,
// sprite data access and hurt/death handling.
//
// Combat wiring is intentionally omitted for now; the taming stories add it.
type NoahPlayer struct {
	*isoactor.IsoCharacter
	baseSpeed    int
	spriteData   *schemas.SpriteData
	inventory    interface{}
	throwSkill   *kitskills.IsoThrowSkill
	mounted      bool
	mountKind    string
	mountSprites map[string]sprites.SpriteEntity
	mountRates   map[string]int
	mountFrames  int
	composite    *ebiten.Image

	*kitactors.PlayerDeathBehavior
}

// NewNoahPlayer builds Noah for the isometric phase, using cfg as the diamond
// projection for both movement and screen projection.
func NewNoahPlayer(ctx *app.AppContext, cfg isometrickit.IsoConfig) (*NoahPlayer, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[actors.StatData](ctx.Assets, NoahSpritePath)
	if err != nil {
		return nil, err
	}

	stateMap, err := builder.BuildStateMap(spriteData)
	if err != nil {
		return nil, err
	}

	character, err := isoactor.NewIsoCharacter(
		ctx,
		ctx.Assets,
		stateMap,
		spriteData,
		builder.BodyRectFromSpriteData(spriteData),
		nil,
		cfg,
	)
	if err != nil {
		return nil, err
	}

	player := &NoahPlayer{
		IsoCharacter: character,
	}
	player.SetOwner(player)
	character.SetOwner(player)

	if err = builder.ConfigureCharacter(player, spriteData, statData, stateMap, "player"); err != nil {
		return nil, err
	}

	throwSkill := kitskills.NewIsoThrowSkill(ctx.ProjectileManager)
	throwSkill.SetProjection(cfg.TileW, cfg.TileH, cfg.ScaleOr1())
	player.GetCharacter().AddSkill(throwSkill)
	player.SetMovementRootedSource(throwSkill.ShouldRootMovement)
	player.throwSkill = throwSkill

	player.baseSpeed = player.Speed()

	// Fractional screen speed keeps the iso feel tunable independently of the
	// shared Noah stats used by the other genres.
	player.SetScreenSpeed(NoahScreenSpeed)
	player.SetVerticalSpeedFactor(NoahVerticalSpeedFactor)
	// IsoMovementSkill sets velocity directly. MaxSpeed 0 disables the model's
	// scalar world-space cap, which would otherwise clip the longer world
	// vectors needed to move straight up/down on screen.
	if err = player.SetMaxSpeed(0); err != nil {
		return nil, err
	}
	player.RefreshCollisions()

	player.PlayerDeathBehavior = kitactors.NewPlayerDeathBehavior(player)
	player.spriteData = &spriteData

	if err = player.loadMountSprites(ctx); err != nil {
		return nil, err
	}

	return player, nil
}

// loadMountSprites loads the cow and horse mount sprite sheets once at
// construction.
func (p *NoahPlayer) loadMountSprites(ctx *app.AppContext) error {
	p.mountSprites = make(map[string]sprites.SpriteEntity, 2)
	p.mountRates = make(map[string]int, 2)
	paths := map[string]string{
		"cow":   NoahMountSpritePath,
		"horse": NoahHorseMountSpritePath,
	}
	for kind, path := range paths {
		mountData, _, err := jsonutil.ParseSpriteAndStats[actors.StatData](ctx.Assets, path)
		if err != nil {
			return err
		}
		stateMap, err := builder.BuildStateMap(mountData)
		if err != nil {
			return err
		}
		sheets, err := sprites.GetSpritesFromAssets(ctx.Assets, mountData.Assets, stateMap)
		if err != nil {
			return err
		}
		p.mountSprites[kind] = sprites.NewSpriteEntity(sheets)
		rate := mountData.FrameRate
		if rate <= 0 {
			rate = 1
		}
		p.mountRates[kind] = rate
	}
	return nil
}

// SetMounted toggles the cow-mount composite and slower mounted speed. It is
// idempotent and nil-safe.
func (p *NoahPlayer) SetMounted(mounted bool) {
	if mounted {
		p.SetMountKind("cow", MountScreenSpeed)
		return
	}
	if p == nil || p.IsoCharacter == nil {
		return
	}
	p.mounted = false
	p.mountKind = ""
	p.SetScreenSpeed(NoahScreenSpeed)
}

// SetMountKind mounts Noah on the requested species with the given horizontal
// screen speed. Unknown kinds fall back to cow. A non-positive speed uses the
// species default, and nil is a no-op.
func (p *NoahPlayer) SetMountKind(kind string, speed float64) {
	if p == nil || p.IsoCharacter == nil {
		return
	}
	if kind != "cow" && kind != "horse" {
		kind = "cow"
	}
	if _, ok := p.mountSprites[kind]; !ok {
		kind = "cow"
	}
	if speed <= 0 {
		if kind == "horse" {
			speed = HorseMountScreenSpeed
		} else {
			speed = MountScreenSpeed
		}
	}
	p.mounted = true
	p.mountKind = kind
	p.SetScreenSpeed(speed)
}

// MountKind returns the active mount sprite kind ("cow" or "horse"), or an
// empty string when not mounted.
func (p *NoahPlayer) MountKind() string {
	if p == nil || !p.mounted {
		return ""
	}
	return p.mountKind
}

// Mounted reports whether Noah is currently riding the cow mount.
func (p *NoahPlayer) Mounted() bool {
	if p == nil {
		return false
	}
	return p.mounted
}

// Image returns the composite cow+rider frame while mounted, else the normal
// Noah frame.
func (p *NoahPlayer) Image() *ebiten.Image {
	if p == nil || p.IsoCharacter == nil {
		return nil
	}
	if !p.mounted {
		return p.Character.Image()
	}
	cow := p.mountImage()
	rider := p.Character.Image()
	if cow == nil && rider == nil {
		return nil
	}
	if p.composite == nil {
		p.composite = ebiten.NewImage(mountFrameSize, mountCompositeHeight)
	}
	p.composite.Fill(color.RGBA{})
	if cow != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(0, mountCowOffsetY)
		p.composite.DrawImage(cow, op)
	}
	if rider != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(0, mountRiderOffsetY)
		p.composite.DrawImage(rider, op)
	}
	return p.composite
}

// mountImage returns the current cow frame matching Noah's movement state and
// facing.
func (p *NoahPlayer) mountImage() *ebiten.Image {
	if p == nil {
		return nil
	}
	state := actors.Idle
	if p.State() == actors.Walking || p.State() == actors.WalkingShooting {
		state = actors.Walking
	}
	kind := p.mountKind
	if _, ok := p.mountSprites[kind]; !ok {
		kind = "cow"
	}
	mount, ok := p.mountSprites[kind]
	if !ok {
		return nil
	}
	base := mount.GetSpriteByState(state)
	if base == nil {
		base = mount.GetSpriteByState(actors.Idle)
	}
	if base == nil {
		return nil
	}
	sprite := base
	if dir, ok := p.Direction(); ok {
		chosen, _, _ := base.Directional(dir)
		if chosen != nil {
			sprite = chosen
		}
	}
	rate := p.mountRates[kind]
	if rate <= 0 {
		rate = p.mountRates["cow"]
	}
	rect := image.Rect(0, 0, mountFrameSize, mountFrameSize)
	return mount.AnimatedSpriteImage(sprite, rect, p.mountFrames, rate)
}

// UpdateImageOptions mirrors Character.UpdateImageOptions but anchors the
// taller mounted composite's bottom-center to Noah's body foot.
func (p *NoahPlayer) UpdateImageOptions() {
	if p == nil || p.IsoCharacter == nil {
		return
	}
	if !p.mounted {
		p.Character.UpdateImageOptions()
		return
	}
	opts := p.ImageOptions()
	if opts == nil {
		return
	}
	opts.GeoM.Reset()

	_, mirrored, directional := p.SpriteForState(p.State())
	fDirection := p.FaceDirection()
	if directional {
		fDirection = animation.FaceDirectionRight
		if mirrored {
			fDirection = animation.FaceDirectionLeft
		}
	} else if mirrored {
		fDirection = animation.FaceDirectionLeft
	} else if accX, _ := p.Acceleration(); accX > 0 {
		fDirection = animation.FaceDirectionRight
	} else if accX < 0 {
		fDirection = animation.FaceDirectionLeft
	}
	p.SetFaceDirection(fDirection)

	if fDirection == animation.FaceDirectionLeft {
		opts.GeoM.Scale(-1, 1)
		opts.GeoM.Translate(mountFrameSize, 0)
	}

	pos := p.Position()
	bodyWidth := float64(pos.Dx())
	bodyHeight := float64(pos.Dy())
	scale := p.Scale()
	if scale == 0 {
		scale = 1
	}
	rawOffsetX := (float64(mountFrameSize) - bodyWidth/scale) / 2
	rawOffsetY := float64(mountCompositeHeight) - bodyHeight/scale
	opts.GeoM.Translate(-rawOffsetX, -rawOffsetY)
	if scale != 1 {
		opts.GeoM.Scale(scale, scale)
	}
	x, y := p.GetPositionMin()
	opts.GeoM.Translate(float64(x), float64(y))
}

// Update advances Noah by one frame. Movement input is consumed by the
// IsoMovementSkill inside Character.Update.
func (p *NoahPlayer) Update(space body.BodiesSpace) error {
	if p == nil || p.IsoCharacter == nil {
		return nil
	}
	err := p.Character.Update(space)
	if p.mounted {
		p.mountFrames++
	}
	return err
}

// GetCharacter exposes the engine character for the scene and state machine.
func (p *NoahPlayer) GetCharacter() *actors.Character {
	return p.Character
}

// GetSpriteData returns Noah's parsed sprite definition.
func (p *NoahPlayer) GetSpriteData() *schemas.SpriteData {
	return p.spriteData
}

// Hurt moves Noah to the dying state. Taming failures must not call this; they
// knock Noah back instead (see the gameplay invariants).
func (p *NoahPlayer) Hurt(_ int) {
	if p.State() == actors.Dying || p.State() == actors.Dead {
		return
	}

	p.SetNewStateFatal(actors.Dying)
}

func (p *NoahPlayer) OnTouch(_ body.Collidable) {}

func (p *NoahPlayer) OnBlock(_ body.Collidable) {}

func (p *NoahPlayer) SetInventory(inv interface{}) {
	p.inventory = inv
}

// Inventory returns the player's inventory holder.
func (p *NoahPlayer) Inventory() interface{} {
	return p.inventory
}

// ThrowSkill returns the rock-throw skill wired into Noah.
func (p *NoahPlayer) ThrowSkill() *kitskills.IsoThrowSkill {
	return p.throwSkill
}

// IsChargingThrow reports whether Noah is holding the throw key to charge.
func (p *NoahPlayer) IsChargingThrow() bool {
	return p.throwSkill != nil && p.throwSkill.IsCharging()
}

// ThrowChargeRatio returns the current throw charge strength in [0, 1].
func (p *NoahPlayer) ThrowChargeRatio() float64 {
	if p.throwSkill == nil {
		return 0
	}
	return p.throwSkill.ChargeRatio()
}
