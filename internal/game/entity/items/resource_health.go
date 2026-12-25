package gameitems

// ResourceHealthVisibleFrames is how long a resource health bar stays visible
// after a hit, in frames at 60 TPS (about 3 seconds).
const ResourceHealthVisibleFrames = 180

// ResourceHealthProvider is implemented by harvest nodes that show a short
// health bar after each hit. ratio is in [0, 1] and visible is false when the
// bar must be hidden.
type ResourceHealthProvider interface {
	ResourceHealth() (ratio float64, visible bool)
}

// ResourceHealth reports the tree's remaining health and whether its bar is
// visible. The bar appears on a hit and hides after ResourceHealthVisibleFrames
// frames without another hit, or when the tree is felled.
func (t *TreeItem) ResourceHealth() (float64, bool) {
	if t == nil || t.IsRemoved() || t.State() == Felled || t.healthShowFrames <= 0 {
		return 0, false
	}
	remaining := TreeChopsNeeded - t.chops
	if remaining < 0 {
		remaining = 0
	}
	return float64(remaining) / float64(TreeChopsNeeded), true
}

// ResourceHealth reports the rock's remaining health and whether its bar is
// visible. The bar appears on a hit and hides after ResourceHealthVisibleFrames
// frames without another hit, or when the rock is broken.
func (r *RockItem) ResourceHealth() (float64, bool) {
	if r == nil || r.IsRemoved() || r.State() == RockBroken || r.healthShowFrames <= 0 {
		return 0, false
	}
	remaining := RockHitsNeeded - r.hits
	if remaining < 0 {
		remaining = 0
	}
	return float64(remaining) / float64(RockHitsNeeded), true
}
