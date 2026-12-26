package gameitems

import (
	"image"
	"strings"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

type barrierTestStore map[string]bool

func (s barrierTestStore) BarrierBroken(id string) bool     { return s[id] }
func (s barrierTestStore) MarkBarrierBroken(id string) bool { s[id] = true; return true }

func TestParseBarriers(t *testing.T) {
	barrier := func(id, role string) *tilemap.ItemPosition {
		return &tilemap.ItemPosition{ItemType: "barrier", BodyID: id, RequiredRole: role}
	}
	tests := []struct {
		name      string
		positions []*tilemap.ItemPosition
		want      int
		wantErr   string
	}{
		{"none", []*tilemap.ItemPosition{nil, {ItemType: "TREE"}}, 0, ""},
		{"valid", []*tilemap.ItemPosition{barrier("a", "barrier_breaker"), barrier("b", "barrier_breaker")}, 2, ""},
		{"missing id", []*tilemap.ItemPosition{barrier("", "barrier_breaker")}, 0, "missing body_id"},
		{"missing role", []*tilemap.ItemPosition{barrier("a", "")}, 0, "invalid required_role"},
		{"unknown role", []*tilemap.ItemPosition{barrier("a", "none")}, 0, "invalid required_role"},
		{"rectangle", []*tilemap.ItemPosition{{ItemType: "barrier", BodyID: "a", RequiredRole: "barrier_breaker", Width: 512, Height: 128}}, 0, "point object"},
		{"duplicate", []*tilemap.ItemPosition{barrier("a", "barrier_breaker"), barrier("a", "barrier_breaker")}, 0, "duplicate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			specs, err := ParseBarriers(tt.positions)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v; want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || len(specs) != tt.want {
				t.Fatalf("specs = %v, err = %v; want %d", specs, err, tt.want)
			}
		})
	}
}

func TestBarrierItemInteract(t *testing.T) {
	tests := []struct {
		name      string
		broken    bool
		breaker   bool
		x, y      int
		wantBreak bool
	}{
		{"breaker in range", false, true, 1000, 1000, true},
		{"no breaker", false, false, 1000, 1000, false},
		{"breaker far away", false, true, 0, 0, false},
		{"already broken", true, true, 1000, 1000, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := barrierTestStore{}
			if tt.broken {
				store["b"] = true
			}
			barrier, err := NewBarrierItem(newTestCtx(), 1000, 1000,
				BarrierSpec{ID: "b", Role: animals.RoleBarrierBreaker}, store,
				func(animals.Role) bool { return tt.breaker })
			if err != nil {
				t.Fatalf("NewBarrierItem: %v", err)
			}
			if barrier.IsRemoved() != tt.broken || barrier.IsObstructive() == tt.broken {
				t.Fatalf("new barrier removed/obstructive = %v/%v", barrier.IsRemoved(), barrier.IsObstructive())
			}
			if got, want := barrier.InteractionOutlineRect(), image.Rect(1000, 1000, 1256, 1128); got != want {
				t.Errorf("outline = %v; want %v", got, want)
			}
			player := newProbeBody(tt.x, tt.y)
			if got := barrier.InteractionPrompt(); got != "Clear brambles" {
				t.Errorf("InteractionPrompt = %q; want Clear brambles", got)
			}
			if got := barrier.CanInteract(player); got != tt.wantBreak {
				t.Fatalf("CanInteract = %v; want %v", got, tt.wantBreak)
			}
			barrier.Interact(player)
			if got := barrier.IsRemoved(); got != (tt.wantBreak || tt.broken) {
				t.Errorf("removed = %v", got)
			}
			if got := store["b"]; got != (tt.wantBreak || tt.broken) {
				t.Errorf("stored broken = %v", got)
			}
			if tt.wantBreak && barrier.IsObstructive() {
				t.Error("broken barrier still obstructive")
			}
		})
	}
}
