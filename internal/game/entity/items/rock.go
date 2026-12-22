package gameitems

import (
	"fmt"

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

	materials *Materials
	hits      int
	cooldown  int
	rewarded  bool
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

// Update ticks the hit cooldown, grants stone when the break ends, and removes
// the rock.
func (r *RockItem) Update(space body.BodiesSpace) error {
	if r.cooldown > 0 {
		r.cooldown--
	}

	if !r.IsRemoved() && r.State() == RockBroken && r.IsAnimationFinished() {
		if !r.rewarded {
			r.rewarded = true
			r.materials.AddStone(RockStoneReward)
		}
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

// Interact lands one mining hit when the player is in range, the cooldown is
// over, and the Ark still needs stone.
func (r *RockItem) Interact(player body.Collidable) {
	if !r.CanInteract(player) || r.cooldown > 0 || !r.materials.CanCollectStone() {
		return
	}
	r.hit()
}

// InteractionPrompt returns the action label shown while the rock is in range.
// Once the stone requirement is met it explains why mining is blocked.
func (r *RockItem) InteractionPrompt() string {
	if !r.materials.CanCollectStone() {
		return "Stone is enough for the Ark"
	}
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

// hit lands one mining hit: it advances the rock aspect and breaks the rock on
// the last hit. Stone is granted later, when the broken rock is removed.
func (r *RockItem) hit() {
	r.hits++
	r.cooldown = RockHitCooldownFrames
	r.playHitSound()

	switch {
	case r.hits >= RockHitsNeeded:
		r.setState(RockBroken)
	case r.hits == RockHitsNeeded-1:
		r.setState(RockReduced)
	default:
		r.setState(RockCracked)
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
