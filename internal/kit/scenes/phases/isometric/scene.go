package isometricphasescene

import (
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	enginecamera "github.com/boilerplate/ebiten-template/internal/engine/render/camera"
	"github.com/boilerplate/ebiten-template/internal/engine/render/draworder"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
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
	return true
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
	sx, sy := s.player.ScreenPosition()
	cam.SetCenter(float64(sx), float64(sy))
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
	wx, wy := b.GetPositionMin() // ground position minus altitude
	w, h := b.GetShape().Width(), b.GetShape().Height()
	sx, sy := s.cfg.WorldToScreen(wx+w/2, wy+h, 0)
	opts.GeoM.Translate(float64(sx-(wx+w/2)), float64(sy-(wy+h)))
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
