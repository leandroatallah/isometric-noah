package gameitems

import (
	"fmt"
	"image"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
)

const (
	// TreeSpritePath is the low-poly tree sprite definition.
	TreeSpritePath = "assets/entities/items/tree.json"

	// TreeChopsNeeded is how many chops fell one tree.
	TreeChopsNeeded = 3

	// TreeChopCooldownFrames is the pause between two chops, in frames. It paces
	// repeated interact presses so chopping a tree takes three deliberate hits.
	TreeChopCooldownFrames = 20

	// TreeWoodPerLog is the wood one felled tree gives.
	TreeWoodPerLog = 1

	// TreeAreaSpacingFactor sets the tree grid step as a multiple of the tree
	// body size, leaving a gap to walk between trunks.
	TreeAreaSpacingFactor = 2

	// treeChopSound plays on every chop.
	treeChopSound = "assets/audio/Hit_Enemy_02.ogg"
)

// State enum: part of the game API, so resource checks can read it.
//
//nolint:gochecknoglobals
var (
	Chopping items.ItemStateEnum
	Felled   items.ItemStateEnum
)

func init() {
	Chopping = items.RegisterState("chopping", func(b items.BaseState) items.ItemState {
		return &ChoppingState{BaseState: b}
	})
	Felled = items.RegisterState("felled", func(b items.BaseState) items.ItemState {
		return &FelledState{BaseState: b}
	})
}

// TreeItem is a harvestable low-poly tree. It is an item, not an NPC: it reads
// no input, never moves, and leaves the space when felled, so a map can hold
// many of them without an actor state machine each.
//
// The player chops by pressing the interact key near the trunk. Each chop shakes
// the tree; the last chop fells it, grants wood to the shared Materials counter,
// and removes the tree once the fall animation ends.
type TreeItem struct {
	items.BaseItem

	keepOut          image.Rectangle
	materials        *Materials
	chops            int
	cooldown         int
	healthShowFrames int
	drops            []*CollectibleItem
	pendingDrops     []*CollectibleItem
}

// NewTreeItem builds a tree from a Tiled Items layer spawn point. materials may
// be nil; the tree then gets a private counter, which is only useful in tests.
func NewTreeItem(
	ctx *app.AppContext,
	x, y int,
	id string,
	materials *Materials,
) (*TreeItem, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[items.StatData](ctx.Assets, TreeSpritePath)
	if err != nil {
		return nil, err
	}

	states := map[string]animation.SpriteState{
		"chop": Chopping,
		"fall": Felled,
	}

	base, err := CreateAnimatedItem(ctx.Assets, id, spriteData, states)
	if err != nil {
		return nil, err
	}

	tree := &TreeItem{
		BaseItem:  *base,
		materials: materials,
	}
	if tree.materials == nil {
		tree.materials = NewMaterials()
	}

	tree.SetPosition(x, y)
	tree.SetAppContext(ctx)
	tree.SetOwner(tree)
	// A tree blocks the path until it is felled.
	tree.SetIsObstructive(true)

	if err = SetItemBodies(tree, spriteData, states); err != nil {
		return nil, fmt.Errorf("SetItemBodies: %w", err)
	}
	if err = SetItemStats(tree, statData); err != nil {
		return nil, fmt.Errorf("SetItemStats: %w", err)
	}

	tree.RefreshCollisions()

	return tree, nil
}

// Update ticks the chop cooldown, ends the shake once the chop animation
// finishes, and removes the tree when the fall ends.
func (t *TreeItem) Update(space body.BodiesSpace) error {
	if t.cooldown > 0 {
		t.cooldown--
	}
	if t.healthShowFrames > 0 {
		t.healthShowFrames--
	}
	if len(t.pendingDrops) > 0 && space != nil {
		for _, drop := range t.pendingDrops {
			space.AddBody(drop)
		}
		t.pendingDrops = nil
	}

	switch t.State() {
	case Chopping:
		if t.IsAnimationFinished() {
			t.setState(items.Idle)
		}
	case Felled:
		if t.IsAnimationFinished() {
			t.SetRemoved(true)
		}
	}

	return t.BaseItem.Update(space)
}

// CanInteract reports whether the player is close enough to chop the tree.
func (t *TreeItem) CanInteract(player body.Collidable) bool {
	if t.IsRemoved() || t.State() == Felled {
		return false
	}
	return inInteractRange(t, player)
}

// Interact lands one chop when the player is in range and the cooldown is
// over. A tree stays choppable when the Ark already has enough wood so the
// player can clear it out of the way; the materials cap then grants no wood.
func (t *TreeItem) Interact(player body.Collidable) {
	if !t.CanInteract(player) || t.cooldown > 0 {
		return
	}
	t.chop(player)
}

// InteractionPrompt returns the action label shown while the tree is in range.
func (t *TreeItem) InteractionPrompt() string {
	return "Chop tree"
}

// SetAnimalKeepOut sets the animal-only no-enter rectangle for this tree.
// Tree patches use their full area so animals do not walk between trunks.
func (t *TreeItem) SetAnimalKeepOut(rect image.Rectangle) {
	if t == nil {
		return
	}
	t.keepOut = rect
}

