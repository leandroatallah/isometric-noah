package gameisometricphase

import (
	"fmt"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	enginescene "github.com/boilerplate/ebiten-template/internal/engine/scene"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// spawnSessionCompanion spawns the session's active companion slot near Noah.
// The default slot kind is the dog; adding a future tamed-animal kind only
// needs another case here and in world.Session.SetActiveCompanion.
func spawnSessionCompanion(
	ctx *app.AppContext,
	session *world.Session,
	cfg isometrickit.IsoConfig,
	ts *enginescene.TilemapScene,
) error {
	if ctx == nil || ctx.ActorManager == nil || ts == nil {
		return fmt.Errorf("world: companion spawn requires actor manager and tilemap scene")
	}
	slot := session.ActiveCompanion()
	player, ok := ctx.ActorManager.GetPlayer()
	if !ok || player == nil {
		return fmt.Errorf("world: companion spawn requires the primary player")
	}

	var companion actors.ActorEntity
	switch slot.Kind {
	case world.CompanionDog:
		dog, err := gamenpcs.NewDogNPC(ctx, cfg, 0, 0, slot.ID)
		if err != nil {
			return fmt.Errorf("world: spawn dog companion: %w", err)
		}
		companion = dog
	default:
		log.Printf("world: unsupported companion kind %q in active slot", slot.Kind)
		return nil
	}

	placeCompanionNearPlayer(companion, player, cfg)
	ctx.ActorManager.Register(companion)
	ts.PhysicsSpace().AddBody(companion)
	return nil
}

// placeCompanionNearPlayer positions companion to the right of player on the
// same ground line. Offsets derive from world-space body sizes plus a gap
// scaled from IsoConfig.TileW, so every location uses the same tile-data rule.
func placeCompanionNearPlayer(companion, player actors.ActorEntity, cfg isometrickit.IsoConfig) {
	if companion == nil || player == nil {
		return
	}
	px, py := player.GetPositionMin()
	playerShape := player.GetShape()
	companionShape := companion.GetShape()

	gap := cfg.TileW / 8
	if gap < 8 {
		gap = 8
	}
	x := px + playerShape.Width() + gap
	y := py + playerShape.Height() - companionShape.Height()
	companion.SetPosition(x, y)
	if ch := companion.GetCharacter(); ch != nil {
		ch.RefreshCollisions()
	}
}
