package isometricphasescene

import (
	"image"
	"math"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestIsoFilterDefaultCrisp(t *testing.T) {
	prev := *config.Get()
	t.Cleanup(func() { config.Set(&prev) })

	config.Set(&config.AppConfig{ScreenWidth: 320, ScreenHeight: 200})
	live := config.Get()

	if got := isoFilter(); got != ebiten.FilterNearest {
		t.Fatalf("default isoFilter() = %v, want FilterNearest", got)
	}

	live.IsoLinearFilter = true
	if got := isoFilter(); got != ebiten.FilterLinear {
		t.Fatalf("toggled isoFilter() = %v, want FilterLinear", got)
	}

	live.IsoLinearFilter = false
	if got := isoFilter(); got != ebiten.FilterNearest {
		t.Fatalf("restored isoFilter() = %v, want FilterNearest", got)
	}
}

type filterTestBody struct {
	*bodyphysics.CollidableBody
	img  *ebiten.Image
	opts *ebiten.DrawImageOptions
}

func (b *filterTestBody) Image() *ebiten.Image                   { return b.img }
func (b *filterTestBody) ImageOptions() *ebiten.DrawImageOptions { return b.opts }
func (b *filterTestBody) UpdateImageOptions()                    {}

func TestDrawProjectedAppliesFilterToggle(t *testing.T) {
	prev := *config.Get()
	t.Cleanup(func() { config.Set(&prev) })

	cfg := &config.AppConfig{ScreenWidth: 320, ScreenHeight: 200}
	config.Set(cfg)
	live := config.Get()

	scene := NewForTest(TestOptions{
		ScreenWidth:   320,
		ScreenHeight:  200,
		CameraCenterX: 160,
		CameraCenterY: 100,
	})
	b := &filterTestBody{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 16, 16)),
		img:            ebiten.NewImage(16, 16),
		opts:           &ebiten.DrawImageOptions{},
	}
	screen := ebiten.NewImage(320, 200)

	scene.drawProjected(screen, b, b)
	if b.opts.Filter != ebiten.FilterNearest {
		t.Fatalf("default sprite filter = %v, want FilterNearest", b.opts.Filter)
	}

	live.IsoLinearFilter = true
	scene.drawProjected(screen, b, b)
	if b.opts.Filter != ebiten.FilterLinear {
		t.Fatalf("toggled sprite filter = %v, want FilterLinear", b.opts.Filter)
	}

	live.IsoLinearFilter = false
	scene.drawProjected(screen, b, b)
	if b.opts.Filter != ebiten.FilterNearest {
		t.Fatalf("restored sprite filter = %v, want FilterNearest", b.opts.Filter)
	}
}

func TestApplyIsoProjection(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32, OriginX: 5, OriginY: 7}

	t.Run("installs on isometric map", func(t *testing.T) {
		tm := &tilemap.Tilemap{Orientation: "isometric"}
		if !applyIsoProjection(tm, cfg) {
			t.Fatal("expected projection to be installed")
		}
		if tm.IsoProjection == nil {
			t.Fatal("IsoProjection is nil after install")
		}
		want := isometrickit.NewTileProjection(cfg)
		if *tm.IsoProjection != *want {
			t.Errorf("IsoProjection = %+v; want %+v", *tm.IsoProjection, *want)
		}
	})

	t.Run("skips nil map", func(t *testing.T) {
		if applyIsoProjection(nil, cfg) {
			t.Error("expected false for nil tilemap")
		}
	})

	t.Run("skips orthogonal map", func(t *testing.T) {
		tm := &tilemap.Tilemap{Orientation: "orthogonal"}
		if applyIsoProjection(tm, cfg) {
			t.Error("expected false for orthogonal tilemap")
		}
		if tm.IsoProjection != nil {
			t.Error("orthogonal tilemap must not receive an iso projection")
		}
	})

	t.Run("keeps existing projection", func(t *testing.T) {
		existing := isometrickit.NewTileProjection(isometrickit.IsoConfig{TileW: 128, TileH: 64})
		tm := &tilemap.Tilemap{Orientation: "isometric", IsoProjection: existing}
		if applyIsoProjection(tm, cfg) {
			t.Error("expected false when a projection is already configured")
		}
		if tm.IsoProjection != existing {
			t.Error("existing projection must be preserved")
		}
	})
}

