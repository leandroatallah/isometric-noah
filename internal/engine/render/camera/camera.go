package camera

import (
	"image"
	"image/color"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/setanarut/kamera/v2"
)

// Lazily initialised debug image: allocated once per process
//
//nolint:gochecknoglobals
var collisionBoxImage *ebiten.Image

func init() {
	collisionBoxImage = ebiten.NewImage(1, 1)
	collisionBoxImage.Fill(color.White)
}

type Controller struct {
	cam                *kamera.Camera
	target             body.Collidable
	followTarget       body.Body
	DeadZoneRadius     float64
	SmoothingFactor    float64
	isFollowing        bool
	centerX, centerY   float64
	screenWidth        float64
	screenHeight       float64
	bounds             *image.Rectangle
	VerticalOnlyUpward bool
	lastTargetY        float64
	initialized        bool
}

func NewController(x, y float64) *Controller {
	cfg := config.Get()
	cam := kamera.NewCamera(x, y, float64(cfg.ScreenWidth), float64(cfg.ScreenHeight))
	cam.SmoothType = kamera.SmoothDamp
	cam.ShakeEnabled = true

	// Create a body to be the camera's direct target
	// targetBody := physics.NewPhysicsBody(physics.NewRect(0, 0, 1, 1))
	targetBody := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, 1, 1))

	return &Controller{
		cam:          cam,
		target:       targetBody,
		isFollowing:  false,
		centerX:      x,
		centerY:      y,
		screenWidth:  float64(cfg.ScreenWidth),
		screenHeight: float64(cfg.ScreenHeight),
	}
}

func NewCamera(x, y int) *kamera.Camera {
	cfg := config.Get()
	c := kamera.NewCamera(
		float64(x),
		float64(x),
		float64(cfg.ScreenWidth),
		float64(cfg.ScreenHeight),
	)
	c.SmoothType = kamera.SmoothDamp
	c.ShakeEnabled = true
	return c
}

func (c *Controller) IsFollowing() bool {
	return c.isFollowing
}

func (c *Controller) FollowTarget() body.Body {
	return c.followTarget
}

func (c *Controller) SetFollowing(following bool) {
	c.isFollowing = following
}

// SetBounds restricts the camera movement to the specified rectangle. If the
// camera is already positioned outside the new bounds, it is snapped to the
// nearest in-bounds center so the viewport does not glide into place on the
// next Update.
func (c *Controller) SetBounds(bounds *image.Rectangle) {
	c.bounds = bounds
	if bounds == nil {
		return
	}
	cx, cy := c.GetActualCenter()
	cx, cy = c.clampToBounds(cx, cy)
	c.SetCenter(cx, cy)
}

// SetBoundsWithoutSnap restricts camera movement to the given rectangle without
// moving the current center. Use it when the caller animates into the new
// bounds over several frames.
func (c *Controller) SetBoundsWithoutSnap(bounds *image.Rectangle) {
	c.bounds = bounds
}

// ClampCenter returns x, y clamped to the current bounds.
func (c *Controller) ClampCenter(x, y float64) (float64, float64) {
	return clampToBounds(c.bounds, x, y, c.screenWidth, c.screenHeight)
}

// ClampCenterTo returns x, y clamped to bounds regardless of the current bounds.
func (c *Controller) ClampCenterTo(bounds *image.Rectangle, x, y float64) (float64, float64) {
	return clampToBounds(bounds, x, y, c.screenWidth, c.screenHeight)
}

// clampToBounds clamps a camera center position to the configured bounds.
func (c *Controller) clampToBounds(x, y float64) (float64, float64) {
	return clampToBounds(c.bounds, x, y, c.screenWidth, c.screenHeight)
}