// AnimalKeepOutRect returns the animal-only no-enter zone for this tree.
// Felled or removed trees no longer define a zone; standalone trees return
// false and rely on their obstructive trunk collision instead.
func (t *TreeItem) AnimalKeepOutRect() (image.Rectangle, bool) {
	if t == nil || t.IsRemoved() || t.State() == Felled || t.keepOut.Empty() {
		return image.Rectangle{}, false
	}
	return t.keepOut, true
}

// Chops returns how many chops the tree has taken.
func (t *TreeItem) Chops() int {
	return t.chops
}

// Materials returns the counter this tree grants wood to.
func (t *TreeItem) Materials() *Materials {
	return t.materials
}

// Drops returns the collectibles this tree dropped when it was felled.
func (t *TreeItem) Drops() []*CollectibleItem {
	return append([]*CollectibleItem(nil), t.drops...)
}

// chop lands one hit: it starts the shake and fells the tree on the last hit.
func (t *TreeItem) chop(player body.Collidable) {
	t.chops++
	t.cooldown = TreeChopCooldownFrames
	t.healthShowFrames = ResourceHealthVisibleFrames
	t.playChopSound()

	if t.chops >= TreeChopsNeeded {
		t.fell(player)
		return
	}

	if t.State() != Chopping {
		t.setState(Chopping)
	}
}

// fell drops a wood collectible and starts the fall animation.
func (t *TreeItem) fell(player body.Collidable) {
	t.spawnWoodDrop(player)
	t.setState(Felled)
	t.healthShowFrames = 0
}

func (t *TreeItem) spawnWoodDrop(player body.Collidable) {
	ctx := t.TypedAppContext()
	if ctx == nil {
		return
	}
	seed := ResourceDropSeed(t)
	positions := ResourceDropPositions(t, ResourceDropCount(seed), seed)
	for i, pos := range positions {
		drop, err := NewWoodCollectible(ctx, pos.X, pos.Y, fmt.Sprintf("%s_wood_drop_%d", t.ID(), i), t.materials)
		if err != nil {
			log.Printf("tree %q: create wood drop: %v", t.ID(), err)
			continue
		}
		drop.SetPlayerStart(player)
		t.drops = append(t.drops, drop)
		if ctx.Space != nil {
			ctx.Space.AddBody(drop)
			continue
		}
		t.pendingDrops = append(t.pendingDrops, drop)
	}
}

func (t *TreeItem) setState(state items.ItemStateEnum) {
	next, err := items.NewState(t, state)
	if err != nil {
		return
	}
	t.SetState(next)
}

func (t *TreeItem) playChopSound() {
	ctx := t.TypedAppContext()
	if ctx == nil || ctx.AudioManager == nil {
		return
	}
	ctx.AudioManager.PlaySound(treeChopSound)
}

// TreeAreaItem expands one Tiled Items rectangle into several TreeItem nodes.
// It is not drawn; the item factory adds the spawned trees to the scene. Every
// tree shares the same Materials counter.
type TreeAreaItem struct {
	rect  image.Rectangle
	trees []*TreeItem
}

// NewTreeAreaItem builds a rectangular tree patch from a Tiled Items object.
// Trees are placed on a grid inside rect, with the step derived from the tree
// body size. A rect with no width or height spawns no trees.
func NewTreeAreaItem(
	ctx *app.AppContext,
	x, y, width, height int,
	id string,
	materials *Materials,
) (*TreeAreaItem, error) {
	area := &TreeAreaItem{rect: image.Rect(x, y, x+width, y+height)}
	if width <= 0 || height <= 0 {
		return area, nil
	}

	first, err := NewTreeItem(ctx, x, y, fmt.Sprintf("%s_0_0", id), materials)
	if err != nil {
		return nil, err
	}

	treeW := first.Position().Dx()
	treeH := first.Position().Dy()
	if treeW <= 0 || treeH <= 0 {
		return nil, fmt.Errorf("tree area: invalid tree size %dx%d", treeW, treeH)
	}

	stepX := treeW * TreeAreaSpacingFactor
	stepY := treeH * TreeAreaSpacingFactor
	cols := 1
	if width >= treeW {
		cols = 1 + (width-treeW)/stepX
	}
	rows := 1
	if height >= treeH {
		rows = 1 + (height-treeH)/stepY
	}

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			tree := first
			if row != 0 || col != 0 {
				tree, err = NewTreeItem(
					ctx,
					x+col*stepX,
					y+row*stepY,
					fmt.Sprintf("%s_%d_%d", id, row, col),
					materials,
				)
				if err != nil {
					return nil, err
				}
			}
			tree.SetAnimalKeepOut(area.rect)
			area.trees = append(area.trees, tree)
		}
	}

	return area, nil
}

// Rect returns the world-space rectangle the trees were spawned in.
func (a *TreeAreaItem) Rect() image.Rectangle {
	return a.rect
}

// Trees returns the spawned trees in row-major order.
func (a *TreeAreaItem) Trees() []*TreeItem {
	return a.trees
}

// Items returns the spawned trees as general items for the item factory.
func (a *TreeAreaItem) Items() []items.Item {
	out := make([]items.Item, len(a.trees))
	for i, tree := range a.trees {
		out[i] = tree
	}
	return out
}

type ChoppingState struct {
	items.BaseState
}

func (s *ChoppingState) OnStart() {}

type FelledState struct {
	items.BaseState
}

func (s *FelledState) OnStart() {}