func TestIsoPhaseScene_TriggerScreenFlashConsumedByDraw(t *testing.T) {
	prev := *config.Get()
	config.Set(&config.AppConfig{ScreenWidth: 320, ScreenHeight: 200})
	defer config.Set(&prev)

	scene := NewForTest(TestOptions{ScreenWidth: 320, ScreenHeight: 200})
	scene.TriggerScreenFlash()
	if scene.flashCount != 2 {
		t.Fatalf("flashCount = %d; want 2", scene.flashCount)
	}

	scene.Draw(ebiten.NewImage(320, 200))

	if scene.flashCount != 1 {
		t.Errorf("flashCount after Draw = %d; want 1", scene.flashCount)
	}
}

func TestProjectedCollisionEdgesUsesIsoProjection(t *testing.T) {
	scene := NewForTest(TestOptions{
		IsoConfig: isometrickit.IsoConfig{TileW: 64, TileH: 32},
	})

	rect := image.Rect(32, 32, 48, 48)
	got := scene.projectedCollisionEdges(rect)

	want := [][4]float64{
		{-16, 24, -8, 28},
		{-8, 28, -24, 36},
		{-24, 36, -32, 32},
		{-32, 32, -16, 24},
	}
	if len(got) != len(want) {
		t.Fatalf("edges = %d; want %d", len(got), len(want))
	}
	for i := range want {
		for j := range want[i] {
			if math.Abs(got[i][j]-want[i][j]) > 0.001 {
				t.Fatalf("edge[%d][%d] = %.3f; want %.3f", i, j, got[i][j], want[i][j])
			}
		}
	}
}

// TestScreenCollisionEdgesAppliesCameraTransform guards the debug boxes against
// staying pinned to the screen when -cam-debug zooms or pans: every projected
// edge must be run through the same camera transform used for the tilemap.
func TestScreenCollisionEdgesAppliesCameraTransform(t *testing.T) {
	const (
		screenW = 320.0
		screenH = 200.0
		centerX = 160.0
		centerY = 100.0
		zoom    = 2.0
	)

	scene := NewForTest(TestOptions{
		ScreenWidth:   screenW,
		ScreenHeight:  screenH,
		CameraCenterX: centerX,
		CameraCenterY: centerY,
		IsoConfig:     isometrickit.IsoConfig{TileW: 64, TileH: 32},
	})
	cam := scene.CameraForTest()
	cam.DisableSmoothing()
	cam.Kamera().ZoomFactor = zoom
	cam.SetCenter(centerX, centerY)

	rect := image.Rect(32, 32, 64, 64)
	projected := scene.projectedCollisionEdges(rect)
	got := scene.screenCollisionEdges(cam, rect)

	cx, cy := cam.GetActualCenter()
	screenCX := cam.Width() / 2
	screenCY := cam.Height() / 2

	if len(got) != len(projected) {
		t.Fatalf("edges = %d; want %d", len(got), len(projected))
	}
	for i := range projected {
		for j := 0; j < 4; j += 2 {
			wx := projected[i][j]
			wy := projected[i][j+1]
			wantX := (wx-cx)*zoom + screenCX
			wantY := (wy-cy)*zoom + screenCY
			if math.Abs(got[i][j]-wantX) > 0.001 || math.Abs(got[i][j+1]-wantY) > 0.001 {
				t.Fatalf("screen edge[%d] point = (%.2f,%.2f); want (%.2f,%.2f)",
					i, got[i][j], got[i][j+1], wantX, wantY)
			}
		}
	}
}