// clampToBounds clamps a camera center position to bounds. Bounds describe the
// world rectangle the viewport must stay inside; the center is constrained so
// the viewport edges never leave that rectangle. Returns the input unchanged
// when no bounds are set.
func clampToBounds(bounds *image.Rectangle, x, y, screenWidth, screenHeight float64) (float64, float64) {
	if bounds == nil {
		return x, y
	}

	// Calculate viewport half-dimensions
	halfW := screenWidth / 2
	halfH := screenHeight / 2

	// Calculate min and max center positions. A degenerate axis (world
	// narrower/shorter than the viewport) collapses to the bounds center so
	// minX <= maxX always holds — otherwise the two clamps below oscillate
	// and the camera jitters at the map edge.
	minX := float64(bounds.Min.X) + halfW
	maxX := float64(bounds.Max.X) - halfW
	if float64(bounds.Dx()) < screenWidth {
		minX = float64(bounds.Min.X) + float64(bounds.Dx())/2
		maxX = minX
	}
	minY := float64(bounds.Min.Y) + halfH
	maxY := float64(bounds.Max.Y) - halfH
	if float64(bounds.Dy()) < screenHeight {
		minY = float64(bounds.Min.Y) + float64(bounds.Dy())/2
		maxY = minY
	}

	if x < minX {
		x = minX
	}
	if x > maxX {
		x = maxX
	}
	if y < minY {
		y = minY
	}
	if y > maxY {
		y = maxY
	}
	return x, y
}

// Bounds returns the current camera movement restrictions.
func (c *Controller) Bounds() *image.Rectangle {
	return c.bounds
}

func (c *Controller) SetCenter(x, y float64) {
	c.centerX = x
	c.centerY = y
	c.lastTargetY = y
	c.initialized = true
	c.Kamera().SetCenter(x, y)
}

// SetCenterClamped sets the camera center after clamping it to the current
// bounds. Without bounds it behaves exactly like SetCenter.
func (c *Controller) SetCenterClamped(x, y float64) {
	x, y = c.ClampCenter(x, y)
	c.SetCenter(x, y)
}

// GetCenter returns the current camera center position.
func (c *Controller) GetCenter() (float64, float64) {
	return c.centerX, c.centerY
}

// GetActualCenter returns the actual smoothed camera center position from kamera.
func (c *Controller) GetActualCenter() (float64, float64) {
	return c.cam.Center()
}

// ScreenToWorldX maps a screen-space X coordinate to world space using the
// camera's actual (smoothed) center. Used by click-to-move scenes to convert
// pointer positions into world targets.
func (c *Controller) ScreenToWorldX(screenX int) int {
	centerX, _ := c.GetActualCenter()
	return int(centerX - c.screenWidth/2 + float64(screenX))
}

// SetPositionTopLeft positions the camera so that (x, y) appears at the top-left corner of the screen.
func (c *Controller) SetPositionTopLeft(x, y float64) {
	centerX := x + c.screenWidth/2
	centerY := y + c.screenHeight/2
	c.centerX = centerX
	c.centerY = centerY
	c.lastTargetY = centerY
	c.initialized = true
	c.Kamera().SetCenter(centerX, centerY)
}

func (c *Controller) SetFollowTarget(b body.Body) {
	c.followTarget = b
	x, y := b.GetPositionMin()
	w, h := b.GetShape().Width(), b.GetShape().Height()
	targetX := float64(x) + float64(w)/2
	targetY := float64(y) + float64(h)/2
	c.lastTargetY = targetY
	c.initialized = true
	c.Kamera().SetCenter(targetX, targetY)
}

// SetVerticalOnlyUpward enables or disables the vertical-only-upward camera constraint.
// When enabled, the camera will not move downward (increasing Y) when following a target.
func (c *Controller) SetVerticalOnlyUpward(v bool) {
	c.VerticalOnlyUpward = v
}

