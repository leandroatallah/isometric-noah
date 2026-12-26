package isometricphasescene

import (
	"image"
	"image/color"
	"math"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	"github.com/boilerplate/ebiten-template/internal/engine/utils/fp16"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const interactionOutlineWidth = 1

// Interactable is an entity that responds to the scene's interact key when it
// is close enough to the player. The scene checks the key edge once per press
// and routes the action to the nearest eligible interactable, so a single press
// can never trigger two overlapping nodes or repeat while the key is held.
type Interactable interface {
	body.Collidable
	CanInteract(player body.Collidable) bool
	Interact(player body.Collidable)
}

// InteractionPriority is an optional interface for interactables that must be
// chosen before another eligible target regardless of distance. Lower values
// win; interactables without it use 0, so an NPC returning a positive value
// defers to exits, harvest nodes, and other default interactables.
type InteractionPriority interface {
	InteractionPriority() int
}

// OutlineRect is an optional interface for interactables whose highlight
// should trace a world-space rectangle instead of the default tile diamond
// drawn under the body's foot anchor.
type OutlineRect interface {
	InteractionOutlineRect() image.Rectangle
}

// InteractTarget returns the eligible interactable the player can currently
// act on, or nil. Game UI uses it to show the action prompt while the scene
// draws the highlight outline around the same target.
func (s *IsoPhaseScene) InteractTarget() Interactable {
	if s == nil || s.deathActive || !s.hasPlayer || s.player == nil || s.space == nil {
		return nil
	}
	if s.dialogueSpeaking() {
		return nil
	}
	if s.interactTarget != nil && !s.interactTarget.CanInteract(s.player) {
		return nil
	}
	return s.interactTarget
}

// handleInteraction refreshes the current target, edge-detects a fresh interact
// press, and invokes the target. It is a no-op while there is no live player.
func (s *IsoPhaseScene) handleInteraction() {
	cmds := input.CommandsReader()
	pressed := cmds.Interact && !s.interactHeld
	s.interactHeld = cmds.Interact

	if !s.hasPlayer || s.player == nil || s.space == nil || s.deathActive {
		s.interactTarget = nil
		return
	}

	s.interactTarget = s.nearestInteractable()
	if !pressed || s.interactTarget == nil {
		return
	}

	target := s.interactTarget
	if speaker, ok := target.(dialogueFreezable); ok {
		s.dialogueSpeaker = speaker
	}
	target.Interact(s.player)
	if !target.CanInteract(s.player) {
		s.interactTarget = s.nearestInteractable()
	}
}

// nearestInteractable returns the eligible interactable with the lowest
// interaction priority, then closest to the player, measured between
// collision-rectangle centers. Ties keep the first body in the space's
// deterministic order.
func (s *IsoPhaseScene) nearestInteractable() Interactable {
	px, py := playerCenter(s.player)
	bestDist := math.MaxFloat64
	bestPriority := math.MaxInt
	var best Interactable

	for _, b := range s.space.Bodies() {
		it, ok := b.(Interactable)
		if !ok || !it.CanInteract(s.player) {
			continue
		}
		priority := 0
		if p, hasPriority := it.(InteractionPriority); hasPriority {
			priority = p.InteractionPriority()
		}
		if priority > bestPriority {
			continue
		}
		ix, iy := bodyCenter(it)
		dx, dy := ix-px, iy-py
		dist := dx*dx + dy*dy
		if priority < bestPriority || dist < bestDist {
			bestPriority = priority
			bestDist = dist
			best = it
		}
	}
	return best
}

// drawInteractionOutline draws a thin yellow diamond around the single
// isometric tile below the current target's foot anchor. The scene adds it to
// the depth-sorted draw list at the target's foot key, tie-breaking before
// bodies so the target sprite renders above the outline while overhead tiles
// in front of the target cover it.
func (s *IsoPhaseScene) drawInteractionOutline(screen *ebiten.Image) {
	target := s.interactTarget
	if target == nil || screen == nil {
		return
	}
	cam := s.Camera()
	if cam == nil {
		return
	}

	k := cam.Kamera()
	yellow := color.RGBA{R: 255, G: 235, B: 110, A: 255}
	var corners [4][2]float64
	if rect, ok := target.(OutlineRect); ok {
		corners = s.worldRectDiamondCorners(rect.InteractionOutlineRect())
	} else {
		corners = s.tileDiamondCorners(target)
	}
	for i := range corners {
		next := (i + 1) % len(corners)
		x0, y0 := k.ApplyCameraTransformToPoint(corners[i][0], corners[i][1])
		x1, y1 := k.ApplyCameraTransformToPoint(corners[next][0], corners[next][1])
		vector.StrokeLine(
			screen,
			float32(x0), float32(y0),
			float32(x1), float32(y1),
			interactionOutlineWidth, yellow, false,
		)
	}
}

// tileDiamondCorners returns the four screen-space corners of one isometric
// tile centered on the body's ground foot anchor. The tile dimensions come
// from IsoConfig so the outline scales with the map's projection.
func (s *IsoPhaseScene) tileDiamondCorners(b body.Collidable) [4][2]float64 {
	x16, y16 := b.GetPosition16()
	unit := float64(fp16.To16(1))
	shape := b.GetShape()
	gx, gy := float64(x16)/unit, float64(y16)/unit
	footX := gx + float64(shape.Width())/2
	footY := gy + float64(shape.Height())

	cx, cy := s.cfg.WorldToScreenF(footX, footY, 0)
	halfW := float64(s.cfg.TileW) * s.cfg.ScaleOr1() / 2
	halfH := float64(s.cfg.TileH) * s.cfg.ScaleOr1() / 2
	return [4][2]float64{
		{cx, cy - halfH},
		{cx + halfW, cy},
		{cx, cy + halfH},
		{cx - halfW, cy},
	}
}

// worldRectDiamondCorners projects a world-space rectangle into its four
// screen-space diamond corners, in top, right, bottom, left order.
func (s *IsoPhaseScene) worldRectDiamondCorners(r image.Rectangle) [4][2]float64 {
	points := [4][2]float64{
		{float64(r.Min.X), float64(r.Min.Y)},
		{float64(r.Max.X), float64(r.Min.Y)},
		{float64(r.Max.X), float64(r.Max.Y)},
		{float64(r.Min.X), float64(r.Max.Y)},
	}
	var corners [4][2]float64
	for i, p := range points {
		corners[i][0], corners[i][1] = s.cfg.WorldToScreenF(p[0], p[1], 0)
	}
	return corners
}

func playerCenter(player body.Collidable) (float64, float64) {
	return bodyCenter(player)
}

func bodyCenter(b body.Collidable) (float64, float64) {
	rects := b.CollisionPosition()
	if len(rects) == 0 {
		rects = []image.Rectangle{b.Position()}
	}
	minX, minY := rects[0].Min.X, rects[0].Min.Y
	maxX, maxY := rects[0].Max.X, rects[0].Max.Y
	for _, r := range rects[1:] {
		if r.Min.X < minX {
			minX = r.Min.X
		}
		if r.Min.Y < minY {
			minY = r.Min.Y
		}
		if r.Max.X > maxX {
			maxX = r.Max.X
		}
		if r.Max.Y > maxY {
			maxY = r.Max.Y
		}
	}
	return float64(minX+maxX) / 2, float64(minY+maxY) / 2
}