// TestScreenCollisionEdgesScaleWithZoom proves the debug boxes are not pinned
// to a fixed screen rectangle: an increased zoom must scale the edges about the
// camera center.
type cameraAreaTestPlayer struct {
	*bodyphysics.CollidableBody
	img  *ebiten.Image
	opts *ebiten.DrawImageOptions
}

func (p *cameraAreaTestPlayer) Image() *ebiten.Image                   { return p.img }
func (p *cameraAreaTestPlayer) ImageOptions() *ebiten.DrawImageOptions { return p.opts }
func (p *cameraAreaTestPlayer) UpdateImageOptions()                    {}
func (p *cameraAreaTestPlayer) State() actors.ActorStateEnum           { return actors.Idle }
func (p *cameraAreaTestPlayer) SetImmobile(bool)                       {}
func (p *cameraAreaTestPlayer) GetCharacter() *actors.Character        { return nil }
func (p *cameraAreaTestPlayer) Update(body.BodiesSpace) error          { return nil }
func (p *cameraAreaTestPlayer) ScreenPosition() (int, int) {
	x, y := p.GetPositionMin()
	shape := p.GetShape()
	return isometrickit.DefaultIsoConfig().WorldToScreen(
		x+shape.Width()/2, y+shape.Height()/2, 0,
	)
}

func TestCameraAreasClampAndCenterActiveArea(t *testing.T) {
	prev := *config.Get()
	t.Cleanup(func() { config.Set(&prev) })
	config.Set(&config.AppConfig{ScreenWidth: 320, ScreenHeight: 200})

	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32}
	scene := NewForTest(TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
		IsoConfig:              cfg,
	})
	player := &cameraAreaTestPlayer{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 10, 10)),
		img:            ebiten.NewImage(10, 10),
		opts:           &ebiten.DrawImageOptions{},
	}
	player.SetPosition(20, 20)
	scene.SetPlayerForTest(player)

	areaA := image.Rect(0, 0, 100, 100)
	areaB := image.Rect(200, 0, 600, 200)
	boundsA, ok := scene.projectWorldRect(areaA)
	if !ok {
		t.Fatal("projectWorldRect(areaA) failed")
	}
	boundsB, ok := scene.projectWorldRect(areaB)
	if !ok {
		t.Fatal("projectWorldRect(areaB) failed")
	}
	scene.cameraAreas = []cameraArea{
		{world: areaA, bounds: boundsA},
		{world: areaB, bounds: boundsB},
	}
	scene.cameraAreaIndex = -1

	scene.followProjectedPlayer()
	cam := scene.Camera()
	if cam.Bounds() == nil || *cam.Bounds() != boundsA {
		t.Fatalf("camera bounds = %v; want areaA %v", cam.Bounds(), boundsA)
	}

	// Area A is smaller than the viewport, so the camera centers on it.
	wantCenterX := float64(boundsA.Min.X+boundsA.Max.X) / 2
	wantCenterY := float64(boundsA.Min.Y+boundsA.Max.Y) / 2
	gotX, gotY := cam.GetCenter()
	if gotX != wantCenterX || gotY != wantCenterY {
		t.Errorf("areaA center = (%.1f,%.1f); want centered (%.1f,%.1f)",
			gotX, gotY, wantCenterX, wantCenterY)
	}

	// Moving into area B switches bounds and starts a smooth pan instead of a
	// one-frame jump.
	player.SetPosition(220, 20)
	scene.followProjectedPlayer()
	firstX, firstY := cam.GetCenter()
	if math.Hypot(firstX-gotX, firstY-gotY) > 5 {
		t.Fatalf("camera jumped to (%.1f,%.1f) on first area frame; want a small step near (%.1f,%.1f)",
			firstX, firstY, gotX, gotY)
	}
	for i := 0; i < cameraAreaSmoothFrames; i++ {
		scene.followProjectedPlayer()
	}
	if cam.Bounds() == nil || *cam.Bounds() != boundsB {
		t.Fatalf("camera bounds after pan = %v; want areaB %v", cam.Bounds(), boundsB)
	}
	gotX, gotY = cam.GetCenter()
	if gotX < float64(boundsB.Min.X+160) || gotX > float64(boundsB.Max.X-160) {
		t.Errorf("camera X %.1f outside areaB clamp range [%d,%d]",
			gotX, boundsB.Min.X+160, boundsB.Max.X-160)
	}
	if gotY != float64(boundsB.Min.Y+100) {
		t.Errorf("camera Y = %.1f; want clamped to areaB top edge %d",
			gotY, boundsB.Min.Y+100)
	}
	// The pan must join normal follow without a jump: one more follow step
	// with a still player must not move the camera.
	scene.followProjectedPlayer()
	nextX, nextY := cam.GetCenter()
	if math.Abs(nextX-gotX) > 1e-3 || math.Abs(nextY-gotY) > 1e-3 {
		t.Errorf("camera after pan = (%.1f,%.1f); next follow moved it to (%.1f,%.1f)",
			gotX, gotY, nextX, nextY)
	}
}

