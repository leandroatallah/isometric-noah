package isometricphasescene_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/input"
)

type prioritizedInteractTarget struct {
	*interactTarget
	priority int
}

func (p *prioritizedInteractTarget) InteractionPriority() int { return p.priority }

func TestIsoPhaseScene_InteractPriorityBeatsDistance(t *testing.T) {
	scene, _ := newInteractTestScene()
	nearDeferred := &prioritizedInteractTarget{
		interactTarget: &interactTarget{
			mockIsoBody: newMockIsoBody("near-deferred", 10*16, 0, nil),
			can:         true,
		},
		priority: 1,
	}
	farDefault := &prioritizedInteractTarget{
		interactTarget: &interactTarget{
			mockIsoBody: newMockIsoBody("far-default", 200*16, 0, nil),
			can:         true,
		},
		priority: 0,
	}
	scene.AddBodyForTest(nearDeferred)
	scene.AddBodyForTest(farDefault)

	var cmds input.PlayerCommands
	setInteractInput(t, &cmds)

	cmds = input.PlayerCommands{Interact: true}
	if err := scene.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if farDefault.calls != 1 {
		t.Errorf("default priority calls = %d; want 1 (exit-like target wins over nearer NPC)", farDefault.calls)
	}
	if nearDeferred.calls != 0 {
		t.Errorf("deferred priority calls = %d; want 0", nearDeferred.calls)
	}
}
