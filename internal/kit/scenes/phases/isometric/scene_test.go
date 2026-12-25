package isometricphasescene_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	enginecamera "github.com/boilerplate/ebiten-template/internal/engine/render/camera"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/boilerplate/ebiten-template/internal/kit/render/shadow"
	isometricphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

// mockIsoBody is a minimal drawable collidable used to drive the scene's draw pass.
type mockIsoBody struct {
	*bodyphysics.CollidableBody
	screenX, screenY int
	drawLog          *[]string
	opts             *ebiten.DrawImageOptions
}

func newMockIsoBody(id string, x16, y16 int, log *[]string) *mockIsoBody {
	cb := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16))
	cb.SetID(id)
	cb.SetPosition16(x16, y16)
	return &mockIsoBody{
		CollidableBody: cb,
		screenX:        x16 / 16,
		screenY:        y16 / 16,
		drawLog:        log,
		opts:           &ebiten.DrawImageOptions{},
	}
}

func (m *mockIsoBody) ScreenPosition() (sx, sy int) { return m.screenX, m.screenY }

func (m *mockIsoBody) Image() *ebiten.Image { return ebiten.NewImage(1, 1) }

func (m *mockIsoBody) ImageOptions() *ebiten.DrawImageOptions { return m.opts }

func (m *mockIsoBody) UpdateImageOptions() {
	if m.drawLog != nil {
		*m.drawLog = append(*m.drawLog, m.ID())
	}
}

// mockIsoPlayer adds the beat-em-up player surface on top of a drawable body.
type mockIsoPlayer struct {
	*mockIsoBody
	state actors.ActorStateEnum
	cfg   isometrickit.IsoConfig
}

func newMockIsoPlayer(id string, x16, y16 int, cfg isometrickit.IsoConfig) *mockIsoPlayer {
	return &mockIsoPlayer{
		mockIsoBody: newMockIsoBody(id, x16, y16, nil),
		cfg:         cfg,
	}
}

func (p *mockIsoPlayer) ScreenPosition() (sx, sy int) {
	x, y := p.GetPositionMin()
	shape := p.GetShape()
	return p.cfg.WorldToScreen(x+shape.Width()/2, y+shape.Height(), p.Altitude())
}

func (p *mockIsoPlayer) ScreenPositionF() (sx, sy float64) {
	x16, y16 := p.GetPosition16()
	const unit = 16.0
	shape := p.GetShape()
	return p.cfg.WorldToScreenF(
		float64(x16)/unit+float64(shape.Width())/2,
		float64(y16)/unit+float64(shape.Height()),
		float64(p.Altitude()),
	)
}

func (p *mockIsoPlayer) State() actors.ActorStateEnum    { return p.state }
func (p *mockIsoPlayer) SetImmobile(bool)                {}
func (p *mockIsoPlayer) GetCharacter() *actors.Character { return nil }
func (p *mockIsoPlayer) Update(_ body.BodiesSpace) error { return nil }

var (
	_ body.Collidable            = (*mockIsoBody)(nil)
	_ isometricphasescene.Player = (*mockIsoPlayer)(nil)
)

func TestIsoPhaseScene_DrawOrderFollowsIsoDepth(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})

	var log []string
	near := newMockIsoBody("near", 0, 0, &log)    // depth 0
	mid := newMockIsoBody("mid", 0, 50*16, &log)  // depth 800
	far := newMockIsoBody("far", 100*16, 0, &log) // depth 1600

	// Insert out of order; the scene must re-sort by wx+wy.
	scene.AddBodyForTest(far)
	scene.AddBodyForTest(near)
	scene.AddBodyForTest(mid)

	scene.Draw(ebiten.NewImage(320, 200))

	want := []string{"near", "mid", "far"}
	if len(log) != len(want) {
		t.Fatalf("draw calls = %v; want %v", log, want)
	}
	for i := range want {
		if log[i] != want[i] {
			t.Fatalf("draw order = %v; want %v", log, want)
		}
	}
}

func TestIsoPhaseScene_CameraFollowsProjectedPlayer(t *testing.T) {
	cfg := isometrickit.DefaultIsoConfig()
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
		IsoConfig:              cfg,
	})

	// World position (100,100) projects to (0,100): the camera must use the
	// projected X (0), not the world X (100).
	player := newMockIsoPlayer("player", 100*16, 100*16, cfg)
	scene.SetPlayerForTest(player)

	scene.OnStart()

	cam := scene.CameraForTest()
	if cam == nil {
		t.Fatal("camera is nil after OnStart")
	}
	if cam.IsFollowing() {
		t.Error("isometric camera must not follow world-space body positions")
	}
	wantX, wantY := player.ScreenPositionF()
	gotX, gotY := cam.GetCenter()
	if gotX != float64(wantX) || gotY != float64(wantY) {
		t.Errorf("camera center = (%.1f,%.1f); want projected (%.1f,%.1f)",
			gotX, gotY, float64(wantX), float64(wantY))
	}
}