// TestCameraAreaPanSmallAreasDoesNotJump guards panning between two areas whose
// combined bounds are smaller than the viewport. The camera controller must not
// clamp the interpolated center to the bounds center during the pan.
func TestCameraAreaPanSmallAreasDoesNotJump(t *testing.T) {
	prev := *config.Get()
	t.Cleanup(func() { config.Set(&prev) })
	config.Set(&config.AppConfig{ScreenWidth: 320, ScreenHeight: 200})

	scene := NewForTest(TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
		IsoConfig:              isometrickit.IsoConfig{TileW: 64, TileH: 32},
	})
	player := &cameraAreaTestPlayer{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 10, 10)),
		img:            ebiten.NewImage(10, 10),
		opts:           &ebiten.DrawImageOptions{},
	}
	player.SetPosition(10, 10)
	scene.SetPlayerForTest(player)

	areaA := image.Rect(0, 0, 64, 32)
	areaB := image.Rect(128, 0, 192, 32)
	boundsA, ok := scene.projectWorldRect(areaA)
	if !ok {
		t.Fatal("projectWorldRect(areaA) failed")
	}
	boundsB, ok := scene.projectWorldRect(areaB)
	if !ok {
		t.Fatal("projectWorldRect(areaB) failed")
	}
	scene.cameraAreas = []cameraArea{
		{world: areaA, bounds: boundsA},
		{world: areaB, bounds: boundsB},
	}
	scene.cameraAreaIndex = -1

	scene.followProjectedPlayer()
	cam := scene.Camera()
	fromX, fromY := cam.GetCenter()

	// Enter area B: the pan starts. Run the full update loop (follow + camera
	// Update) and check the center moves along the eased path, not to the
	// union bounds center.
	player.SetPosition(150, 10)
	scene.followProjectedPlayer()
	playerX, playerY := player.ScreenPosition()
	wantX, wantY := cam.ClampCenterTo(&boundsB, float64(playerX), float64(playerY))
	for frame := 1; frame <= cameraAreaSmoothFrames; frame++ {
		if frame > 1 {
			scene.followProjectedPlayer()
		}
		cam.Update()
		tt := float64(frame) / float64(cameraAreaSmoothFrames)
		eased := tt * tt * (3 - 2*tt)
		eXP := fromX + (wantX-fromX)*eased
		eY := fromY + (wantY-fromY)*eased
		gotX, gotY := cam.GetCenter()
		if math.Abs(gotX-eXP) > 0.001 || math.Abs(gotY-eY) > 0.001 {
			t.Fatalf("pan frame %d center = (%.2f,%.2f); want eased (%.2f,%.2f)",
				frame, gotX, gotY, eXP, eY)
		}
	}
	if cam.Bounds() == nil || *cam.Bounds() != boundsB {
		t.Fatalf("camera bounds after pan = %v; want areaB %v", cam.Bounds(), boundsB)
	}
}

