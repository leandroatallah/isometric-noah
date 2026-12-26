package world

import "testing"

func TestSessionFoodAndThrowItemSelection(t *testing.T) {
	var nilSession *Session
	if got := nilSession.Food(); got != 0 {
		t.Errorf("nil Food = %d; want 0", got)
	}
	if nilSession.AddFood(2) != 0 || nilSession.UseFood() {
		t.Error("nil session must ignore food changes")
	}
	if got := nilSession.SelectedThrowItem(); got != ThrowItemRock {
		t.Errorf("nil SelectedThrowItem = %q; want rock", got)
	}
	if got := nilSession.CycleThrowItem(); got != ThrowItemRock {
		t.Errorf("nil CycleThrowItem = %q; want rock", got)
	}

	s := NewSession()
	if got := s.Food(); got != DefaultFoodCount || DefaultFoodCount != 99 {
		t.Errorf("default Food = %d; want 99", got)
	}
	if got := s.SelectedThrowItem(); got != ThrowItemRock {
		t.Errorf("default SelectedThrowItem = %q; want rock", got)
	}
	if got := s.AddFood(3); got != 3 || s.Food() != 102 {
		t.Errorf("AddFood(3) = %d food=%d; want 3 and 102", got, s.Food())
	}
	if got := s.AddFood(0); got != 0 || s.Food() != 102 {
		t.Errorf("AddFood(0) = %d food=%d; want 0 and 102", got, s.Food())
	}
	for i := 0; i < 102; i++ {
		if !s.UseFood() {
			t.Fatalf("UseFood failed at %d", i)
		}
	}
	if s.Food() != 0 {
		t.Errorf("Food after spending all = %d; want 0", s.Food())
	}
	if s.UseFood() {
		t.Error("UseFood at zero = true; want false")
	}
	if got := s.Food(); got != 0 {
		t.Errorf("Food after failed UseFood = %d; want 0", got)
	}

	if got := s.CycleThrowItem(); got != ThrowItemFood {
		t.Errorf("first CycleThrowItem = %q; want food", got)
	}
	if got := s.SelectedThrowItem(); got != ThrowItemFood {
		t.Errorf("SelectedThrowItem after cycle = %q; want food", got)
	}
	if got := s.CycleThrowItem(); got != ThrowItemRock {
		t.Errorf("second CycleThrowItem = %q; want rock", got)
	}
	if s.SetSelectedThrowItem(ThrowItemFood) != true || s.SelectedThrowItem() != ThrowItemFood {
		t.Error("SetSelectedThrowItem(food) failed")
	}
	if s.SetSelectedThrowItem("bomb") {
		t.Error("SetSelectedThrowItem(bomb) = true; want false")
	}
}
