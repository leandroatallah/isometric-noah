package isometricphasescene

import (
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	enginecamera "github.com/boilerplate/ebiten-template/internal/engine/render/camera"
	"github.com/boilerplate/ebiten-template/internal/engine/render/draworder"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
	"github.com/boilerplate/ebiten-template/internal/kit/render/shadow"
	beatemupphasescene "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases/beatemup"
	"github.com/hajimehoshi/ebiten/v2"
)

// removableDrawable is a non-actor entity that can be collected (items).
// items.Item satisfies it.
type removableDrawable interface {
	IsRemoved() bool
}

// IsoPhaseScene is the kit-level isometric phase scene. It composes the
// beat-em-up scene (physics, pause menu, sequences, goals, death handling) and
// overrides the draw pipeline with diamond-grid projection and ordering.
type IsoPhaseScene struct {
	*beatemupphasescene.BeatemupPhaseScene

	cfg    isometrickit.IsoConfig
	player Player
}

// IsoConfig returns the projection configuration used by this scene.
func (s *IsoPhaseScene) IsoConfig() isometrickit.IsoConfig {
	return s.cfg
}

// wireHooks installs the isometric overrides on the composed beat-em-up scene.
func (s *IsoPhaseScene) wireHooks() {
	base := s.BeatemupPhaseScene
	base.SortBodies = draworder.SortByIsoDepth
	base.SetShadowDrawer(s.drawShadows)
	base.SetBodyDrawer(s.drawBody)
	base.BeforeCameraUpdate = s.followProjectedPlayer
}

// OnStart starts the composed scene, then switches the camera to follow the
// player's projected screen position. Isometric camera bounds clamping to map
// extents is out of scope for the first version (see the epic parking lot), so
// world-space bounds set by the beat-em-up start path are cleared.
func (s *IsoPhaseScene) OnStart() {
	s.BeatemupPhaseScene.OnStart()

	s.installTilemapProjection()

	cam := s.Camera()
	if cam == nil {
		return
	}
	cam.SetFollowing(false)
	cam.SetBounds(nil)
	// Iso rendering uses integer projected coordinates. Smoothing interpolates
	// the camera center to fractional pixels, which makes the pre-rendered
	// tilemap shimmer and the sprite jitter. Lock the camera to the player.
	cam.DisableSmoothing()
	s.followProjectedPlayer()
}

// installTilemapProjection enables the diamond-grid draw path on the loaded
// tilemap. Tiled maps declare orientation in the .tmj; the scene supplies the
// projection so game layers only have to point at the asset.
func (s *IsoPhaseScene) installTilemapProjection() {
	ts := s.TilemapScene()
	if ts == nil {
		return
	}
	applyIsoProjection(ts.Tilemap(), s.cfg)
}

// applyIsoProjection enables the diamond-grid draw path on tm. It returns true
// when a projection was installed and false for nil, non-isometric, or already
// configured maps.
func applyIsoProjection(tm *tilemap.Tilemap, cfg isometrickit.IsoConfig) bool {
	if tm == nil || tm.Orientation != "isometric" || tm.IsoProjection != nil {
		return false
	}
	tm.IsoProjection = isometrickit.NewTileProjection(cfg)
	tm.ResetImage()
	if opts := tm.ImageOptions(); opts != nil {
		// The camera moves at sub-pixel offsets so diagonal scrolling is smooth;
		// linear filtering prevents the pre-rendered map from snapping/shimmering.
		opts.Filter = ebiten.FilterLinear
	}
	return true
}

// fractionalScreenPlayer exposes sub-pixel projected positions.
type fractionalScreenPlayer interface {
	ScreenPositionF() (sx, sy float64)
}

// followProjectedPlayer centers the camera on the player's projected screen
// position. Called on start and once per frame before the camera advances.
func (s *IsoPhaseScene) followProjectedPlayer() {
	if s.player == nil {
		return
	}
	cam := s.Camera()
	if cam == nil {
		return
	}
	if fp, ok := s.player.(fractionalScreenPlayer); ok {
		sx, sy := fp.ScreenPositionF()
		cam.SetCenter(sx, sy)
		return
	}
	sx, sy := s.player.ScreenPosition()
	cam.SetCenter(float64(sx), float64(sy))
}

// Draw centers the camera on the player's current position, then renders the
// composed beat-em-up scene. The base Update path advances the camera before
// actors move, leaving the sprite one frame ahead of the projection; snapping
// again here avoids a 1-frame lag between sprite and map.
func (s *IsoPhaseScene) Draw(screen *ebiten.Image) {
	s.followProjectedPlayer()
	s.BeatemupPhaseScene.Draw(screen)
}