// TestIsoPhaseScene_CameraUsesSubPixelProjection guards smooth diagonal
// scrolling: the camera must take the fractional projection, not the rounded
// integer one, for half-pixel world positions.
func TestIsoPhaseScene_CameraUsesSubPixelProjection(t *testing.T) {
	cfg := isometrickit.DefaultIsoConfig()
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
		IsoConfig:              cfg,
	})
	// 8/16 = 0.5 world px, which must survive projection.
	player := newMockIsoPlayer("player", 8, 8, cfg)
	scene.SetPlayerForTest(player)
	scene.OnStart()

	wantX, wantY := player.ScreenPositionF()
	gotX, gotY := scene.CameraForTest().GetCenter()
	if gotX != wantX || gotY != wantY {
		t.Errorf("camera center = (%.4f,%.4f); want sub-pixel (%.4f,%.4f)",
			gotX, gotY, wantX, wantY)
	}
	if wantX == math.Trunc(wantX) && wantY == math.Trunc(wantY) {
		t.Fatal("test position did not produce a fractional projection")
	}
}

func TestIsoPhaseScene_CameraTracksPlayerEachFrame(t *testing.T) {
	cfg := isometrickit.DefaultIsoConfig()
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
		IsoConfig:              cfg,
	})
	player := newMockIsoPlayer("player", 0, 0, cfg)
	scene.SetPlayerForTest(player)
	scene.OnStart()
	cam := scene.CameraForTest()
	startX, startY := cam.GetCenter()

	// A small move inside the dead zone must not scroll the camera.
	player.SetPosition16(16*16, 16*16)
	scene.BeforeCameraUpdate()
	gotX, gotY := cam.GetCenter()
	if gotX != startX || gotY != startY {
		t.Errorf("camera center in dead zone = (%.1f,%.1f); want unchanged (%.1f,%.1f)",
			gotX, gotY, startX, startY)
	}

	// A move past the dead zone scrolls the camera just enough to keep the
	// player on the dead-zone circle around the camera center.
	player.SetPosition16(200*16, 40*16)
	scene.BeforeCameraUpdate()

	reachX, reachY := player.ScreenPositionF()
	wantX, wantY := deadZoneCameraCenter(startX, startY, reachX, reachY, 40)
	gotX, gotY = cam.GetCenter()
	if math.Abs(gotX-wantX) > 1e-9 || math.Abs(gotY-wantY) > 1e-9 {
		t.Errorf("camera center after edge move = (%.1f,%.1f); want dead-zone circle center (%.1f,%.1f)",
			gotX, gotY, wantX, wantY)
	}
}

func TestIsoPhaseScene_DrawSyncsCameraToCurrentPlayerPosition(t *testing.T) {
	cfg := isometrickit.DefaultIsoConfig()
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
		IsoConfig:              cfg,
	})
	player := newMockIsoPlayer("player", 0, 0, cfg)
	scene.SetPlayerForTest(player)
	scene.OnStart()
	cam := scene.CameraForTest()
	startX, startY := cam.GetCenter()

	// Simulate Update: the camera hook runs against the old position, then the
	// player moves before the frame is drawn.
	scene.BeforeCameraUpdate()
	player.SetPosition16(400*16, 200*16)

	scene.Draw(ebiten.NewImage(320, 200))

	playerX, playerY := player.ScreenPositionF()
	wantX, wantY := deadZoneCameraCenter(startX, startY, playerX, playerY, 40)
	gotX, gotY := cam.GetCenter()
	if math.Abs(gotX-wantX) > 1e-9 || math.Abs(gotY-wantY) > 1e-9 {
		t.Errorf("camera center after Draw = (%.1f,%.1f); want dead-zone circle center (%.1f,%.1f)",
			gotX, gotY, wantX, wantY)
	}
}

// deadZoneCameraCenter returns the camera center that keeps the player on a
// circle of the given radius around the center, starting from (startX, startY).
func deadZoneCameraCenter(startX, startY, px, py, radius float64) (float64, float64) {
	dx, dy := px-startX, py-startY
	dist := math.Hypot(dx, dy)
	if dist <= radius || dist == 0 {
		return startX, startY
	}
	scale := (dist - radius) / dist
	return startX + dx*scale, startY + dy*scale
}

