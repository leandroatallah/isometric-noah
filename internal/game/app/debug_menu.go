package gamesetup

import (
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/transition"
	"github.com/boilerplate/ebiten-template/internal/engine/ui/actionmenu"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

const (
	debugCompleteArkLabel = "Complete Ark mission instantly"
	debugCheckpointPrefix = "Checkpoint: "
)

// cutTransition switches scenes at once. Unlike a nil transition, it also
// replaces a fade already in progress, whose callback would otherwise swap the
// checkpoint scene for the fade's target.
type cutTransition struct{ *transition.BaseTransition }

func newCutTransition() cutTransition {
	return cutTransition{BaseTransition: transition.NewBaseTransition()}
}

func (cutTransition) StartTransition(onSwitch func()) { onSwitch() }

// debugActionMenu supplies game-specific commands to the engine-global F7
// action menu. F7 is the action surface; F1 remains the boolean debug-flag
// overlay.
type debugActionMenu struct {
	ctx         *app.AppContext
	session     *world.Session
	checkpoints []checkpoint
	maps        *checkpointMapCache
}

func newDebugActionMenu(ctx *app.AppContext, session *world.Session, checkpoints []checkpoint) actionmenu.Menu {
	return &debugActionMenu{ctx: ctx, session: session, checkpoints: checkpoints}
}

func (m *debugActionMenu) Title() string     { return "--- DEBUG ACTIONS (F7) ---" }
func (m *debugActionMenu) EmptyNote() string { return "nothing to do" }

func (m *debugActionMenu) Actions() []actionmenu.Action {
	actions := []actionmenu.Action{{
		Text: func() string { return debugCompleteArkLabel },
		Run:  m.completeArkMission,
	}}
	for _, cp := range m.checkpoints {
		actions = append(actions, actionmenu.Action{
			Text: func() string { return debugCheckpointPrefix + cp.Name },
			Run:  func() { m.loadCheckpoint(cp) },
		})
	}
	return actions
}

// loadCheckpoint resets the session to the checkpoint state and starts a fresh
// scene there. A broken checkpoint is logged and leaves the game untouched.
func (m *debugActionMenu) loadCheckpoint(cp checkpoint) {
	if m.ctx == nil || m.session == nil || m.ctx.PhaseManager == nil || m.ctx.SceneManager == nil {
		return
	}
	if m.maps == nil {
		m.maps = newCheckpointMapCache(m.ctx.Assets, m.ctx.PhaseManager)
	}
	// Try on a scratch session first, so an error cannot leave a half-applied
	// state behind.
	if err := applyCheckpoint(cp, m.maps, world.NewSession()); err != nil {
		log.Printf("debug checkpoint %q: %v", cp.ID, err)
		return
	}
	phaseID, _ := world.PhaseIDForLocation(checkpointMaps[cp.Map])
	if err := m.ctx.PhaseManager.SetCurrentPhase(phaseID); err != nil {
		log.Printf("debug checkpoint %q: %v", cp.ID, err)
		return
	}
	m.session.Reset()
	if err := applyCheckpoint(cp, m.maps, m.session); err != nil {
		log.Printf("debug checkpoint %q: %v", cp.ID, err)
		return
	}
	m.ctx.ResetTransientState()
	// ResetTransientState also drops the action menu; keep F7 working.
	m.ctx.ActionMenu = m
	m.ctx.GoToCurrentPhaseScene(newCutTransition(), true)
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
