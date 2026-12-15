package gameisometricphase

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/assets/font"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestNewIsometricPhaseSceneBuildsPlayerAndDrawsResourceHUD(t *testing.T) {
	root := repoRoot()
	fontText, err := font.NewFontText(os.DirFS(root), "assets/fonts/tiny5.ttf")
	if err != nil {
		t.Fatalf("NewFontText: %v", err)
	}

	ctx := &app.AppContext{
		Assets:       os.DirFS(root),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
		Font:         fontText,
	}

	scene := NewIsometricPhaseScene(ctx)
	if scene == nil {
		t.Fatal("NewIsometricPhaseScene returned nil")
	}

	screen := ebiten.NewImage(320, 224)
	scene.DrawOver(screen)
}
