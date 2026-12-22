package gameitems

import "testing"

func TestMaterialsSpendIsAtomic(t *testing.T) {
	tests := []struct {
		name      string
		wood      int
		stone     int
		spendWood int
		spendRock int
		want      bool
		wantWood  int
		wantStone int
	}{
		{
			name: "insufficient wood leaves both unchanged",
			wood: 2, stone: 1, spendWood: 3, spendRock: 0,
			want: false, wantWood: 2, wantStone: 1,
		},
		{
			name: "insufficient stone leaves both unchanged",
			wood: 2, stone: 1, spendWood: 0, spendRock: 2,
			want: false, wantWood: 2, wantStone: 1,
		},
		{
			name: "exact cost deducts both",
			wood: 2, stone: 1, spendWood: 2, spendRock: 1,
			want: true, wantWood: 0, wantStone: 0,
		},
		{
			name: "zero cost is a no-op success",
			wood: 2, stone: 1, spendWood: 0, spendRock: 0,
			want: true, wantWood: 2, wantStone: 1,
		},
		{
			name: "negative wood rejected",
			wood: 2, stone: 1, spendWood: -1, spendRock: 0,
			want: false, wantWood: 2, wantStone: 1,
		},
		{
			name: "negative stone rejected",
			wood: 2, stone: 1, spendWood: 0, spendRock: -1,
			want: false, wantWood: 2, wantStone: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMaterials()
			m.AddWood(tc.wood)
			m.AddStone(tc.stone)

			if got := m.Spend(tc.spendWood, tc.spendRock); got != tc.want {
				t.Errorf("Spend(%d,%d) = %v; want %v", tc.spendWood, tc.spendRock, got, tc.want)
			}
			if got := m.Wood(); got != tc.wantWood {
				t.Errorf("Wood = %d; want %d", got, tc.wantWood)
			}
			if got := m.Stone(); got != tc.wantStone {
				t.Errorf("Stone = %d; want %d", got, tc.wantStone)
			}
		})
	}
}

func TestMaterialsSpendNilReceiver(t *testing.T) {
	var m *Materials
	if m.Spend(1, 0) {
		t.Error("nil Materials.Spend = true; want false")
	}
}

func TestMaterialsCapsBlockCollectionOnceEnough(t *testing.T) {
	m := NewMaterials()
	m.SetLimits(6, 3)

	if got := m.AddWood(4); got != 4 {
		t.Errorf("AddWood(4) = %d; want 4", got)
	}
	if m.WoodFull() {
		t.Error("WoodFull = true at 4/6; want false")
	}
	if got := m.AddWood(4); got != 2 {
		t.Errorf("AddWood(4) near cap = %d; want 2 (partial to cap)", got)
	}
	if got := m.Wood(); got != 6 {
		t.Errorf("Wood = %d; want 6", got)
	}
	if !m.WoodFull() || m.CanCollectWood() {
		t.Error("wood must be full at cap")
	}
	if got := m.AddWood(1); got != 0 {
		t.Errorf("AddWood past cap = %d; want 0", got)
	}
	if got := m.AddStone(2); got != 2 {
		t.Errorf("AddStone(2) = %d; want 2", got)
	}
	if got := m.AddStone(5); got != 1 {
		t.Errorf("AddStone(5) near cap = %d; want 1", got)
	}
	if !m.StoneFull() {
		t.Error("StoneFull = false at 3/3; want true")
	}
	if got := m.AddStone(1); got != 0 {
		t.Errorf("AddStone past cap = %d; want 0", got)
	}

	woodLimit, woodLimited := m.WoodLimit()
	stoneLimit, stoneLimited := m.StoneLimit()
	if !woodLimited || woodLimit != 6 || !stoneLimited || stoneLimit != 3 {
		t.Errorf("limits = wood(%d,%v) stone(%d,%v); want (6,true)(3,true)",
			woodLimit, woodLimited, stoneLimit, stoneLimited)
	}
}

func TestMaterialsZeroCapBlocksAndNegativeLimitUncaps(t *testing.T) {
	m := NewMaterials()
	m.SetLimits(0, 0)
	if got := m.AddWood(1); got != 0 {
		t.Errorf("AddWood with zero cap = %d; want 0", got)
	}
	if got := m.AddStone(1); got != 0 {
		t.Errorf("AddStone with zero cap = %d; want 0", got)
	}
	if !m.WoodFull() || !m.StoneFull() {
		t.Error("zero caps must report full")
	}

	m.SetLimits(-1, -1)
	if m.WoodFull() || m.StoneFull() {
		t.Error("negative limits must uncap resources")
	}
	if got := m.AddWood(10); got != 10 {
		t.Errorf("AddWood uncapped = %d; want 10", got)
	}
	if _, limited := m.WoodLimit(); limited {
		t.Error("WoodLimit limited = true after uncap; want false")
	}
}

func TestMaterialsExistingCountNotClampedWhenLimitLowered(t *testing.T) {
	m := NewMaterials()
	m.AddWood(5)
	m.SetLimits(2, 0)
	if got := m.Wood(); got != 5 {
		t.Errorf("Wood = %d after lowering cap; want 5 (existing count preserved)", got)
	}
	if got := m.AddWood(1); got != 0 {
		t.Errorf("AddWood above lowered cap = %d; want 0", got)
	}
}
