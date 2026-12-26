// Package ark owns Ark construction progress and the Ark-site interactable.
package ark

import (
	"fmt"
	"strings"
	"sync"

	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
)

const (
	// DefaultWoodRequired is the total wood the Ark needs for the MVP build.
	// The hub map holds 8 trees, so the requirement must stay reachable while
	// still asking for more than the earlier single-stage build.
	DefaultWoodRequired = 6
	// DefaultStoneRequired is the total stone the Ark needs for the MVP build.
	// The hub map holds 5 rocks.
	DefaultStoneRequired = 3
)

// MaterialCost is one flat list of required or deposited Ark materials.
type MaterialCost struct {
	Wood  int
	Stone int
}

// DefaultRequirement returns the single Ark material requirement.
func DefaultRequirement() MaterialCost {
	return MaterialCost{Wood: DefaultWoodRequired, Stone: DefaultStoneRequired}
}

// FormatCost renders a material cost for prompts and HUD labels.
func FormatCost(c MaterialCost) string {
	parts := make([]string, 0, 2)
	if c.Wood > 0 {
		parts = append(parts, fmt.Sprintf("%d wood", c.Wood))
	}
	if c.Stone > 0 {
		parts = append(parts, fmt.Sprintf("%d stone", c.Stone))
	}
	return strings.Join(parts, ", ")
}

// Progress tracks the single Ark material requirement and what has been
// deposited toward it. Deposits are partial: each interaction pays as much as
// the player is carrying, up to the remaining requirement.
type Progress struct {
	mu          sync.Mutex
	requirement MaterialCost
	deposited   MaterialCost
}

// NewProgress copies requirement and clamps negative counts to zero.
func NewProgress(requirement MaterialCost) *Progress {
	requirement.Wood = max(requirement.Wood, 0)
	requirement.Stone = max(requirement.Stone, 0)
	return &Progress{requirement: requirement}
}

// Reset removes every deposit and keeps the requirement.
func (p *Progress) Reset() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.deposited = MaterialCost{}
}

// Requirement returns the full Ark requirement list.
func (p *Progress) Requirement() MaterialCost {
	if p == nil {
		return MaterialCost{}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.requirement
}

// Deposited returns how much has been deposited toward the requirement.
func (p *Progress) Deposited() MaterialCost {
	if p == nil {
		return MaterialCost{}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.deposited
}

// Remaining returns how much material is still missing.
func (p *Progress) Remaining() MaterialCost {
	if p == nil {
		return MaterialCost{}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.remainingLocked()
}

func (p *Progress) remainingLocked() MaterialCost {
	return MaterialCost{
		Wood:  max(p.requirement.Wood-p.deposited.Wood, 0),
		Stone: max(p.requirement.Stone-p.deposited.Stone, 0),
	}
}

// Complete reports whether the full requirement has been deposited. A zero
// requirement is treated as complete.
func (p *Progress) Complete() bool {
	if p == nil {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	remaining := p.remainingLocked()
	return remaining.Wood == 0 && remaining.Stone == 0
}

// SyncLimits applies the remaining requirement as per-resource collection caps
// on materials. Once a resource is fully deposited its cap becomes zero, so
// resource nodes stop granting more of it.
func (p *Progress) SyncLimits(materials *gameitems.Materials) {
	if p == nil || materials == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	remaining := p.remainingLocked()
	materials.SetLimits(remaining.Wood, remaining.Stone)
}

// Deposit pays as much of materials as the Ark still needs, allowing partial
// deposits (for example 2 wood toward a 3 wood requirement). It returns the
// amount actually deposited and whether anything was deposited. Lock order is
// always Progress then Materials.
func (p *Progress) Deposit(materials *gameitems.Materials) (MaterialCost, bool) {
	if p == nil || materials == nil {
		return MaterialCost{}, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	remaining := p.remainingLocked()
	if remaining.Wood == 0 && remaining.Stone == 0 {
		return MaterialCost{}, false
	}

	pay := MaterialCost{
		Wood:  min(max(materials.Wood(), 0), remaining.Wood),
		Stone: min(max(materials.Stone(), 0), remaining.Stone),
	}
	if pay.Wood == 0 && pay.Stone == 0 {
		return MaterialCost{}, false
	}
	if !materials.Spend(pay.Wood, pay.Stone) {
		return MaterialCost{}, false
	}
	p.deposited.Wood += pay.Wood
	p.deposited.Stone += pay.Stone

	nextRemaining := p.remainingLocked()
	materials.SetLimits(nextRemaining.Wood, nextRemaining.Stone)
	return pay, true
}