func (c *Controller) Update() {
	var targetX, targetY float64
	if c.isFollowing && c.followTarget != nil {
		x, y := c.followTarget.GetPositionMin()
		// Use center of target for following
		w, h := c.followTarget.GetShape().Width(), c.followTarget.GetShape().Height()
		targetX = float64(x) + float64(w)/2
		targetY = float64(y) + float64(h)/2

		// Apply vertical-only-upward constraint
		if c.VerticalOnlyUpward {
			if c.initialized && targetY > c.lastTargetY {
				targetY = c.lastTargetY // Block downward movement
			} else {
				c.lastTargetY = targetY
			}
			c.initialized = true
		}
	} else {
		targetX = c.centerX
		targetY = c.centerY
	}

	targetX, targetY = c.clampToBounds(targetX, targetY)

	c.cam.LookAt(targetX, targetY)
	// Update stored center to match actual camera position
	c.centerX = targetX
	c.centerY = targetY
}

func (c *Controller) Draw(
	src *ebiten.Image, options *ebiten.DrawImageOptions, dst *ebiten.Image,
) {
	c.cam.Draw(src, options, dst)
}

func (c *Controller) DrawCollisionBox(screen *ebiten.Image, b body.Collidable) {
	isObstructive := b.IsObstructive()
	for _, rect := range b.CollisionPosition() {
		// Draw outer rect
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Scale(float64(rect.Dx()), float64(rect.Dy()))
		opts.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))

		if isObstructive {
			opts.ColorScale.Scale(0.66, 0, 0, 1) // Dark Red
		} else {
			opts.ColorScale.Scale(0, 0.66, 0, 1) // Dark Green
		}
		c.Draw(collisionBoxImage, opts, screen)

		// Draw inner rect
		if rect.Dx() > 2 && rect.Dy() > 2 {
			opts = &ebiten.DrawImageOptions{}
			opts.GeoM.Scale(float64(rect.Dx()-2), float64(rect.Dy()-2))
			opts.GeoM.Translate(float64(rect.Min.X+1), float64(rect.Min.Y+1))

			if isObstructive {
				opts.ColorScale.Scale(1, 0, 0, 1) // Red
			} else {
				opts.ColorScale.Scale(0, 1, 0, 1) // Green
			}
			c.Draw(collisionBoxImage, opts, screen)
		}
	}
}

// DrawHitboxRect renders an orange debug rectangle in world space.
// Used by the Phase Scene to visualize an active melee hitbox under the
// --collision-box flag. Caller is responsible for gating on the flag.
func (c *Controller) DrawHitboxRect(screen *ebiten.Image, rect image.Rectangle) {
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return
	}

	// Draw outer rect (dark orange)
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Scale(float64(rect.Dx()), float64(rect.Dy()))
	opts.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	opts.ColorScale.Scale(0.66, 0.33, 0, 1)
	c.Draw(collisionBoxImage, opts, screen)

	// Draw inner rect (orange), only if rect is large enough
	if rect.Dx() > 2 && rect.Dy() > 2 {
		opts = &ebiten.DrawImageOptions{}
		opts.GeoM.Scale(float64(rect.Dx()-2), float64(rect.Dy()-2))
		opts.GeoM.Translate(float64(rect.Min.X+1), float64(rect.Min.Y+1))
		opts.ColorScale.Scale(1, 0.5, 0, 1)
		c.Draw(collisionBoxImage, opts, screen)
	}
}

// Useful for debugging
func (c *Controller) Kamera() *kamera.Camera {
	return c.cam
}

// DisableSmoothing sets the camera to use no smoothing (instant movement).
// Useful for tests.
func (c *Controller) DisableSmoothing() {
	c.cam.SmoothType = kamera.None
}

func (c *Controller) Position() image.Rectangle {
	// return c.target.Position()
	return c.followTarget.Position()
}

func (c *Controller) Target() body.Body {
	// return c.target
	return c.followTarget
}

func (c *Controller) Width() float64 {
	return c.screenWidth
}

func (c *Controller) Height() float64 {
	return c.screenHeight
}

func (c *Controller) AddTrauma(amount float64) {
	c.cam.AddTrauma(amount)
}
