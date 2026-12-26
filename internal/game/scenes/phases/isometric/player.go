package gameisometricphase

import (
	"github.com/boilerplate/ebiten-template/internal/engine/app"
	gameplayer "github.com/boilerplate/ebiten-template/internal/game/entity/actors/player"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	kitcombatprojectile "github.com/boilerplate/ebiten-template/internal/kit/combat/projectile"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
)

// demoPlayerSpeed is the tuned pace on the horizontal screen axis, in pixels
// per frame. Vertical movement is scaled from it by demoVerticalSpeedFactor so
// the isometric perspective still reads without the harsh 2:1 slowdown:
// 1.45 horizontal → ~1.16 vertical, with diagonals on the tile lines between.
const demoPlayerSpeed = gameplayer.NoahScreenSpeed

// demoVerticalSpeedFactor keeps vertical movement a little slower than
// horizontal. 1 would make both equal; TileH/TileW (0.5 for this map) would be
// physically constant ground speed.
const demoVerticalSpeedFactor = gameplayer.NoahVerticalSpeedFactor

// newIsoPlayerWithSession builds Noah and wires his throw skill to the
// session's selected throw item, food count, and the runtime food-landing
// events.
func newIsoPlayerWithSession(
	ctx *app.AppContext,
	session *world.Session,
	runtime *animalRuntime,
) (isometricphasescene.Player, error) {
	player, err := gameplayer.NewNoahPlayer(ctx, IsoConfig)
	if err != nil {
		return nil, err
	}
	wireThrowSkill(player, session, runtime)
	return player, nil
}

func wireThrowSkill(p *gameplayer.NoahPlayer, session *world.Session, runtime *animalRuntime) {
	skill := p.ThrowSkill()
	if skill == nil {
		return
	}
	skill.SetThrowConfig(func() (string, int, bool) {
		if session != nil && session.SelectedThrowItem() == world.ThrowItemFood {
			if session.Food() <= 0 {
				return kitcombatprojectile.ProjectileTypeFood, 0, false
			}
			return kitcombatprojectile.ProjectileTypeFood, 0, true
		}
		return kitcombatprojectile.ProjectileTypeRock, kitcombatprojectile.RockDamage, true
	})
	skill.SetOnRelease(func(projectileType string, landingX, landingY int) {
		if projectileType != kitcombatprojectile.ProjectileTypeFood {
			return
		}
		if session != nil {
			session.UseFood()
		}
		if runtime != nil {
			runtime.scheduleFoodLanding(landingX, landingY)
		}
	})
}
