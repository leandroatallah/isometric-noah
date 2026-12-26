package gamenpcs

import (
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/builder"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

const (
	// DogNpcType is the Tiled npc_type value for the Noah companion dog.
	DogNpcType npcs.NpcType = "DOG"
	// CowNpcType is the Tiled npc_type value for the wandering farm cow.
	CowNpcType npcs.NpcType = "COW"
	// VillagerNpcType is the Tiled npc_type value for a generic human NPC.
	VillagerNpcType npcs.NpcType = "VILLAGER"
	// dogSprite is the placeholder dog sprite definition.
	dogSprite = "assets/entities/npcs/dog.json"
	// cowSprite is the placeholder cow sprite definition.
	cowSprite = "assets/entities/npcs/cow.json"
	// horseSprite is the horse sprite definition.
	horseSprite = "assets/entities/npcs/horse.json"
	// goatSprite is the goat sprite definition.
	goatSprite = "assets/entities/npcs/goat.json"
	// wolfSprite is the wild wolf sprite definition.
	wolfSprite = "assets/entities/npcs/wolf.json"
)

// NewDogNPC builds the companion dog. The dog reads no input, so it drops the
// player movement skill, but it keeps the movement model: the follow steering
// sets a world velocity and the shared movement transition turns that into the
// Walking and Idle states.
func NewDogNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	x, y int,
	id string,
) (*DogCompanion, error) {
	return newCompanionNPC(ctx, cfg, dogSprite, animals.SpeciesDog, animals.RoleNone, x, y, id)
}

// NewGoatCompanion builds the active goat companion: it follows Noah and
// carries the barrier_breaker role from the species roster.
func NewGoatCompanion(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	x, y int,
	id string,
) (*DogCompanion, error) {
	return newCompanionNPC(ctx, cfg, goatSprite, animals.SpeciesGoat, animals.RoleBarrierBreaker, x, y, id)
}

// NewAnimalCompanion builds the active following companion for a companion-use
// species. Unknown species fall back to the dog sprite and role none.
func NewAnimalCompanion(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	species animals.SpeciesID,
	x, y int,
	id string,
) (*DogCompanion, error) {
	switch species {
	case animals.SpeciesGoat:
		return NewGoatCompanion(ctx, cfg, x, y, id)
	default:
		return NewDogNPC(ctx, cfg, x, y, id)
	}
}

func newCompanionNPC(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
	spritePath string,
	species animals.SpeciesID,
	role animals.Role,
	x, y int,
	id string,
) (*DogCompanion, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[actors.StatData](ctx.Assets, spritePath)
	if err != nil {
		return nil, err
	}

	stateMap, err := builder.BuildStateMap(spriteData)
	if err != nil {
		return nil, err
	}

	char, err := isoactor.NewIsoCharacter(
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

	if err := builder.ConfigureCharacter(char, spriteData, statData, stateMap, id); err != nil {
		return nil, err
	}

	// NewIsoCharacter installs the player movement skill so the shared
	// constructor can serve the player. An NPC must ignore WASD, so drop the
	// skill. The movement model stays: the companion moves by steering.
	char.ClearSkills()
	// Steering sets velocity directly, like IsoMovementSkill, so the model must
	// not clip it to the companion's world-space MaxSpeed stat.
	if err := char.SetMaxSpeed(0); err != nil {
		return nil, err
	}
	char.SetPosition(x, y)
	char.SetID(id)
	char.RefreshCollisions()

	companion := &DogCompanion{
		IsoCharacter: char,
		cfg:          cfg,
		speed:        DogFollowSpeed,
		startRange:   DogFollowStartRange,
		stopRange:    DogFollowStopRange,
		species:      species,
		role:         role,
	}
	if ctx.ActorManager != nil {
		companion.SetTarget(func() (FollowTarget, bool) {
			player, found := ctx.ActorManager.GetPlayer()
			if !found {
				return nil, false
			}
			return player, true
		})
	}

	return companion, nil
}

// InitIsometricNpcMap maps Tiled npc_type values to isometric NPC factories.
// Each factory returns the actor interface, so one map can hold every NPC kind.
func InitIsometricNpcMap(
	ctx *app.AppContext,
	cfg isometrickit.IsoConfig,
) npcs.NpcMap[actors.ActorEntity] {
	return map[npcs.NpcType]func(x, y int, id string) actors.ActorEntity{
		CowNpcType: func(x, y int, id string) actors.ActorEntity {
			cow, err := NewCowNPC(ctx, cfg, x, y, id)
			if err != nil {
				log.Fatalf("create COW npc: %v", err)
			}
			return cow
		},
		VillagerNpcType: func(x, y int, id string) actors.ActorEntity {
			lines := []string{"Hello."}
			if data, err := LoadVillagerData(ctx.Assets, VillagerDataPath); err == nil {
				lines = data.Lines
			} else {
				log.Printf("villager data: %v", err)
			}
			villager, err := NewVillagerNPC(ctx, cfg, VillagerConfig{
				ID:    id,
				X:     x,
				Y:     y,
				Lines: lines,
			})
			if err != nil {
				log.Printf("skip VILLAGER npc %q: %v", id, err)
				return nil
			}
			return villager
		},
	}
}
