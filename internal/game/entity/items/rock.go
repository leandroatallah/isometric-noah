package gameitems

import (
	"fmt"
	"log"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/data/jsonutil"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
)

const (
	// RockSpritePath is the low-poly rock sprite definition.
	RockSpritePath = "assets/entities/items/rock.json"

	// RockHitsNeeded is how many hits mine one rock.
	RockHitsNeeded = 3

	// RockHitCooldownFrames is the pause between two hits, in frames. It paces
	// repeated interact presses so mining a rock takes three deliberate hits.
	RockHitCooldownFrames = 20

	// RockStoneReward is the stone granted when the broken rock is removed.
	RockStoneReward = 1

	// rockHitSound plays on every mining hit.
	rockHitSound = "assets/audio/Hit_Enemy_02.ogg"
)

// State enum: part of the game API, so resource checks can read it.
//
//nolint:gochecknoglobals
var (
	RockCracked items.ItemStateEnum
	RockReduced items.ItemStateEnum
	RockBroken  items.ItemStateEnum
)

func init() {
	RockCracked = items.RegisterState("cracked", func(b items.BaseState) items.ItemState {
		return &CrackedState{BaseState: b}
	})
	RockReduced = items.RegisterState("reduced", func(b items.BaseState) items.ItemState {
		return &ReducedState{BaseState: b}
	})
	RockBroken = items.RegisterState("broken", func(b items.BaseState) items.ItemState {
		return &BrokenState{BaseState: b}
	})
}

// RockItem is a harvestable low-poly rock. It is an item, not an NPC: it reads
// no input, never moves, and leaves the space once broken, so a map can hold
// many of them without an actor state machine each.
//
// The player mines by pressing the interact key near the rock. Every hit
// changes the rock aspect from intact to cracked to reduced; the last hit
// breaks it apart, and the stone is granted when the break animation ends and
// the rock is removed.
type RockItem struct {
	items.BaseItem

	materials        *Materials
	hits             int
	cooldown         int
	healthShowFrames int
	drops            []*CollectibleItem
	pendingDrops     []*CollectibleItem
}

// NewRockItem builds a rock from a Tiled Items layer spawn point. materials
// may be nil; the rock then gets a private counter, which is only useful in
// tests.
func NewRockItem(
	ctx *app.AppContext,
	x, y int,
	id string,
	materials *Materials,
) (*RockItem, error) {
	spriteData, statData, err := jsonutil.ParseSpriteAndStats[items.StatData](ctx.Assets, RockSpritePath)
	if err != nil {
		return nil, err
	}

	states := map[string]animation.SpriteState{
		"cracked": RockCracked,
		"reduced": RockReduced,
		"broken":  RockBroken,
	}

	base, err := CreateAnimatedItem(ctx.Assets, id, spriteData, states)
	if err != nil {
		return nil, err
	}

	rock := &RockItem{
		BaseItem:  *base,
		materials: materials,
	}
	if rock.materials == nil {
		rock.materials = NewMaterials()
	}

	rock.SetPosition(x, y)
	rock.SetAppContext(ctx)
	rock.SetOwner(rock)
	// A rock blocks the path until it is broken.
	rock.SetIsObstructive(true)

	if err = SetItemBodies(rock, spriteData, states); err != nil {
		return nil, fmt.Errorf("SetItemBodies: %w", err)
	}
	if err = SetItemStats(rock, statData); err != nil {
		return nil, fmt.Errorf("SetItemStats: %w", err)
	}

	rock.RefreshCollisions()

	return rock, nil
}

// Update ticks the hit cooldown, removes the broken rock after its animation,
// and advances the health bar timer.
func (r *RockItem) Update(space body.BodiesSpace) error {
	if r.cooldown > 0 {
		r.cooldown--
	}
	if r.healthShowFrames > 0 {
		r.healthShowFrames--
	}
	if len(r.pendingDrops) > 0 && space != nil {
		for _, drop := range r.pendingDrops {
			space.AddBody(drop)
		}
		r.pendingDrops = nil
	}

	if !r.IsRemoved() && r.State() == RockBroken && r.IsAnimationFinished() {
		r.SetRemoved(true)
	}

	return r.BaseItem.Update(space)
}

// CanInteract reports whether the player is close enough to mine the rock.
func (r *RockItem) CanInteract(player body.Collidable) bool {
	if r.IsRemoved() || r.State() == RockBroken {
		return false
	}
	return inInteractRange(r, player)
}

// Interact lands one mining hit when the player is in range and the cooldown is
// over. A rock stays mineable when the Ark already has enough stone so the
// player can clear it out of the way; the materials cap then grants no stone.
func (r *RockItem) Interact(player body.Collidable) {
	if !r.CanInteract(player) || r.cooldown > 0 {
		return
	}
	r.hit(player)
}

// InteractionPrompt returns the action label shown while the rock is in range.
func (r *RockItem) InteractionPrompt() string {
	return "Mine rock"
}

// Hits returns how many hits the rock has taken.
func (r *RockItem) Hits() int {
	return r.hits
}

// Materials returns the counter this rock grants stone to.
func (r *RockItem) Materials() *Materials {
	return r.materials
}

// Drops returns the collectibles this rock dropped when it broke.
func (r *RockItem) Drops() []*CollectibleItem {
	return append([]*CollectibleItem(nil), r.drops...)
}

// hit lands one mining hit: it advances the rock aspect and breaks the rock on
// the last hit. The broken rock drops a stone collectible.
func (r *RockItem) hit(player body.Collidable) {
	r.hits++
	r.cooldown = RockHitCooldownFrames
	r.healthShowFrames = ResourceHealthVisibleFrames
	r.playHitSound()

	switch {
	case r.hits >= RockHitsNeeded:
		r.spawnStoneDrop(player)
		r.setState(RockBroken)
		r.healthShowFrames = 0
	case r.hits == RockHitsNeeded-1:
		r.setState(RockReduced)
	default:
		r.setState(RockCracked)
	}
}

func (r *RockItem) spawnStoneDrop(player body.Collidable) {
	ctx := r.TypedAppContext()
	if ctx == nil {
		return
	}
	seed := ResourceDropSeed(r)
	positions := ResourceDropPositions(r, ResourceDropCount(seed), seed)
	for i, pos := range positions {
		drop, err := NewStoneCollectible(ctx, pos.X, pos.Y, fmt.Sprintf("%s_stone_drop_%d", r.ID(), i), r.materials)
		if err != nil {
			log.Printf("rock %q: create stone drop: %v", r.ID(), err)
			continue
		}
		drop.SetPlayerStart(player)
		r.drops = append(r.drops, drop)
		if ctx.Space != nil {
			ctx.Space.AddBody(drop)
			continue
		}
		r.pendingDrops = append(r.pendingDrops, drop)
	}
}

func (r *RockItem) setState(state items.ItemStateEnum) {
	next, err := items.NewState(r, state)
	if err != nil {
		return
	}
	r.SetState(next)
}

func (r *RockItem) playHitSound() {
	ctx := r.TypedAppContext()
	if ctx == nil || ctx.AudioManager == nil {
		return
	}
	ctx.AudioManager.PlaySound(rockHitSound)
}

type CrackedState struct {
	items.BaseState
}

func (s *CrackedState) OnStart() {}

type ReducedState struct {
	items.BaseState
}

func (s *ReducedState) OnStart() {}

type BrokenState struct {
	items.BaseState
}

func (s *BrokenState) OnStart() {}
