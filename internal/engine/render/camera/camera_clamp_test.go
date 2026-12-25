package camera

import (
	"image"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
)

// newClampController builds a controller on the given viewport after pinning
// the config, restoring the global config afterwards (SPEC §4 invariant: the
// camera is constructed after config.Set so screenWidth/Height match cfg).
func newClampController(t *testing.T, screenW, screenH int) *Controller {
	t.Helper()
	original := *config.Get()
	t.Cleanup(func() { config.Set(&original) })
	config.Set(&config.AppConfig{ScreenWidth: screenW, ScreenHeight: screenH})
	return NewController(float64(screenW)/2, float64(screenH)/2)
}

// SPEC §4: a degenerate (viewport-sized-smaller) bound must collapse the
// clamp range to the bounds center instead of producing minX > maxX, which
// oscillates on repeated clamps.
func TestClampToBounds_ViewportLargerThanBounds(t *testing.T) {
	ctrl := newClampController(t, 320, 180)
	bounds := image.Rect(0, 0, 240, 144)
	ctrl.SetBounds(&bounds)

	// Any center must clamp to the bounds center (120, 72).
	gotX, gotY := ctrl.clampToBounds(0, 0)
	if gotX != 120 || gotY != 72 {
		t.Errorf("clampToBounds(0,0) = (%v,%v), want (120,72)", gotX, gotY)
	}

	// Idempotent: a second clamp must not oscillate.
	gotX2, gotY2 := ctrl.clampToBounds(gotX, gotY)
	if gotX2 != gotX || gotY2 != gotY {
		t.Errorf("second clamp = (%v,%v), want no-op (%v,%v)", gotX2, gotY2, gotX, gotY)
	}

	// SetBounds snaps the stored center to the in-bounds position too.
	cx, cy := ctrl.GetCenter()
	if cx != 120 || cy != 72 {
		t.Errorf("center after SetBounds = (%v,%v), want (120,72)", cx, cy)
	}
}

// SPEC §4: bounds larger than the viewport keep the classic range clamp.
func TestClampToBounds_ExistingRangeBehaviorPreserved(t *testing.T) {
	ctrl := newClampController(t, 320, 180)
	bounds := image.Rect(0, 0, 640, 360)
	ctrl.SetBounds(&bounds)

	// center (0,0) clamps into [160,480] x [90,270].
	gotX, gotY := ctrl.clampToBounds(0, 0)
	if gotX < 160 || gotX > 480 {
		t.Errorf("clamp X = %v, want in [160,480]", gotX)
	}
	if gotY < 90 || gotY > 270 {
		t.Errorf("clamp Y = %v, want in [90,270]", gotY)
	}

	// In-bounds centers pass through untouched.
	gotX, gotY = ctrl.clampToBounds(300, 200)
	if gotX != 300 || gotY != 200 {
		t.Errorf("in-bounds clamp = (%v,%v), want (300,200)", gotX, gotY)
	}
}

func TestSetCenterClampedRespectsBounds(t *testing.T) {
	ctrl := newClampController(t, 640, 360)
	bounds := image.Rect(0, 0, 1280, 720)
	ctrl.SetBounds(&bounds)

	ctrl.SetCenterClamped(0, 0)
	cx, cy := ctrl.GetCenter()
	if cx != 320 || cy != 180 {
		t.Errorf("clamped center = (%v,%v), want (320,180)", cx, cy)
	}

	ctrl.SetCenterClamped(600, 400)
	cx, cy = ctrl.GetCenter()
	if cx != 600 || cy != 400 {
		t.Errorf("in-bounds center = (%v,%v), want (600,400)", cx, cy)
	}
}

func TestSetBoundsWithoutSnapKeepsCenter(t *testing.T) {
	ctrl := newClampController(t, 320, 180)
	ctrl.SetCenter(50, 60)
	bounds := image.Rect(0, 0, 100, 100)

	ctrl.SetBoundsWithoutSnap(&bounds)

	cx, cy := ctrl.GetCenter()
	if cx != 50 || cy != 60 {
		t.Errorf("center after SetBoundsWithoutSnap = (%v,%v), want (50,60)", cx, cy)
	}
	if ctrl.Bounds() == nil || *ctrl.Bounds() != bounds {
		t.Errorf("bounds = %v; want %v", ctrl.Bounds(), bounds)
	}

	clampedX, clampedY := ctrl.ClampCenterTo(&bounds, 0, 0)
	if clampedX != 50 || clampedY != 50 {
		t.Errorf("ClampCenterTo = (%v,%v), want (50,50)", clampedX, clampedY)
	}
}

// SPEC §4: nil bounds leave the position unchanged.
func TestClampToBounds_NilBoundsPassthrough(t *testing.T) {
	ctrl := newClampController(t, 320, 180)
	gotX, gotY := ctrl.clampToBounds(5, 7)
	if gotX != 5 || gotY != 7 {
		t.Errorf("clampToBounds with nil bounds = (%v,%v), want (5,7)", gotX, gotY)
	}
}