// drawShadows draws ground shadows at the projected ground position. Only
// airborne bodies produce a shadow, matching the beat-em-up behaviour.
func (s *IsoPhaseScene) drawShadows(screen *ebiten.Image, bodies []body.Collidable) {
	cam := s.Camera()
	if cam == nil {
		return
	}
	for _, b := range bodies {
		ab, ok := b.(shadow.AltitudeBody)
		if !ok || ab.Altitude() <= 0 {
			continue
		}
		bounds := shadow.ComputeBounds(ab)
		// ComputeBounds uses the visually raised anchor (GetPositionMin is
		// groundY - altitude). Project the ground-plane foot center instead.
		bounds.CenterY += float64(ab.Altitude())
		sx, sy := s.cfg.WorldToScreen(int(bounds.CenterX), int(bounds.CenterY), 0)
		bounds.CenterX = float64(sx)
		bounds.CenterY = float64(sy)
		shadow.DrawAt(screen, cam, bounds, shadow.ShadowColor)
	}
}

// drawBody draws one body at its projected screen position. It returns false
// for bodies it does not handle so the beat-em-up fallback can render them.
func (s *IsoPhaseScene) drawBody(screen *ebiten.Image, b body.Collidable) bool {
	d, ok := b.(body.Drawable)
	if !ok {
		return false
	}
	if r, ok := b.(removableDrawable); ok && r.IsRemoved() {
		return true
	}
	s.drawProjected(screen, b, d)
	return true
}

// drawProjected draws d, whose ImageOptions encode world-space placement,
// shifted so the sprite's bottom-center (the foot anchor) lands on the
// projected ground point. Because the diamond projection is affine, a single
// translation is exact and sprites stay upright (billboard).
func (s *IsoPhaseScene) drawProjected(screen *ebiten.Image, b body.Collidable, d body.Drawable) {
	opts := d.ImageOptions()
	d.UpdateImageOptions()
	if opts == nil {
		return
	}
	// Match the sub-pixel camera; nearest filtering would snap the sprite and
	// make diagonal motion jitter.
	opts.Filter = ebiten.FilterLinear

	// UpdateImageOptions anchored the sprite at GetPositionMin (ground minus
	// altitude) in integer world pixels. Project the fractional ground anchor
	// instead so the sprite tracks the camera exactly while scrolling.
	x16, y16 := b.GetPosition16()
	unit := float64(fp16.To16(1))
	shape := b.GetShape()
	w, h := float64(shape.Width()), float64(shape.Height())
	gx, gy := float64(x16)/unit, float64(y16)/unit
	altitude := float64(b.Altitude())

	sx, sy := s.cfg.WorldToScreenF(gx+w/2, gy+h, altitude)

	ax, ay := b.GetPositionMin()
	opts.GeoM.Translate(sx-(float64(ax)+w/2), sy-(float64(ay)+h))
	s.Camera().Draw(d.Image(), opts, screen)
}

// SetPlayerForTest injects a mock player into both the composed scene and the
// isometric projection path.
func (s *IsoPhaseScene) SetPlayerForTest(p Player) {
	s.player = p
	s.BeatemupPhaseScene.SetPlayerForTest(p)
}

// --- test support -----------------------------------------------------------

// TestOptions configures a scene created via NewForTest.
type TestOptions struct {
	CameraCenterX          float64
	CameraCenterY          float64
	ScreenWidth            float64
	ScreenHeight           float64
	HasPlayerStartPosition bool
	IsoConfig              isometrickit.IsoConfig
}

// NewForTest creates an IsoPhaseScene in a minimal headless state suitable for
// unit tests. It must not be used in production code.
func NewForTest(opts TestOptions) *IsoPhaseScene {
	cfg := opts.IsoConfig
	if cfg == (isometrickit.IsoConfig{}) {
		cfg = isometrickit.DefaultIsoConfig()
	}
	base := beatemupphasescene.NewForTest(beatemupphasescene.TestOptions{
		CameraCenterX:          opts.CameraCenterX,
		CameraCenterY:          opts.CameraCenterY,
		ScreenWidth:            opts.ScreenWidth,
		ScreenHeight:           opts.ScreenHeight,
		HasPlayerStartPosition: opts.HasPlayerStartPosition,
	})

	s := &IsoPhaseScene{
		BeatemupPhaseScene: base,
		cfg:                cfg,
	}
	s.wireHooks()
	return s
}

// CameraForTest returns the underlying engine camera controller.
func (s *IsoPhaseScene) CameraForTest() *enginecamera.Controller {
	return s.Camera()
}
