package gameplayer

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/event"
	"github.com/boilerplate/ebiten-template/internal/engine/physics/space"
	isoactor "github.com/boilerplate/ebiten-template/internal/kit/actors/isometric"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

// NoahPlayer must satisfy the kit isometric actor contract the scene registers.
var _ isoactor.IsoActorEntity = (*NoahPlayer)(nil)

func newNoahTestContext() *app.AppContext {
	return &app.AppContext{
		Assets:       os.DirFS("."),
		ActorManager: actors.NewManager(),
		Space:        space.NewSpace(),
		EventManager: event.NewManager(),
	}
}

func TestNewNoahPlayer_WiresIsoCharacter(t *testing.T) {
	cfg := isometrickit.DefaultIsoConfig()

	p, err := NewNoahPlayer(newNoahTestContext(), cfg)
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}
	if p == nil {
		t.Fatal("NewNoahPlayer returned nil")
	}
	if p.GetCharacter() == nil {
		t.Fatal("GetCharacter returned nil")
	}
	if p.GetSpriteData() == nil {
		t.Fatal("GetSpriteData returned nil")
	}
	if p.State() != actors.Idle && p.State() != actors.IdleShooting {
		t.Errorf("initial state = %v; want Idle", p.State())
	}
	if p.LastOwner() != p {
		t.Error("owner is not the NoahPlayer instance; physics bodies must resolve to the player")
	}

	// ScreenPosition must project the foot anchor without panicking.
	_, _ = p.ScreenPosition()
}

func TestNoahPlayer_HurtEntersDyingState(t *testing.T) {
	p, err := NewNoahPlayer(newNoahTestContext(), isometrickit.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}

	p.Hurt(1)
	if p.State() != actors.Dying {
		t.Fatalf("state after Hurt = %v; want Dying", p.State())
	}

	// A second hit while dying must not change the state.
	p.Hurt(1)
	if p.State() != actors.Dying {
		t.Fatalf("state after second Hurt = %v; want Dying", p.State())
	}
}

func TestNoahPlayer_InventoryRoundTrip(t *testing.T) {
	p, err := NewNoahPlayer(newNoahTestContext(), isometrickit.DefaultIsoConfig())
	if err != nil {
		t.Fatalf("NewNoahPlayer: %v", err)
	}
	if p.Inventory() != nil {
		t.Fatalf("Inventory() = %v; want nil", p.Inventory())
	}

	inv := struct{ Wood int }{Wood: 3}
	p.SetInventory(inv)
	if p.Inventory() != inv {
		t.Errorf("Inventory() = %v; want %v", p.Inventory(), inv)
	}
}
