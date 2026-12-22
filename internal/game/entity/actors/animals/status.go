package animals

import (
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// VisibleStatus is the world-anchored status label HUD input for one animal.
type VisibleStatus struct {
	AnimalID string
	Text     string
	WorldX   int
	WorldY   int
}

type statusEntry struct {
	animal  *Animal
	body    body.Collidable
	hold    int
	visible bool
	cancel  func()
}

// StatusOverlay tracks animals, shows their status labels on approach or
// status-change hold, and clears them out of range. It uses frame counts rather
// than wall-clock time.
type StatusOverlay struct {
	margin        int
	holdFrames    int
	alwaysVisible bool
	entries       []*statusEntry
}

// NewStatusOverlay builds a status overlay. Non-positive holdFrames uses
// DefaultStatusHoldFrames.
func NewStatusOverlay(cfg isometrickit.IsoConfig, holdFrames int) *StatusOverlay {
	if holdFrames <= 0 {
		holdFrames = DefaultStatusHoldFrames
	}
	return &StatusOverlay{
		margin:     ApproachMargin(cfg),
		holdFrames: holdFrames,
	}
}

// SetAlwaysVisible makes every tracked animal label visible regardless of
// player range. Scenes use it together with their own on-screen check so labels
// appear as soon as the animal is in the camera view.
func (o *StatusOverlay) SetAlwaysVisible(enabled bool) {
	if o == nil {
		return
	}
	o.alwaysVisible = enabled
}

// Track adds an animal and its world body to the overlay. Duplicate IDs are
// ignored. The returned cancel function unsubscribes and removes the entry.
func (o *StatusOverlay) Track(animal *Animal, animalBody body.Collidable) func() {
	if o == nil || animal == nil {
		return nil
	}
	for _, existing := range o.entries {
		if existing != nil && existing.animal != nil && existing.animal.ID() == animal.ID() {
			return func() {}
		}
	}
	entry := &statusEntry{
		animal: animal,
		body:   animalBody,
	}
	entry.cancel = animal.OnStatusChange(func(StatusEvent) {
		entry.hold = o.holdFrames
	})
	o.entries = append(o.entries, entry)
	return func() {
		o.remove(entry)
	}
}

func (o *StatusOverlay) remove(target *statusEntry) {
	if o == nil || target == nil {
		return
	}
	if target.cancel != nil {
		target.cancel()
		target.cancel = nil
	}
	for idx, entry := range o.entries {
		if entry == target {
			o.entries = append(o.entries[:idx], o.entries[idx+1:]...)
			return
		}
	}
}

// Update refreshes visibility for the current player position and advances
// status-change hold expiry by one frame.
func (o *StatusOverlay) Update(player body.Collidable) {
	if o == nil {
		return
	}
	for _, entry := range o.entries {
		if entry == nil || entry.animal == nil {
			continue
		}
		if o.alwaysVisible {
			entry.visible = true
			continue
		}
		inRange := bodiesInRange(entry.body, player, o.margin)
		entry.visible = inRange || entry.hold > 0
		if entry.hold > 0 {
			entry.hold--
		}
	}
}

// Labels returns the currently visible status labels in tracking order.
func (o *StatusOverlay) Labels() []VisibleStatus {
	if o == nil {
		return nil
	}
	labels := make([]VisibleStatus, 0, len(o.entries))
	for _, entry := range o.entries {
		if entry == nil || entry.animal == nil || !entry.visible {
			continue
		}
		anchorX, anchorY := 0, 0
		rects := collisionRectsOrPosition(entry.body)
		if len(rects) > 0 {
			rect := rects[0]
			anchorX = rect.Min.X + rect.Dx()/2
			anchorY = rect.Min.Y
		}
		labels = append(labels, VisibleStatus{
			AnimalID: entry.animal.ID(),
			Text:     entry.animal.StatusLabel(),
			WorldX:   anchorX,
			WorldY:   anchorY,
		})
	}
	return labels
}
