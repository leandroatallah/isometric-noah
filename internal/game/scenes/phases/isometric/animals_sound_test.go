package gameisometricphase

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/mocks"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func TestAnimalRuntimeCallAndShoutSoundsOnPressEdge(t *testing.T) {
	am := mocks.NewMockAudioManager()
	ctx := &app.AppContext{AudioManager: am}
	cmds := input.PlayerCommands{}
	installCommands(t, &cmds)

	runtime := newAnimalRuntime(ctx, nil, isometrickit.IsoConfig{})

	// No press: no sound.
	runtime.update(false)
	if len(am.PlayedPaths) != 0 {
		t.Fatalf("played without press = %v; want none", am.PlayedPaths)
	}

	// F plays the call sound once, even if held.
	cmds.Call = true
	runtime.update(false)
	runtime.update(false)
	if len(am.PlayedPaths) != 1 || am.PlayedPaths[0] != callSound {
		t.Fatalf("played on F = %v; want [%s]", am.PlayedPaths, callSound)
	}

	// G plays the shout sound once, even if held.
	cmds.Shout = true
	runtime.update(false)
	runtime.update(false)
	if len(am.PlayedPaths) != 2 || am.PlayedPaths[1] != shoutSound {
		t.Fatalf("played on G = %v; want [%s %s]", am.PlayedPaths, callSound, shoutSound)
	}

	// Release and press again plays again.
	cmds.Call = false
	cmds.Shout = false
	runtime.update(false)
	cmds.Call = true
	runtime.update(false)
	if len(am.PlayedPaths) != 3 || am.PlayedPaths[2] != callSound {
		t.Fatalf("second F press = %v; want third entry %s", am.PlayedPaths, callSound)
	}
}
