package world

import (
	"errors"
	"image"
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

func TestExitAuthoredRectFootprintAndOutlineMatchRect(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	spec := tilemap.ExitPoint{
		ID: "exit_forest", TargetLocation: "forest", X: 8062, Y: 1472,
		Width: 256, Height: 128,
	}
	exit := NewExit(spec, cfg, nil)

	want := image.Rect(7934, 1408, 8190, 1536)
	if got := exit.Position(); got != want {
		t.Errorf("footprint = %v; want %v", got, want)
	}
	if got := exit.InteractionOutlineRect(); got != want {
		t.Errorf("outline rect = %v; want %v", got, want)
	}
}

func TestExitPointMarkerOutlinesOneTileCenteredOnMarker(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	exit := NewExit(tilemap.ExitPoint{
		ID: "exit_ark", TargetLocation: "ark_site", X: 8448, Y: 1920,
	}, cfg, nil)

	wantOutline := image.Rect(8320, 1856, 8576, 1984)
	if got := exit.InteractionOutlineRect(); got != wantOutline {
		t.Errorf("outline rect = %v; want %v", got, wantOutline)
	}
	pos := exit.Position()
	if pos.Min.X+pos.Dx()/2 != 8448 || pos.Min.Y+pos.Dy()/2 != 1920 {
		t.Errorf("footprint center = (%d,%d); want marker (8448,1920)",
			pos.Min.X+pos.Dx()/2, pos.Min.Y+pos.Dy()/2)
	}
}

func TestGatedExitShowsLockedPromptAndUnlocksLive(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	spec := tilemap.ExitPoint{
		ID: "exit_forest", TargetLocation: "forest", TargetSpawn: "from_hub",
		Prompt: "Go to Forest", LockedPrompt: "Finish the Ark",
		RequiresArkComplete: true, X: 1000, Y: 1000,
	}
	open := false
	var routed []ExitRoute
	exit := NewGatedExit(spec, cfg, func(route ExitRoute) error {
		routed = append(routed, route)
		return nil
	}, func() bool { return open })
	player := collidableAt("player", 1000-64, 1000-32, 128, 64)

	if !exit.Locked() {
		t.Fatal("Locked() = false; want true")
	}
	if !exit.CanInteract(player) {
		t.Error("CanInteract(player near locked exit) = false; want true for highlight/prompt")
	}
	if got := exit.InteractionPrompt(); got != "Finish the Ark" {
		t.Errorf("locked prompt = %q; want Finish the Ark", got)
	}
	exit.Interact(player)
	if len(routed) != 0 {
		t.Fatalf("locked Interact routed %d times; want 0", len(routed))
	}

	open = true
	if exit.Locked() {
		t.Error("Locked() after gate open = true; want false")
	}
	if got := exit.InteractionPrompt(); got != "Go to Forest" {
		t.Errorf("unlocked prompt = %q; want Go to Forest", got)
	}
	exit.Interact(player)
	if len(routed) != 1 {
		t.Fatalf("unlocked Interact routed %d times; want 1", len(routed))
	}

	defaultPrompt := NewGatedExit(tilemap.ExitPoint{
		ID: "exit", TargetLocation: "forest", X: 1000, Y: 1000,
	}, cfg, nil, func() bool { return false })
	if got := defaultPrompt.InteractionPrompt(); got != "Complete the Ark first" {
		t.Errorf("default locked prompt = %q; want Complete the Ark first", got)
	}
	if NewExit(spec, cfg, nil).Locked() {
		t.Error("NewExit must be open")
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
