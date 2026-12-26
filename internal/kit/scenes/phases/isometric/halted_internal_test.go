package isometricphasescene

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/pause"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestGameplayHaltedOnPauseScreen(t *testing.T) {
	s := &IsoPhaseScene{
		appCtx:      &app.AppContext{},
		allowPause:  true,
		pauseScreen: pause.NewPauseScreen(ebiten.KeyEnter, 0),
	}
	if s.GameplayHalted() {
		t.Fatal("GameplayHalted before pause = true; want false")
	}
	s.pauseScreen.Toggle()
	if err := s.fullUpdate(); err != nil {
		t.Fatalf("fullUpdate: %v", err)
	}
	if !s.GameplayHalted() {
		t.Error("GameplayHalted while paused = false; want true")
	}
}
