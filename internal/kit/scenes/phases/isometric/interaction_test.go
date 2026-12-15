package isometricphasescene_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

type interactTarget struct {
	*mockIsoBody
	can        bool
	calls      int
	lastPlayer body.Collidable
}

func (t *interactTarget) CanInteract(player body.Collidable) bool {
	return t.can && player != nil
}

func (t *interactTarget) Interact(player body.Collidable) {
	t.calls++
	t.lastPlayer = player
}

func newInteractTestScene() (*isometricphasescene.IsoPhaseScene, *mockIsoPlayer) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})
	player := newMockIsoPlayer("player", 0, 0, isometrickit.DefaultIsoConfig())
	scene.SetPlayerForTest(player)
	return scene, player
}

func setInteractInput(t *testing.T, cmds *input.PlayerCommands) {
	t.Helper()
	old := input.CommandsReader
	t.Cleanup(func() { input.CommandsReader = old })
	input.CommandsReader = func() input.PlayerCommands { return *cmds }
}

func TestIsoPhaseScene_InteractTriggersOnFreshKeyPressOnly(t *testing.T) {
	scene, player := newInteractTestScene()
	target := &interactTarget{
		mockIsoBody: newMockIsoBody("near", 20*16, 0, nil),
		can:         true,
	}
	scene.AddBodyForTest(target)

	var cmds input.PlayerCommands
	setInteractInput(t, &cmds)

	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if target.calls != 1 {
		t.Fatalf("calls = %d after first press; want 1", target.calls)
	}
	if target.lastPlayer != player {
		t.Error("interact must receive the scene player")
	}

	// Holding the key must not repeat the action.
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if target.calls != 1 {
		t.Fatalf("calls = %d while key held; want 1", target.calls)
	}

	// Releasing and pressing again triggers a new interaction.
	cmds = input.PlayerCommands{}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if target.calls != 2 {
		t.Errorf("calls = %d after second press; want 2", target.calls)
	}
}

func TestIsoPhaseScene_InteractChoosesNearestEligibleTarget(t *testing.T) {
	scene, _ := newInteractTestScene()
	nearIneligible := &interactTarget{
		mockIsoBody: newMockIsoBody("near-ineligible", 10*16, 0, nil),
		can:         false,
	}
	farEligible := &interactTarget{
		mockIsoBody: newMockIsoBody("far-eligible", 200*16, 0, nil),
		can:         true,
	}
	nearestEligible := &interactTarget{
		mockIsoBody: newMockIsoBody("nearest-eligible", 40*16, 0, nil),
		can:         true,
	}
	scene.AddBodyForTest(nearIneligible)
	scene.AddBodyForTest(farEligible)
	scene.AddBodyForTest(nearestEligible)

	var cmds input.PlayerCommands
	setInteractInput(t, &cmds)

	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if nearestEligible.calls != 1 {
		t.Errorf("nearest eligible calls = %d; want 1", nearestEligible.calls)
	}
	if farEligible.calls != 0 {
		t.Errorf("far eligible calls = %d; want 0", farEligible.calls)
	}
	if nearIneligible.calls != 0 {
		t.Errorf("ineligible calls = %d; want 0", nearIneligible.calls)
	}
}

func TestIsoPhaseScene_InteractWithoutPlayerOrTargetIsNoOp(t *testing.T) {
	cmds := input.PlayerCommands{Interact: true}
	setInteractInput(t, &cmds)

	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})
	target := &interactTarget{
		mockIsoBody: newMockIsoBody("target", 10*16, 0, nil),
		can:         true,
	}
	scene.AddBodyForTest(target)

	if err := scene.Update(); err != nil {
		t.Fatalf("Update without player: %v", err)
	}
	if target.calls != 0 {
		t.Fatalf("calls without player = %d; want 0", target.calls)
	}

	// With a player but no interactable in the space, the press is harmless.
	scene, _ = newInteractTestScene()
	if err := scene.Update(); err != nil {
		t.Fatalf("Update without target: %v", err)
	}
}

func TestIsoPhaseScene_InteractTargetTracksEligibilityAndDrawsHighlight(t *testing.T) {
	scene, _ := newInteractTestScene()
	target := &interactTarget{
		mockIsoBody: newMockIsoBody("target", 20*16, 0, nil),
		can:         true,
	}
	scene.AddBodyForTest(target)

	var cmds input.PlayerCommands
	setInteractInput(t, &cmds)

	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if scene.InteractTarget() != target {
		t.Fatalf("InteractTarget() = %v; want target", scene.InteractTarget())
	}

	// Drawing with an active target must render its highlight without panicking.
	scene.Draw(ebiten.NewImage(320, 200))

	// Once the target reports it is no longer eligible, the target clears.
	target.can = false
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if scene.InteractTarget() != nil {
		t.Errorf("InteractTarget() = %v; want nil for ineligible target", scene.InteractTarget())
	}
}
