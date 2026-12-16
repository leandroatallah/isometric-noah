package gameplayer

import (
	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/data/schemas"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	kitactors "github.com/boilerplate/ebiten-template/internal/kit/actors"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	kitskills "github.com/boilerplate/ebiten-template/internal/kit/skills"
)

const (
	// NoahSpritePath is the Noah sprite/stats definition shared by all genres.
	NoahSpritePath = "assets/entities/player/noah.json"

	// NoahScreenSpeed is the tuned pace on the horizontal screen axis, in
	// pixels per frame. Diagonal and vertical movement are scaled from it.
	NoahScreenSpeed = 1.45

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
	baseSpeed  int
	spriteData *schemas.SpriteData
	inventory  interface{}
	throwSkill *kitskills.IsoThrowSkill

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

	return player, nil
}

// Update advances Noah by one frame. Movement input is consumed by the
// IsoMovementSkill inside Character.Update.
func (p *NoahPlayer) Update(space body.BodiesSpace) error {
	return p.Character.Update(space)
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
