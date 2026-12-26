package gameitems

import (
	"fmt"
	"image"
	"math"
	"math/rand"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
)

const (
	// WoodCollectibleSpritePath is the sprite definition of a dropped wood log.
	WoodCollectibleSpritePath = "assets/entities/items/wood.json"

	// StoneCollectibleSpritePath is the sprite definition of a dropped stone.
	StoneCollectibleSpritePath = "assets/entities/items/stone.json"

	// CollectibleMoveThreshold is how far the player must move from the drop
	// position before an overlapping pickup can be collected. It stops a pickup
	// that lands at the player's feet from being collected without a step.
	CollectibleMoveThreshold = 16.0

	collectibleSize = 24

	// CollectibleDropAltitude is the starting height of a dropped pickup, in
	// world pixels, before it falls and bounces to the ground.
	CollectibleDropAltitude = 64

	// CollectibleBounceFrames is how many frames the drop bounce lasts.
	CollectibleBounceFrames = 32

	collectibleDropScatterRadius = 56.0
)

// CollectibleKind identifies the material a pickup grants.
type CollectibleKind int

const (
	// CollectibleWood grants wood to the shared materials counter.
	CollectibleWood CollectibleKind = iota
	// CollectibleStone grants stone to the shared materials counter.
	CollectibleStone
)

// CollectibleItem is a material pickup dropped by a broken tree or rock. The
// player collects it by walking over it. If the pickup lands on the player,
// the player must still move a small distance before it can be collected.
type CollectibleItem struct {
	items.BaseItem

	kind      CollectibleKind
	amount    int
	materials *Materials
	ground    image.Rectangle
	startX    float64
	startY    float64
	hasStart  bool
	age       int
}

// NewWoodCollectible builds a wood pickup at (x, y) in world pixels.
func NewWoodCollectible(
	ctx *app.AppContext,
	x, y int,
	id string,
	materials *Materials,
) (*CollectibleItem, error) {
	return newCollectible(ctx, x, y, id, CollectibleWood, TreeWoodPerLog, WoodCollectibleSpritePath, materials)
}

// NewStoneCollectible builds a stone pickup at (x, y) in world pixels.
func NewStoneCollectible(
	ctx *app.AppContext,
	x, y int,
	id string,
	materials *Materials,
) (*CollectibleItem, error) {
	return newCollectible(ctx, x, y, id, CollectibleStone, RockStoneReward, StoneCollectibleSpritePath, materials)
}

func newCollectible(
	ctx *app.AppContext,
	x, y int,
	id string,
	kind CollectibleKind,
	amount int,
	spritePath string,
	materials *Materials,
) (*CollectibleItem, error) {
	if materials == nil {
		materials = NewMaterials()
	}
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[items.StatData](ctx.Assets, spritePath)
	if err != nil {
		return nil, err
	}

	base, err := CreateAnimatedItem(ctx.Assets, id, spriteData, nil)
	if err != nil {
		return nil, err
	}

	drop := &CollectibleItem{
		BaseItem:  *base,
		kind:      kind,
		amount:    amount,
		materials: materials,
	}
	drop.SetPosition(x, y)
	drop.ground = drop.Position()
	drop.SetAltitude(CollectibleDropAltitude)
	drop.SetAppContext(ctx)
	drop.SetOwner(drop)
	// A pickup never blocks the player; the player walks over it.
	drop.SetIsObstructive(false)

	if err = SetItemBodies(drop, spriteData, nil); err != nil {
		return nil, fmt.Errorf("SetItemBodies: %w", err)
	}
	if err = SetItemStats(drop, statData); err != nil {
		return nil, fmt.Errorf("SetItemStats: %w", err)
	}
	drop.RefreshCollisions()

	return drop, nil
}

// SetPlayerStart records the player's position at drop time. A pickup that
// spawns inside the player's footprint stays uncollected until the player
// moves at least CollectibleMoveThreshold world pixels from that position.
func (c *CollectibleItem) SetPlayerStart(player body.Collidable) {
	if c == nil || player == nil {
		return
	}
	c.startX, c.startY = rectCenter(player.Position())
	c.hasStart = true
}

// Kind returns the material type this pickup grants.
func (c *CollectibleItem) Kind() CollectibleKind {
	if c == nil {
		return CollectibleWood
	}
	return c.kind
}

// Amount returns how much material this pickup grants.
func (c *CollectibleItem) Amount() int {
	if c == nil {
		return 0
	}
	return c.amount
}

