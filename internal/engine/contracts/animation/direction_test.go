package animation_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/animation"
)

func TestDirection8FromScreenVector(t *testing.T) {
	tests := []struct {
		name   string
		dx, dy float64
		want   animation.Direction8
	}{
		{"east is right", 1, 0, animation.DirectionE},
		{"south-east is down-right", 1, 1, animation.DirectionSE},
		{"south is down", 0, 1, animation.DirectionS},
		{"south-west is down-left", -1, 1, animation.DirectionSW},
		{"west is left", -1, 0, animation.DirectionW},
		{"north-west is up-left", -1, -1, animation.DirectionNW},
		{"north is up", 0, -1, animation.DirectionN},
		{"north-east is up-right", 1, -1, animation.DirectionNE},
		{"steep vector snaps to the nearest facing", 1, 3, animation.DirectionS},
		{"shallow vector snaps to the nearest facing", 3, 1, animation.DirectionE},
		{"long vector scales the same", 40, -40, animation.DirectionNE},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := animation.Direction8FromScreenVector(tt.dx, tt.dy)
			if !ok {
				t.Fatalf("Direction8FromScreenVector(%v, %v) ok = false; want true", tt.dx, tt.dy)
			}
			if got != tt.want {
				t.Errorf("Direction8FromScreenVector(%v, %v) = %v; want %v", tt.dx, tt.dy, got, tt.want)
			}
		})
	}
}

func TestDirection8FromScreenVectorZero(t *testing.T) {
	_, ok := animation.Direction8FromScreenVector(0, 0)
	if ok {
		t.Error("Direction8FromScreenVector(0, 0) ok = true; want false so callers keep the old facing")
	}
}

func TestDirection8Mirror(t *testing.T) {
	tests := []struct {
		dir  animation.Direction8
		want animation.Direction8
	}{
		{animation.DirectionE, animation.DirectionW},
		{animation.DirectionW, animation.DirectionE},
		{animation.DirectionSE, animation.DirectionSW},
		{animation.DirectionSW, animation.DirectionSE},
		{animation.DirectionNE, animation.DirectionNW},
		{animation.DirectionNW, animation.DirectionNE},
		{animation.DirectionN, animation.DirectionN},
		{animation.DirectionS, animation.DirectionS},
	}

	for _, tt := range tests {
		if got := tt.dir.Mirror(); got != tt.want {
			t.Errorf("%v.Mirror() = %v; want %v", tt.dir, got, tt.want)
		}
	}
}

func TestDirection8FacesWest(t *testing.T) {
	tests := []struct {
		dir  animation.Direction8
		want bool
	}{
		{animation.DirectionE, false},
		{animation.DirectionW, true},
		{animation.DirectionNW, true},
		{animation.DirectionSW, true},
		{animation.DirectionN, false},
		{animation.DirectionS, false},
		{animation.DirectionNE, false},
		{animation.DirectionSE, false},
	}

	for _, tt := range tests {
		if got := tt.dir.FacesWest(); got != tt.want {
			t.Errorf("%v.FacesWest() = %v; want %v", tt.dir, got, tt.want)
		}
	}
}

func TestDirection8Name(t *testing.T) {
	tests := []struct {
		dir  animation.Direction8
		want string
	}{
		{animation.DirectionE, "e"},
		{animation.DirectionSE, "se"},
		{animation.DirectionS, "s"},
		{animation.DirectionSW, "sw"},
		{animation.DirectionW, "w"},
		{animation.DirectionNW, "nw"},
		{animation.DirectionN, "n"},
		{animation.DirectionNE, "ne"},
		{animation.Direction8(99), "e"},
	}

	for _, tt := range tests {
		if got := tt.dir.String(); got != tt.want {
			t.Errorf("Direction8(%d).String() = %q; want %q", int(tt.dir), got, tt.want)
		}
	}
}

func TestDirection8FromName(t *testing.T) {
	tests := []struct {
		name string
		want animation.Direction8
		ok   bool
	}{
		{"e", animation.DirectionE, true},
		{"SE", animation.DirectionSE, true},
		{"s", animation.DirectionS, true},
		{"sw", animation.DirectionSW, true},
		{"w", animation.DirectionW, true},
		{"nw", animation.DirectionNW, true},
		{"n", animation.DirectionN, true},
		{"NE", animation.DirectionNE, true},
		{"up", animation.DirectionE, false},
		{"", animation.DirectionE, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := animation.Direction8FromName(tt.name)
			if ok != tt.ok {
				t.Fatalf("Direction8FromName(%q) ok = %v; want %v", tt.name, ok, tt.ok)
			}
			if ok && got != tt.want {
				t.Errorf("Direction8FromName(%q) = %v; want %v", tt.name, got, tt.want)
			}
		})
	}
}
