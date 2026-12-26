package world_test

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/game/world"
)

func TestSessionBrokenBarriers(t *testing.T) {
	tests := []struct {
		name    string
		session *world.Session
		id      string
		want    bool
	}{
		{"new session", world.NewSession(), "a", true},
		{"zero session", &world.Session{}, "a", true},
		{"empty id", world.NewSession(), "", false},
		{"nil session", nil, "a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.session.BarrierBroken(tt.id) {
				t.Fatal("broken before marking")
			}
			if got := tt.session.MarkBarrierBroken(tt.id); got != tt.want {
				t.Fatalf("MarkBarrierBroken = %v; want %v", got, tt.want)
			}
			if got := tt.session.BarrierBroken(tt.id); got != tt.want {
				t.Errorf("BarrierBroken = %v; want %v", got, tt.want)
			}
		})
	}
}
