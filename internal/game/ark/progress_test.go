package ark

import (
	"testing"

	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
)

func TestDefaultRequirementAndFormatCost(t *testing.T) {
	if got := DefaultRequirement(); got != (MaterialCost{Wood: 6, Stone: 3}) {
		t.Fatalf("DefaultRequirement = %+v; want 6 wood, 3 stone", got)
	}
	if DefaultWoodRequired <= 5 || DefaultStoneRequired <= 1 {
		t.Errorf("default requirement must exceed the old 5 wood / 1 stone totals; got %d/%d",
			DefaultWoodRequired, DefaultStoneRequired)
	}

	costs := []struct {
		name string
		cost MaterialCost
		want string
	}{
		{"both", MaterialCost{Wood: 2, Stone: 1}, "2 wood, 1 stone"},
		{"wood only", MaterialCost{Wood: 3}, "3 wood"},
		{"stone only", MaterialCost{Stone: 2}, "2 stone"},
		{"zero", MaterialCost{}, ""},
	}
	for _, tc := range costs {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatCost(tc.cost); got != tc.want {
				t.Errorf("FormatCost(%+v) = %q; want %q", tc.cost, got, tc.want)
			}
		})
	}
}

func TestProgressClampsNegativeRequirement(t *testing.T) {
	p := NewProgress(MaterialCost{Wood: -2, Stone: -1})
	if got := p.Requirement(); got != (MaterialCost{}) {
		t.Errorf("Requirement = %+v; want zero", got)
	}
	if !p.Complete() {
		t.Error("Complete = false; want true for zero requirement")
	}
	if spent, ok := p.Deposit(gameitems.NewMaterials()); ok || spent != (MaterialCost{}) {
		t.Errorf("Deposit on zero requirement = (%+v,%v); want zero,false", spent, ok)
	}
}

func TestProgressPartialDepositAllowsRemainderLater(t *testing.T) {
	p := NewProgress(MaterialCost{Wood: 3})
	materials := gameitems.NewMaterials()
	p.SyncLimits(materials)
	materials.AddWood(2)

	paid, ok := p.Deposit(materials)
	if !ok || paid != (MaterialCost{Wood: 2}) {
		t.Fatalf("Deposit = (%+v,%v); want 2 wood,true", paid, ok)
	}
	if got := materials.Wood(); got != 0 {
		t.Errorf("Wood after partial deposit = %d; want 0", got)
	}
	if got := p.Remaining(); got != (MaterialCost{Wood: 1}) {
		t.Errorf("Remaining = %+v; want 1 wood", got)
	}
	if p.Complete() {
		t.Error("Complete = true after partial deposit; want false")
	}
	if got := materials.AddWood(5); got != 1 {
		t.Errorf("AddWood(5) under cap = %d; want 1", got)
	}
	if got := materials.AddWood(1); got != 0 {
		t.Errorf("AddWood past cap = %d; want 0", got)
	}

	paid, ok = p.Deposit(materials)
	if !ok || paid != (MaterialCost{Wood: 1}) {
		t.Fatalf("second Deposit = (%+v,%v); want 1 wood,true", paid, ok)
	}
	if !p.Complete() {
		t.Error("Complete = false after paying remainder")
	}
	if got := p.Deposited(); got != (MaterialCost{Wood: 3}) {
		t.Errorf("Deposited = %+v; want 3 wood", got)
	}
	if got := materials.AddWood(1); got != 0 {
		t.Errorf("AddWood after completion = %d; want 0 (wood enough)", got)
	}
}

func TestProgressDepositsBothResourcesWithoutDrainingSurplus(t *testing.T) {
	p := NewProgress(DefaultRequirement())
	materials := gameitems.NewMaterials()
	materials.AddWood(2)
	materials.AddStone(1)

	paid, ok := p.Deposit(materials)
	if !ok || paid != (MaterialCost{Wood: 2, Stone: 1}) {
		t.Fatalf("Deposit = (%+v,%v); want 2 wood,1 stone true", paid, ok)
	}
	if got := p.Deposited(); got != (MaterialCost{Wood: 2, Stone: 1}) {
		t.Errorf("Deposited = %+v; want 2 wood,1 stone", got)
	}
	if got := p.Remaining(); got != (MaterialCost{Wood: 4, Stone: 2}) {
		t.Errorf("Remaining = %+v; want 4 wood,2 stone", got)
	}
	if p.Complete() {
		t.Error("Complete = true after partial deposit; want false")
	}

	// A later deposit completes the Ark.
	materials.AddWood(4)
	materials.AddStone(2)
	paid, ok = p.Deposit(materials)
	if !ok || paid != (MaterialCost{Wood: 4, Stone: 2}) {
		t.Fatalf("second Deposit = (%+v,%v); want 4 wood,2 stone true", paid, ok)
	}
	if !p.Complete() {
		t.Error("Complete = false; want true")
	}
	if got := materials.Wood(); got != 0 {
		t.Errorf("Wood after complete = %d; want 0", got)
	}
	if got := materials.Stone(); got != 0 {
		t.Errorf("Stone after complete = %d; want 0", got)
	}
}

func TestProgressDepositRejectsEmptyCompleteAndNil(t *testing.T) {
	p := NewProgress(DefaultRequirement())
	if paid, ok := p.Deposit(gameitems.NewMaterials()); ok || paid != (MaterialCost{}) {
		t.Errorf("Deposit(empty) = (%+v,%v); want zero,false", paid, ok)
	}
	if paid, ok := p.Deposit(nil); ok || paid != (MaterialCost{}) {
		t.Errorf("Deposit(nil) = (%+v,%v); want zero,false", paid, ok)
	}

	done := NewProgress(MaterialCost{Wood: 1})
	materials := gameitems.NewMaterials()
	materials.AddWood(5)
	if paid, ok := done.Deposit(materials); !ok || paid != (MaterialCost{Wood: 1}) {
		t.Fatalf("initial Deposit = (%+v,%v); want 1 wood,true", paid, ok)
	}
	if paid, ok := done.Deposit(materials); ok || paid != (MaterialCost{}) {
		t.Errorf("Deposit after complete = (%+v,%v); want zero,false", paid, ok)
	}
	if got := materials.Wood(); got != 4 {
		t.Errorf("Wood after rejected deposit = %d; want 4 (no mutation)", got)
	}
}