// Materials returns the counter this pickup grants to.
func (c *CollectibleItem) Materials() *Materials {
	if c == nil {
		return nil
	}
	return c.materials
}

// Update tries to collect the pickup, then advances the drop bounce and the
// base item.
func (c *CollectibleItem) Update(space body.BodiesSpace) error {
	if c == nil {
		return nil
	}
	c.tryCollect()
	c.advanceBounce()
	return c.BaseItem.Update(space)
}

// Age returns how many update frames the pickup has lived.
func (c *CollectibleItem) Age() int {
	if c == nil {
		return 0
	}
	return c.age
}

func (c *CollectibleItem) advanceBounce() {
	if c.age >= CollectibleBounceFrames {
		return
	}
	c.age++
	c.SetAltitude(collectibleBounceAltitude(c.age))
}

// collectibleBounceAltitude returns the pickup height for one frame of the
// drop animation: a fall followed by two smaller bounces.
func collectibleBounceAltitude(age int) int {
	const (
		fallFrames = 12
		hopOneEnd  = 24
		hopOnePeak = 16.0
		hopTwoPeak = 6.0
	)
	switch {
	case age < fallFrames:
		return CollectibleDropAltitude * (fallFrames - age) / fallFrames
	case age < hopOneEnd:
		return bounceHop(age-fallFrames, hopOneEnd-fallFrames, hopOnePeak)
	case age < CollectibleBounceFrames:
		return bounceHop(age-hopOneEnd, CollectibleBounceFrames-hopOneEnd, hopTwoPeak)
	default:
		return 0
	}
}

func bounceHop(frame, duration int, peak float64) int {
	if duration <= 0 {
		return 0
	}
	u := float64(frame) / float64(duration)
	return int(math.Round(peak * 4 * u * (1 - u)))
}

func (c *CollectibleItem) tryCollect() {
	if c.IsRemoved() {
		return
	}
	ctx := c.TypedAppContext()
	if ctx == nil || ctx.ActorManager == nil {
		return
	}
	player, ok := ctx.ActorManager.GetPlayer()
	if !ok || player == nil {
		return
	}
	if !c.ground.Overlaps(player.Position()) {
		return
	}
	if c.hasStart {
		px, py := rectCenter(player.Position())
		if math.Hypot(px-c.startX, py-c.startY) < CollectibleMoveThreshold {
			return
		}
	}
	c.collect()
}

func (c *CollectibleItem) collect() {
	if c.materials != nil {
		switch c.kind {
		case CollectibleWood:
			c.materials.AddWood(c.amount)
		case CollectibleStone:
			c.materials.AddStone(c.amount)
		}
	}
	c.SetRemoved(true)
}

func rectCenter(r image.Rectangle) (float64, float64) {
	return float64(r.Min.X) + float64(r.Dx())/2, float64(r.Min.Y) + float64(r.Dy())/2
}

// ResourceDropCount returns how many collectibles a resource node drops: 1 or
// 2. The count is derived from seed, so a node always drops the same amount.
func ResourceDropCount(seed int64) int {
	rng := rand.New(rand.NewSource(seed))
	return 1 + rng.Intn(2)
}

// ResourceDropPositions returns count pickup top-left positions scattered
// around the node's foot anchor.
func ResourceDropPositions(node body.Collidable, count int, seed int64) []image.Point {
	if node == nil || count <= 0 {
		return nil
	}
	r := node.Position()
	footX := float64(r.Min.X) + float64(r.Dx())/2
	footY := float64(r.Max.Y)
	rng := rand.New(rand.NewSource(seed))
	baseAngle := rng.Float64() * 2 * math.Pi
	positions := make([]image.Point, 0, count)
	for i := 0; i < count; i++ {
		angle := baseAngle + float64(i)*math.Pi
		cx := footX + math.Cos(angle)*collectibleDropScatterRadius
		cy := footY + math.Sin(angle)*collectibleDropScatterRadius*0.5
		positions = append(positions, image.Pt(
			int(math.Round(cx))-collectibleSize/2,
			int(math.Round(cy))-collectibleSize,
		))
	}
	return positions
}

// ResourceDropSeed returns the deterministic seed for one resource node,
// derived from its ID and initial position.
func ResourceDropSeed(node body.Collidable) int64 {
	if node == nil {
		return 0
	}
	r := node.Position()
	var h int64 = 1469598103934665603
	for i := 0; i < len(node.ID()); i++ {
		h ^= int64(node.ID()[i])
		h *= 1099511628211
	}
	return h + int64(r.Min.X)*1571 + int64(r.Min.Y)
}
