package gamesetup

import (
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/ui/actionmenu"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

const debugCompleteArkLabel = "Complete Ark mission instantly"

// debugActionMenu supplies game-specific commands to the engine-global F7
// action menu. F7 is the action surface; F1 remains the boolean debug-flag
// overlay.
type debugActionMenu struct {
	ctx     *app.AppContext
	session *world.Session
}

func newDebugActionMenu(ctx *app.AppContext, session *world.Session) actionmenu.Menu {
	return &debugActionMenu{ctx: ctx, session: session}
}

func (m *debugActionMenu) Title() string     { return "--- DEBUG ACTIONS (F7) ---" }
func (m *debugActionMenu) EmptyNote() string { return "nothing to do" }

func (m *debugActionMenu) Actions() []actionmenu.Action {
	return []actionmenu.Action{{
		Text: func() string { return debugCompleteArkLabel },
		Run:  m.completeArkMission,
	}}
}

func (m *debugActionMenu) completeArkMission() {
	if m == nil || m.session == nil {
		return
	}
	progress := m.session.ArkProgress()
	materials := m.session.Materials
	if progress == nil || materials == nil {
		return
	}

	becameComplete := false
	if !progress.Complete() {
		remaining := progress.Remaining()
		materials.AddWood(remaining.Wood)
		materials.AddStone(remaining.Stone)
		if _, ok := progress.Deposit(materials); ok && progress.Complete() {
			becameComplete = true
		}
	}

	// If the player is already at the Ark site, run the normal rebuilt-Ark
	// transition instead of leaving the old incomplete site frozen in place.
	if !becameComplete || m.ctx == nil || m.session.CurrentLocation() != world.LocationArkSite {
		return
	}
	router := world.NewRouter(m.ctx.Assets, m.ctx.PhaseManager, m.ctx.SceneManager, m.session)
	if err := router.CompleteArkConstruction(); err != nil {
		log.Printf("debug complete Ark transition failed: %v", err)
	}
}
