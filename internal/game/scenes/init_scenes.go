package gamescene

import (
	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/navigation"
	gamebeatemupphase "github.com/boilerplate/ebiten-template/internal/game/scenes/phases/beatemup"
	gameisometricphase "github.com/boilerplate/ebiten-template/internal/game/scenes/phases/isometric"
	gameplatformerphase "github.com/boilerplate/ebiten-template/internal/game/scenes/phases/platformer"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

func InitSceneMap(ctx *app.AppContext) navigation.SceneMap {
	return InitSceneMapWithSession(ctx, world.NewSession())
}

func InitSceneMapWithSession(ctx *app.AppContext, session *world.Session) navigation.SceneMap {
	if session == nil {
		session = world.NewSession()
	}
	sceneMap := navigation.SceneMap{
		scenestypes.SceneMenu: func() navigation.Scene {
			return NewMenuScene(ctx)
		},
		scenestypes.ScenePlatformerPhase: func() navigation.Scene {
			return gameplatformerphase.NewPlatformerPhaseScene(ctx)
		},
		scenestypes.SceneBeatemupPhase: func() navigation.Scene {
			return gamebeatemupphase.NewBeatemupPhaseScene(ctx)
		},
		scenestypes.SceneIsometricPhase: func() navigation.Scene {
			return gameisometricphase.NewIsometricPhaseSceneWithSession(ctx, session)
		},
		scenestypes.ScenePhaseReboot: func() navigation.Scene {
			return NewPhaseRebootScene(ctx)
		},
	}
	return sceneMap
}
