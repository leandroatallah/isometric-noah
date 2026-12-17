package world

import (
	"errors"
	"testing"

	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func collidableAt(id string, x, y, w, h int) *bodyphysics.CollidableBody {
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetID(id)
	b.SetPosition(x, y)
	return b
}

func TestExitExposesRouteAndFootprintDerivedFromIsoConfig(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	spec := tilemap.ExitPoint{
		ID:             "exit_forest",
		TargetLocation: "forest",
		TargetSpawn:    "from_hub",
		Prompt:         "Go to Forest",
		X:              2000,
		Y:              1500,
	}
	exit := NewExit(spec, cfg, nil)

	if exit.ID() != "exit_forest" {
		t.Errorf("ID = %q; want exit_forest", exit.ID())
	}
	if exit.TargetLocation() != LocationForest {
		t.Errorf("TargetLocation = %q; want forest", exit.TargetLocation())
	}
	if exit.TargetSpawn() != "from_hub" {
		t.Errorf("TargetSpawn = %q; want from_hub", exit.TargetSpawn())
	}
	if got := exit.InteractionPrompt(); got != "Go to Forest" {
		t.Errorf("InteractionPrompt = %q; want Go to Forest", got)
	}
	if exit.IsObstructive() {
		t.Error("exit must be non-obstructive")
	}
	pos := exit.Position()
	if pos.Dx() <= 0 || pos.Dy() <= 0 {
		t.Fatalf("exit footprint = %v; want positive dimensions", pos)
	}
	if pos.Min.X+pos.Dx()/2 != spec.X || pos.Min.Y+pos.Dy()/2 != spec.Y {
		t.Errorf("footprint center = (%d,%d); want marker (%d,%d)",
			pos.Min.X+pos.Dx()/2, pos.Min.Y+pos.Dy()/2, spec.X, spec.Y)
	}
	if pos.Dx() >= cfg.TileW || pos.Dy() >= cfg.TileH {
		t.Errorf("footprint = %dx%d; want derived from tile %dx%d", pos.Dx(), pos.Dy(), cfg.TileW, cfg.TileH)
	}
}

func TestExitInteractRoutesOnlyWhenInRange(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	var routed []ExitRoute
	exit := NewExit(tilemap.ExitPoint{
		ID: "exit", TargetLocation: "forest", TargetSpawn: "from_hub",
		Prompt: "Go", X: 1000, Y: 1000,
	}, cfg, func(route ExitRoute) error {
		routed = append(routed, route)
		return nil
	})

	// Player collision rect is 128x64 world pixels; top-left at marker minus half.
	near := collidableAt("player", 1000-64, 1000-32, 128, 64)
	far := collidableAt("far", 1000+1000, 1000+1000, 128, 64)

	if exit.CanInteract(nil) {
		t.Error("CanInteract(nil) = true; want false")
	}
	if !exit.CanInteract(near) {
		t.Error("CanInteract(near) = false; want true")
	}
	if exit.CanInteract(far) {
		t.Error("CanInteract(far) = true; want false")
	}

	exit.Interact(far)
	if len(routed) != 0 {
		t.Fatalf("routed = %d after out-of-range interact; want 0", len(routed))
	}

	exit.Interact(near)
	if len(routed) != 1 {
		t.Fatalf("routed = %d after in-range interact; want 1", len(routed))
	}
	want := ExitRoute{TargetLocation: LocationForest, TargetSpawn: "from_hub"}
	if routed[0] != want {
		t.Errorf("route = %+v; want %+v", routed[0], want)
	}
}

func TestExitInteractionPromptFallbackAndCallbackError(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 64, TileH: 32}
	called := 0
	exit := NewExit(tilemap.ExitPoint{
		ID: "exit", TargetLocation: "hub", X: 100, Y: 100,
	}, cfg, func(ExitRoute) error {
		called++
		return errors.New("rejected")
	})
	if got := exit.InteractionPrompt(); got == "" {
		t.Error("InteractionPrompt() = empty; want non-empty fallback")
	}
	player := collidableAt("player", 100-32, 100-16, 64, 32)
	exit.Interact(player)
	if called != 1 {
		t.Fatalf("callback calls = %d; want 1", called)
	}
}
