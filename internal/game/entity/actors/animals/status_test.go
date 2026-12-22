package animals

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func newStatusBody(x, y, w, h int) *bodyphysics.CollidableBody {
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetPosition(x, y)
	return b
}

var _ body.Collidable = (*bodyphysics.CollidableBody)(nil)

func TestStatusOverlayVisibilityLifecycle(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128}
	animalBody := newStatusBody(100, 200, 32, 32)
	near := newStatusBody(110, 200, 16, 16)
	far := newStatusBody(600, 600, 16, 16)
	animal := NewAnimal(Config{ID: "dog_1", Location: "forest", Behaviour: BehaviourDocile, Rule: NewAutomaticRule()})
	overlay := NewStatusOverlay(cfg, 2)

	cancel := overlay.Track(animal, animalBody)
	if cancel == nil {
		t.Fatal("Track returned nil cancel")
	}
	overlay.Track(animal, animalBody) // duplicate ignored
	overlay.Update(near)
	labels := overlay.Labels()
	if len(labels) != 1 {
		t.Fatalf("labels near = %d; want 1", len(labels))
	}
	if labels[0].AnimalID != "dog_1" || labels[0].Text != "Docile" ||
		labels[0].WorldX != 116 || labels[0].WorldY != 200 {
		t.Errorf("label = %+v; want dog_1 Docile at (116,200)", labels[0])
	}

	// Leaving range clears the label once no hold is active.
	overlay.Update(far)
	if got := len(overlay.Labels()); got != 0 {
		t.Errorf("labels far = %d; want 0", got)
	}

	// Approach shows the label even when behaviour is unchanged.
	overlay.Update(near)
	if got := len(overlay.Labels()); got != 1 {
		t.Errorf("labels on unchanged approach = %d; want 1", got)
	}

	// Status change while far holds the label visible for the configured frames.
	overlay.Update(far)
	if got := len(overlay.Labels()); got != 0 {
		t.Fatalf("labels far before change = %d; want 0", got)
	}
	if !animal.SetBehaviour(BehaviourSkittish) {
		t.Fatal("SetBehaviour(skittish) = false")
	}
	overlay.Update(far)
	labels = overlay.Labels()
	if len(labels) != 1 || labels[0].Text != "Skittish" {
		t.Fatalf("labels after status change = %+v; want one Skittish", labels)
	}
	overlay.Update(far)
	if got := len(overlay.Labels()); got != 1 {
		t.Errorf("labels on second held frame = %d; want 1", got)
	}
	overlay.Update(far)
	if got := len(overlay.Labels()); got != 0 {
		t.Errorf("labels after hold expiry = %d; want 0", got)
	}

	// Capture updates the label text while in range.
	overlay.Update(near)
	if !animal.Capture() {
		t.Fatal("Capture() = false")
	}
	overlay.Update(near)
	labels = overlay.Labels()
	if len(labels) != 1 || labels[0].Text != "Captured (Skittish)" {
		t.Errorf("labels after capture = %+v; want Captured (Skittish)", labels)
	}
	cancel()
	overlay.Update(near)
	if got := len(overlay.Labels()); got != 0 {
		t.Errorf("labels after untrack = %d; want 0", got)
	}
}

func TestStatusOverlayAlwaysVisibleShowsOutOfRange(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128}
	animalBody := newStatusBody(100, 200, 32, 32)
	far := newStatusBody(600, 600, 16, 16)
	animal := NewAnimal(Config{ID: "dog_1", Location: "forest", Behaviour: BehaviourDocile, Rule: NewAutomaticRule()})
	overlay := NewStatusOverlay(cfg, 2)
	overlay.SetAlwaysVisible(true)
	overlay.Track(animal, animalBody)
	overlay.Update(far)
	labels := overlay.Labels()
	if len(labels) != 1 || labels[0].Text != "Docile" {
		t.Fatalf("always visible labels far = %+v; want one Docile", labels)
	}
}

func TestStatusOverlayNilSafetyAndDefaults(t *testing.T) {
	var nilOverlay *StatusOverlay
	nilOverlay.Update(nil)
	if got := nilOverlay.Labels(); len(got) != 0 {
		t.Errorf("nil overlay labels = %d; want 0", len(got))
	}
	if cancel := nilOverlay.Track(nil, nil); cancel != nil {
		// cancel can be non-nil no-op or nil; calling it must be safe.
		cancel()
	}

	overlay := NewStatusOverlay(isometrickit.IsoConfig{}, 0)
	if overlay.holdFrames != DefaultStatusHoldFrames {
		t.Errorf("default holdFrames = %d; want %d", overlay.holdFrames, DefaultStatusHoldFrames)
	}
	overlay.Update(nil)
	cancel := overlay.Track(nil, nil)
	if cancel != nil {
		cancel()
	}
	if got := overlay.Labels(); len(got) != 0 {
		t.Errorf("labels with nil animal = %d; want 0", len(got))
	}
}