func TestCameraLookAheadLeadsPlayerAfterWalking(t *testing.T) {
	prev := *config.Get()
	t.Cleanup(func() { config.Set(&prev) })
	config.Set(&config.AppConfig{ScreenWidth: 320, ScreenHeight: 200})

	scene := NewForTest(TestOptions{
		ScreenWidth:            320,
		ScreenHeight:           200,
		HasPlayerStartPosition: true,
		IsoConfig:              isometrickit.IsoConfig{TileW: 64, TileH: 32},
	})
	player := &cameraAreaTestPlayer{
		CollidableBody: bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 10, 10)),
		img:            ebiten.NewImage(10, 10),
		opts:           &ebiten.DrawImageOptions{},
	}
	player.SetPosition(0, 0)
	scene.SetPlayerForTest(player)
	scene.OnStart()
	cam := scene.Camera()
	startX, startY := cam.GetCenter()

	// A short walk stays inside the dead zone, so the camera does not move yet.
	for frame := 1; frame <= 2; frame++ {
		player.SetPosition(frame*8, 0)
		scene.BeforeCameraUpdate()
	}
	gotX, gotY := cam.GetCenter()
	if gotX != startX || gotY != startY {
		t.Fatalf("camera moved during short walk = (%.1f,%.1f); want start (%.1f,%.1f)",
			gotX, gotY, startX, startY)
	}

	// Keep walking in the same direction; the camera must settle ahead of the
	// player along the screen-space movement direction.
	for frame := 3; frame <= 80; frame++ {
		player.SetPosition(frame*8, 0)
		scene.BeforeCameraUpdate()
	}
	playerX, playerY := player.ScreenPosition()
	dirX, dirY := 4.0/math.Hypot(4, 2), 2.0/math.Hypot(4, 2)
	wantLeadX := float64(playerX) + cameraLookAheadDistance*dirX
	wantLeadY := float64(playerY) + cameraLookAheadDistance*dirY
	gotX, gotY = cam.GetCenter()
	if math.Abs(gotX-wantLeadX) > 0.5 || math.Abs(gotY-wantLeadY) > 0.5 {
		t.Errorf("camera center after walk = (%.1f,%.1f); want ahead of player (%.1f,%.1f)",
			gotX, gotY, wantLeadX, wantLeadY)
	}

	// The lead must not snap away when the player stops.
	for i := 0; i < 20; i++ {
		scene.BeforeCameraUpdate()
	}
	afterX, afterY := cam.GetCenter()
	if math.Abs(afterX-gotX) > 0.001 || math.Abs(afterY-gotY) > 0.001 {
		t.Errorf("camera moved after stop = (%.1f,%.1f); want (%.1f,%.1f)",
			afterX, afterY, gotX, gotY)
	}
}

func TestScreenCollisionEdgesScaleWithZoom(t *testing.T) {
	scene := NewForTest(TestOptions{
		ScreenWidth:   320,
		ScreenHeight:  200,
		CameraCenterX: 160,
		CameraCenterY: 100,
		IsoConfig:     isometrickit.IsoConfig{TileW: 64, TileH: 32},
	})
	cam := scene.CameraForTest()
	cam.DisableSmoothing()
	cam.SetCenter(160, 100)

	rect := image.Rect(160, 100, 224, 132)

	cam.Kamera().ZoomFactor = 1
	cam.SetCenter(160, 100)
	atOne := scene.screenCollisionEdges(cam, rect)
	cam.Kamera().ZoomFactor = 2
	cam.SetCenter(160, 100)
	atTwo := scene.screenCollisionEdges(cam, rect)

	for i := range atOne {
		lenOne := math.Hypot(atOne[i][2]-atOne[i][0], atOne[i][3]-atOne[i][1])
		lenTwo := math.Hypot(atTwo[i][2]-atTwo[i][0], atTwo[i][3]-atTwo[i][1])
		if math.Abs(lenTwo-2*lenOne) > 0.001 {
			t.Fatalf("edge[%d] length at zoom 2 = %.2f; want 2× zoom-1 length %.2f",
				i, lenTwo, 2*lenOne)
		}
	}
}
