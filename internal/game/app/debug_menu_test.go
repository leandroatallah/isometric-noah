package gamesetup

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	gameark "github.com/boilerplate/ebiten-template/internal/game/ark"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

func TestDebugActionMenuCompletesArkMissionInstantly(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *world.Session)
	}{
		{
			name:    "fresh session",
			prepare: func(_ *testing.T, _ *world.Session) {},
		},
		{
			name: "partial deposit with empty inventory",
			prepare: func(t *testing.T, s *world.Session) {
				t.Helper()
				s.Materials.AddWood(2)
				s.Materials.AddStone(1)
				if _, ok := s.ArkProgress().Deposit(s.Materials); !ok {
					t.Fatal("setup partial deposit failed")
				}
			},
		},
		{
			name: "materials already at collection cap",
			prepare: func(_ *testing.T, s *world.Session) {
				s.Materials.AddWood(gameark.DefaultWoodRequired)
				s.Materials.AddStone(gameark.DefaultStoneRequired)
			},
		},
		{
			name: "already complete",
			prepare: func(t *testing.T, s *world.Session) {
				t.Helper()
				s.Materials.AddWood(gameark.DefaultWoodRequired)
				s.Materials.AddStone(gameark.DefaultStoneRequired)
				if _, ok := s.ArkProgress().Deposit(s.Materials); !ok {
					t.Fatal("setup completed deposit failed")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := world.NewSession()
			tt.prepare(t, session)
			menu := newDebugActionMenu(&app.AppContext{}, session, nil)
			if menu.Title() == "" || menu.EmptyNote() == "" {
				t.Fatal("debug action menu metadata is empty")
			}
			rows := menu.Actions()
			if len(rows) != 1 {
				t.Fatalf("debug action rows = %d; want 1", len(rows))
			}
			if got := rows[0].Text(); got != debugCompleteArkLabel {
				t.Fatalf("debug action label = %q; want %q", got, debugCompleteArkLabel)
			}

			rows[0].Run()

			progress := session.ArkProgress()
			if !progress.Complete() {
				t.Fatal("Ark incomplete after debug action")
			}
			if got := progress.Deposited(); got != gameark.DefaultRequirement() {
				t.Errorf("deposited = %+v; want %+v", got, gameark.DefaultRequirement())
			}
			if got := session.Materials.Wood(); got != 0 {
				t.Errorf("wood after debug action = %d; want 0", got)
			}
			if got := session.Materials.Stone(); got != 0 {
				t.Errorf("stone after debug action = %d; want 0", got)
			}
			if session.Materials.CanCollectWood() || session.Materials.CanCollectStone() {
				t.Error("collection caps remain open after Ark completion")
			}

			// Running again is a safe no-op.
			rows[0].Run()
			if got := progress.Deposited(); got != gameark.DefaultRequirement() {
				t.Errorf("deposited after repeat = %+v; want unchanged", got)
			}
		})
	}
}

func TestDebugActionMenuAtArkSiteTriggersCompletionTransition(t *testing.T) {
	pm := phases.NewManager()
	for _, p := range GetPhases() {
		pm.AddPhase(p)
	}
	if err := pm.SetCurrentPhase(world.PhaseArkSite); err != nil {
		t.Fatalf("SetCurrentPhase(ark_site): %v", err)
	}
	nav := &mocks.MockSceneManager{}
	session := world.NewSession()
	session.SetCurrentLocation(world.LocationArkSite)
	ctx := &app.AppContext{
		Assets:       os.DirFS(appRepoRoot(t)),
		PhaseManager: pm,
		SceneManager: nav,
	}

	rows := newDebugActionMenu(ctx, session, nil).Actions()
	rows[0].Run()

	if nav.NavigateCalls != 1 {
		t.Fatalf("NavigateTo calls = %d; want 1 completion transition", nav.NavigateCalls)
	}
	if nav.LastSceneType != scenestypes.SceneIsometricPhase {
		t.Errorf("navigated scene = %v; want isometric phase", nav.LastSceneType)
	}
	if !nav.LastFresh {
		t.Error("freshInstance = false; want true rebuilt Ark-site scene")
	}
	if got := session.PendingSpawn(); got != "from_hub" {
		t.Errorf("pending spawn = %q; want from_hub", got)
	}
	if !session.ArkProgress().Complete() {
		t.Fatal("Ark incomplete after debug transition")
	}

	// A second run on the already-complete Ark must not re-trigger transition.
	rows[0].Run()
	if nav.NavigateCalls != 1 {
		t.Errorf("NavigateTo calls after repeat = %d; want 1", nav.NavigateCalls)
	}
}

func TestDebugActionMenuOutsideArkSiteCompletesWithoutTransition(t *testing.T) {
	pm := phases.NewManager()
	for _, p := range GetPhases() {
		pm.AddPhase(p)
	}
	if err := pm.SetCurrentPhase(world.PhaseHub); err != nil {
		t.Fatalf("SetCurrentPhase(hub): %v", err)
	}
	nav := &mocks.MockSceneManager{}
	session := world.NewSession()
	ctx := &app.AppContext{
		Assets:       os.DirFS(appRepoRoot(t)),
		PhaseManager: pm,
		SceneManager: nav,
	}

	newDebugActionMenu(ctx, session, nil).Actions()[0].Run()

	if !session.ArkProgress().Complete() {
		t.Fatal("Ark incomplete after debug action in hub")
	}
	if nav.NavigateCalls != 0 {
		t.Errorf("NavigateTo calls outside Ark-site = %d; want 0", nav.NavigateCalls)
	}
	if got := session.CurrentLocation(); got != world.LocationHub {
		t.Errorf("session location = %q; want hub", got)
	}
}

func TestDebugActionMenuNilDependenciesAreSafe(t *testing.T) {
	var nilMenu *debugActionMenu
	nilMenu.completeArkMission()
	newDebugActionMenu(nil, nil, nil).Actions()[0].Run()
	newDebugActionMenu(&app.AppContext{}, world.NewSession(), nil).Actions()[0].Run()
}
