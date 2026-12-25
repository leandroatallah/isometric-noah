package isometricphasescene_test

import (
	"math"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

// recordingIsoPlayer records the immobile flag so the death path can be
// asserted without pulling in the production character.
type recordingIsoPlayer struct {
	*mockIsoPlayer
	immobile bool
}

func (p *recordingIsoPlayer) SetImmobile(v bool) { p.immobile = v }

// intScreenPlayer implements the Player surface but not ScreenPositionF, so
// the scene must fall back to the integer projection.
type intScreenPlayer struct {
	*mockIsoBody
}

func (p *intScreenPlayer) State() actors.ActorStateEnum    { return actors.Idle }
func (p *intScreenPlayer) SetImmobile(bool)                {}
func (p *intScreenPlayer) GetCharacter() *actors.Character { return nil }
func (p *intScreenPlayer) Update(_ body.BodiesSpace) error { return nil }
func (p *intScreenPlayer) ScreenPosition() (int, int)      { return 200, 150 }

func TestIsoPhaseScene_MinimalUpdateRemovesDeadActor(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})
	dead := newMockIsoPlayer("dead", 0, 0, isometrickit.DefaultIsoConfig())
	dead.state = actors.Dead
	scene.AddBodyForTest(dead)

	if err := scene.Update(); err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if scene.SpaceContainsBodyForTest(dead) {
		t.Error("Dead actor must be removed from the space")
	}
}

func TestIsoPhaseScene_StartDeathSequenceRecordsFatalStateOnce(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
	})
	player := &recordingIsoPlayer{
		mockIsoPlayer: newMockIsoPlayer("player", 0, 0, isometrickit.DefaultIsoConfig()),
	}
	scene.SetPlayerForTest(player)

	var fatalCalls []actors.ActorStateEnum
	scene.SetSetNewStateFatalRecorder(func(s actors.ActorStateEnum) {
		fatalCalls = append(fatalCalls, s)
	})

	scene.StartDeathSequence()
	scene.StartDeathSequence()

	if !scene.DeathActiveForTest() {
		t.Error("death sequence must activate")
	}
	if len(fatalCalls) != 1 {
		t.Fatalf("SetNewStateFatal calls = %d; want 1", len(fatalCalls))
	}
	if fatalCalls[0] != actors.Dying {
		t.Errorf("fatal state = %v; want %v", fatalCalls[0], actors.Dying)
	}
	if !player.immobile {
		t.Error("player must be immobile after the death sequence starts")
	}
}

func TestIsoPhaseScene_CameraUsesIntegerProjectionFallback(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})
	player := &intScreenPlayer{mockIsoBody: newMockIsoBody("player", 0, 0, nil)}
	scene.SetPlayerForTest(player)

	scene.BeforeCameraUpdate()

	// Screen (200,150) is past the circular dead zone of radius 40 centered on
	// the camera (0,0); the camera moves so the player sits on the circle.
	gotX, gotY := scene.CameraForTest().GetCenter()
	if math.Abs(gotX-168) > 1e-9 || math.Abs(gotY-126) > 1e-9 {
		t.Errorf("camera center = (%.1f,%.1f); want (168,126)", gotX, gotY)
	}
}

func TestIsoPhaseScene_DrawOverAndResetTilemapImageWithoutScene(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("lifecycle call panicked without a tilemap: %v", r)
		}
	}()
	scene.DrawOver(ebiten.NewImage(320, 200))
	scene.ResetTilemapImage()
}