func TestIsoPhaseScene_ShadowsAreGroundProjected(t *testing.T) {
	cfg := isometrickit.DefaultIsoConfig()
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
		IsoConfig:    cfg,
	})

	airborne := newMockIsoBody("air", 60*16, 40*16, nil)
	airborne.SetAltitude(10)
	scene.AddBodyForTest(airborne)

	var got shadow.Bounds
	restore := shadow.SetOvalDrawerForTest(
		func(_ *ebiten.Image, _ *enginecamera.Controller, b shadow.Bounds, _ color.Color) {
			got = b
		},
	)
	defer restore()

	scene.Draw(ebiten.NewImage(320, 200))

	// Ground-projected shadow center: body world center (68, 56) → screen (24, 62).
	wantX, wantY := cfg.WorldToScreen(68, 56, 0)
	if got.CenterX != float64(wantX) || got.CenterY != float64(wantY) {
		t.Errorf("shadow center = (%.1f,%.1f); want projected (%.1f,%.1f)",
			got.CenterX, got.CenterY, float64(wantX), float64(wantY))
	}
}

func TestIsoPhaseScene_UpdateDoesNotPanic(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})
	scene.AddBodyForTest(newMockIsoBody("body", 0, 0, nil))

	if err := scene.Update(); err != nil {
		t.Fatalf("Update() error: %v", err)
	}
}

// mockItem is an items.Item that does not expose ScreenPosition, exercising
// the scene's generic ground-projection path for non-actor entities.
type mockItem struct {
	*bodyphysics.CollidableBody
	opts    *ebiten.DrawImageOptions
	removed bool
	drawLog *[]string
}

func (m *mockItem) Image() *ebiten.Image                   { return ebiten.NewImage(1, 1) }
func (m *mockItem) ImageOptions() *ebiten.DrawImageOptions { return m.opts }
func (m *mockItem) UpdateImageOptions()                    { *m.drawLog = append(*m.drawLog, m.ID()) }
func (m *mockItem) IsRemoved() bool                        { return m.removed }
func (m *mockItem) SetRemoved(v bool)                      { m.removed = v }

func TestIsoPhaseScene_DrawsItemsAtProjectedPosition(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})

	var log []string
	cb := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16))
	cb.SetID("item")
	cb.SetPosition16(20*16, 10*16)
	it := &mockItem{CollidableBody: cb, opts: &ebiten.DrawImageOptions{}, drawLog: &log}
	scene.AddBodyForTest(it)

	scene.Draw(ebiten.NewImage(320, 200))

	if len(log) != 1 || log[0] != "item" {
		t.Fatalf("item draw calls = %v; want [item]", log)
	}
}

func TestIsoPhaseScene_SkipsRemovedItems(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})

	var log []string
	cb := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16))
	cb.SetID("gone")
	it := &mockItem{CollidableBody: cb, opts: &ebiten.DrawImageOptions{}, removed: true, drawLog: &log}
	scene.AddBodyForTest(it)

	scene.Draw(ebiten.NewImage(320, 200))

	if len(log) != 0 {
		t.Fatalf("removed item must not be drawn; got %v", log)
	}
}

func TestIsoPhaseScene_IgnoresUnknownBodies(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})
	plain := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 4, 4))
	plain.SetID("plain")
	scene.AddBodyForTest(plain)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Draw panicked for unhandled body: %v", r)
		}
	}()
	scene.Draw(ebiten.NewImage(320, 200))
}

func TestIsoPhaseScene_NilImageOptionsDoesNotPanic(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		ScreenWidth:  320,
		ScreenHeight: 200,
	})
	b := newMockIsoBody("noopts", 0, 0, nil)
	b.opts = nil
	scene.AddBodyForTest(b)

	scene.Draw(ebiten.NewImage(320, 200))
}

func TestIsoPhaseScene_OnStartWithoutPlayerKeepsCamera(t *testing.T) {
	scene := isometricphasescene.NewForTest(isometricphasescene.TestOptions{
		CameraCenterX: 40,
		CameraCenterY: 60,
		ScreenWidth:   320,
		ScreenHeight:  200,
	})

	scene.OnStart()

	cam := scene.CameraForTest()
	gotX, gotY := cam.GetCenter()
	if gotX != 40 || gotY != 60 {
		t.Errorf("camera center = (%.1f,%.1f); want (40,60)", gotX, gotY)
	}
}
