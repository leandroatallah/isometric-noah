package isometricphasescene_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
)

func TestIsoPhaseScene_HeldInteractAtStartDoesNotTriggerUntilRelease(t *testing.T) {
	scene, _ := newInteractTestScene()
	target := &interactTarget{
		mockIsoBody: newMockIsoBody("near", 20*16, 0, nil),
		can:         true,
	}
	scene.AddBodyForTest(target)

	cmds := input.PlayerCommands{Interact: true}
	setInteractInput(t, &cmds)

	// Arrival with E still held from the previous scene must seed the edge
	// latch so the first update cannot fire the target.
	scene.OnStart()
	if err := scene.Update(); err != nil {
		t.Fatalf("Update while held: %v", err)
	}
	if target.calls != 0 {
		t.Fatalf("calls while E held from start = %d; want 0", target.calls)
	}

	// Release, then press again to interact.
	cmds = input.PlayerCommands{}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update after release: %v", err)
	}
	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update after fresh press: %v", err)
	}
	if target.calls != 1 {
		t.Errorf("calls after fresh press = %d; want 1", target.calls)
	}
}
