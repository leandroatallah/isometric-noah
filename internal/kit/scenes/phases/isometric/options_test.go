package isometricphasescene_test

import (
	"strings"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestNewWithOptions_RejectsNilPlayerFactory(t *testing.T) {
	_, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: &app.AppContext{},
	})
	if err == nil {
		t.Fatal("expected error for nil PlayerFactory")
	}
	if !strings.Contains(err.Error(), "PlayerFactory") {
		t.Errorf("error = %q; want mention of PlayerFactory", err)
	}
}

func TestNewWithOptions_RejectsNilContext(t *testing.T) {
	_, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			return nil, nil
		},
	})
	if err == nil {
		t.Fatal("expected error for nil Ctx")
	}
	if !strings.Contains(err.Error(), "Ctx") {
		t.Errorf("error = %q; want mention of Ctx", err)
	}
}

func TestNewForTest_DefaultsIsoConfig(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{})
	if got, want := scene.IsoConfig(), isometrickit.DefaultIsoConfig(); got != want {
		t.Errorf("IsoConfig = %+v; want default %+v", got, want)
	}
}

func TestNewForTest_KeepsCustomIsoConfig(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 128, TileH: 64, OriginX: 10, OriginY: 20}
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{IsoConfig: cfg})
	if got := scene.IsoConfig(); got != cfg {
		t.Errorf("IsoConfig = %+v; want %+v", got, cfg)
	}
}

func TestNewWithOptions_BuildsSceneAndDefaultsConfig(t *testing.T) {
	s, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: &app.AppContext{},
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			return newMockIsoPlayer("p", 0, 0, isometrickit.DefaultIsoConfig()), nil
		},
	})
	if err != nil {
		t.Fatalf("NewWithOptions error: %v", err)
	}
	if s == nil {
		t.Fatal("NewWithOptions returned nil scene")
	}
	if got, want := s.IsoConfig(), isometrickit.DefaultIsoConfig(); got != want {
		t.Errorf("IsoConfig = %+v; want default %+v", got, want)
	}
}

func TestNewWithOptions_DrawOverCallsOverlayHook(t *testing.T) {
	calls := 0
	s, err := isometricphasescene.NewWithOptions(isometricphasescene.Options{
		Ctx: &app.AppContext{},
		PlayerFactory: func(*app.AppContext) (isometricphasescene.Player, error) {
			return newMockIsoPlayer("p", 0, 0, isometrickit.DefaultIsoConfig()), nil
		},
		DrawOverlay: func(*ebiten.Image) { calls++ },
	})
	if err != nil {
		t.Fatalf("NewWithOptions error: %v", err)
	}

	s.DrawOver(ebiten.NewImage(32, 32))
	if calls != 1 {
		t.Errorf("overlay calls = %d; want 1", calls)
	}
}
