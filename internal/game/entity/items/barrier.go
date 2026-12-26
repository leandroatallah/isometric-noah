package gameitems

import (
	"fmt"
	"image"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

const (
	// BarrierType is the Tiled item_type of a breakable barrier.
	BarrierType items.ItemType = "barrier"
	// BarrierSpritePath is the barrier sprite definition. Its collision
	// rectangle covers exactly one world tile.
	BarrierSpritePath = "assets/entities/items/barrier.json"

	// barrierImageShiftX centers the sprite on the tile diamond. The scene
	// anchors images on the body's bottom-center, which projects a quarter of a
	// tile left of the diamond's bottom corner.
	barrierImageShiftX = 16
)

// BarrierSpec is one authored barrier.
type BarrierSpec struct {
	ID   string
	Role animals.Role
}

// ParseBarriers reads the barrier objects from the Items layer, keyed by
// body_id. A barrier needs a unique body_id, because the session remembers
// broken barriers by it, and required_role = "barrier_breaker".
func ParseBarriers(positions []*tilemap.ItemPosition) (map[string]BarrierSpec, error) {
	specs := make(map[string]BarrierSpec)
	for _, p := range positions {
		if p == nil || items.ItemType(p.ItemType) != BarrierType {
			continue
		}
		if p.BodyID == "" {
			return nil, fmt.Errorf("barrier at (%d,%d): missing body_id", p.X, p.Y)
		}
		if p.Width != 0 || p.Height != 0 {
			return nil, fmt.Errorf("barrier %q: must be a point object", p.BodyID)
		}
		role := animals.Role(p.RequiredRole)
		if role != animals.RoleBarrierBreaker {
			return nil, fmt.Errorf("barrier %q: invalid required_role %q", p.BodyID, p.RequiredRole)
		}
		if _, exists := specs[p.BodyID]; exists {
			return nil, fmt.Errorf("barrier %q: duplicate body_id", p.BodyID)
		}
		specs[p.BodyID] = BarrierSpec{ID: p.BodyID, Role: role}
	}
	return specs, nil
}

// BarrierStore is the session memory of broken barriers.
type BarrierStore interface {
	BarrierBroken(id string) bool
	MarkBarrierBroken(id string) bool
}

// BarrierItem blocks the path until a companion with the required role helps
// Noah break it.
type BarrierItem struct {
	items.BaseItem

	spec    BarrierSpec
	store   BarrierStore
	hasRole func(animals.Role) bool
}

// NewBarrierItem builds a barrier whose tile starts at (x, y). A barrier the
// store already reports as broken is created removed, so it never blocks.
func NewBarrierItem(
	ctx *app.AppContext,
	x, y int,
	spec BarrierSpec,
	store BarrierStore,
	hasRole func(animals.Role) bool,
) (*BarrierItem, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[items.StatData](ctx.Assets, BarrierSpritePath)
	if err != nil {
		return nil, err
	}
	base, err := CreateAnimatedItem(ctx.Assets, spec.ID, spriteData, nil)
	if err != nil {
		return nil, err
	}
	barrier := &BarrierItem{BaseItem: *base, spec: spec, store: store, hasRole: hasRole}
	barrier.SetPosition(x, y)
	barrier.SetAppContext(ctx)
	barrier.SetOwner(barrier)
	barrier.SetIsObstructive(true)
	if err = SetItemBodies(barrier, spriteData, nil); err != nil {
		return nil, err
	}
	if err = SetItemStats(barrier, statData); err != nil {
		return nil, err
	}
	barrier.RefreshCollisions()
	if store != nil && store.BarrierBroken(spec.ID) {
		barrier.remove()
	}
	return barrier, nil
}

// NewBarrierFactory returns the Items layer factory for the parsed barriers.
func NewBarrierFactory(
	ctx *app.AppContext,
	specs map[string]BarrierSpec,
	store BarrierStore,
	hasRole func(animals.Role) bool,
) func(x, y int, id string) items.Item {
	return func(x, y int, id string) items.Item {
		return itemFactoryOrFatal(NewBarrierItem(ctx, x, y, specs[id], store, hasRole))
	}
}

// CanInteract reports whether the player is in range with a companion that can
// break the barrier. It gates both the prompt and the break.
func (b *BarrierItem) CanInteract(player body.Collidable) bool {
	if b == nil || b.IsRemoved() || b.hasRole == nil || !b.hasRole(b.spec.Role) {
		return false
	}
	return inInteractRange(b, player)
}

// Interact breaks the barrier and records it in the store.
func (b *BarrierItem) Interact(player body.Collidable) {
	if !b.CanInteract(player) {
		return
	}
	if b.store != nil {
		b.store.MarkBarrierBroken(b.spec.ID)
	}
	b.remove()
}

// InteractionPrompt returns the barrier prompt.
func (b *BarrierItem) InteractionPrompt() string {
	return "Clear brambles"
}

// InteractionOutlineRect makes the highlight trace the barrier's tile.
func (b *BarrierItem) InteractionOutlineRect() image.Rectangle {
	x, y := b.GetPositionMin()
	shape := b.GetShape()
	return image.Rect(x, y, x+shape.Width(), y+shape.Height())
}

// UpdateImageOptions places the one-tile sprite over the barrier's footprint.
func (b *BarrierItem) UpdateImageOptions() {
	opts := b.ImageOptions()
	opts.GeoM.Reset()
	img := b.Image()
	if img == nil {
		return
	}
	x, y := b.GetPositionMin()
	shape := b.GetShape()
	opts.GeoM.Translate(
		float64(x+shape.Width()/2-img.Bounds().Dx()/2+barrierImageShiftX),
		float64(y+shape.Height()-img.Bounds().Dy()),
	)
}

func (b *BarrierItem) remove() {
	b.SetIsObstructive(false)
	b.SetRemoved(true)
}
