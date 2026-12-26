package gamenpcs

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/app"
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	"github.com/boilerplate/ebiten-template/internal/game/puzzles"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func markerWith(kind string, props map[string]string) tilemap.MarkerPoint {
	p := map[string]string{"animal_type": kind, "behaviour": "skittish", "body_id": "x_0"}
	for k, v := range props {
		p[k] = v
	}
	return tilemap.MarkerPoint{ID: "x_0", X: 400, Y: 400, Properties: p}
}

func TestParseMapAnimalMarkerHorseGoatWolf(t *testing.T) {
	callProps := map[string]string{
		"use": "mount", "taming_rule": "call", "call_steps": "call_1,call_2",
		"awareness_radius": "320", "spook_radius": "80", "interact_radius": "200",
	}
	horse, ok := ParseMapAnimalMarker(markerWith("horse", callProps), "forest")
	if !ok {
		t.Fatal("horse marker rejected")
	}
	if horse.Kind != "horse" || horse.Name != "horse" || horse.Use != animals.UseMount ||
		horse.AwarenessRadius != 320 || horse.InteractRadius != 200 || horse.SpookRadius != 80 ||
		horse.Rule == nil || horse.Rule.Kind() != "call" || horse.Rule.Report().Required != 2 {
		t.Errorf("horse spec = %+v; want call/mood horse", horse)
	}

	goatProps := map[string]string{
		"use": "companion", "taming_rule": "call", "call_steps": "call_1,call_2,call_3",
		"awareness_radius": "320", "spook_radius": "80", "interact_radius": "160",
	}
	goat, ok := ParseMapAnimalMarker(markerWith("goat", goatProps), "forest")
	if !ok {
		t.Fatal("goat marker rejected")
	}
	if goat.Kind != "goat" || goat.Name != "goat" || goat.Use != animals.UseCompanion ||
		goat.InteractRadius != 160 || goat.Rule == nil || goat.Rule.Report().Required != 3 {
		t.Errorf("goat spec = %+v; want companion goat", goat)
	}

	wolf, ok := ParseMapAnimalMarker(markerWith("wolf", map[string]string{
		"use": "none", "taming_rule": "offer_food", "food_steps": "3",
		"vision_radius": "160", "calm_hold_frames": "180", "interact_radius": "96",
	}), "forest")
	if !ok {
		t.Fatal("wolf marker rejected")
	}
	if wolf.Kind != "wolf" || wolf.Name != "wolf" || wolf.Use != animals.UseNone ||
		wolf.FoodSteps != 3 || wolf.VisionRadius != 160 || wolf.CalmHoldFrames != 180 ||
		wolf.InteractRadius != 96 || wolf.Rule == nil || wolf.Rule.Kind() != "offer_food" {
		t.Errorf("wolf spec = %+v; want offer-food wolf", wolf)
	}

	bad := []tilemap.MarkerPoint{
		markerWith("horse", map[string]string{"use": "mount", "taming_rule": "call", "call_steps": "call_1", "awareness_radius": "320", "spook_radius": "400", "interact_radius": "200"}),
		markerWith("goat", map[string]string{"use": "companion", "taming_rule": "automatic"}),
		markerWith("wolf", map[string]string{"use": "mount", "taming_rule": "offer_food", "food_steps": "3", "vision_radius": "160", "calm_hold_frames": "180", "interact_radius": "96"}),
		markerWith("wolf", map[string]string{"use": "none", "taming_rule": "offer_food", "food_steps": "0", "vision_radius": "160", "calm_hold_frames": "180", "interact_radius": "96"}),
		markerWith("wolf", map[string]string{"use": "none", "taming_rule": "offer_food", "food_steps": "3", "vision_radius": "0", "calm_hold_frames": "180", "interact_radius": "96"}),
		markerWith("wolf", map[string]string{"use": "none", "taming_rule": "offer_food", "food_steps": "3", "vision_radius": "160", "calm_hold_frames": "0", "interact_radius": "96"}),
		markerWith("deer", map[string]string{"use": "none", "taming_rule": "offer_food"}),
	}
	for i, marker := range bad {
		if _, ok := ParseMapAnimalMarker(marker, "forest"); ok {
			t.Errorf("bad marker %d accepted: %+v", i, marker)
		}
	}
}

func newSpeciesTestContext(t *testing.T) (*app.AppContext, isometrickit.IsoConfig) {
	t.Helper()
	ctx := &app.AppContext{
		Assets:       os.DirFS(repoRoot(t)),
		ActorManager: actors.NewManager(),
	}
	return ctx, isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
}

func TestWildHorseAndGoatConstructorsAndRule(t *testing.T) {
	ctx, cfg := newSpeciesTestContext(t)
	store := newCowTestStore()
	baseSpec := WildCowConfig{
		Location:        "forest",
		Behaviour:       animals.BehaviourSkittish,
		Use:             animals.UseMount,
		Rule:            puzzles.NewStepRule("call", "call_1", "call_2", "call_3"),
		InteractRadius:  200,
		AwarenessRadius: 320,
		SpookRadius:     80,
		ResetX:          5000,
		ResetY:          1150,
		X:               5000,
		Y:               1150,
	}
	horseSpec := baseSpec
	horseSpec.ID = "horse_0"
	horse, err := NewWildHorseNPC(ctx, cfg, horseSpec, store)
	if err != nil {
		t.Fatalf("NewWildHorseNPC: %v", err)
	}
	if horse.kind != "horse" || horse.name != "horse" {
		t.Errorf("horse kind/name = %q/%q; want horse/horse", horse.kind, horse.name)
	}
	if horse.failureReaction != animals.FailureKnockback {
		t.Errorf("horse failureReaction = %q; want knockback", horse.failureReaction)
	}
	if x, y := horse.ResetPoint(); x != 5000 || y != 1150 {
		t.Errorf("horse reset = (%d,%d); want (5000,1150)", x, y)
	}

	goatSpec := baseSpec
	goatSpec.ID = "goat_0"
	goatSpec.Use = animals.UseCompanion
	goatSpec.InteractRadius = 160
	goatSpec.ResetX, goatSpec.ResetY = 1400, 1200
	goatSpec.X, goatSpec.Y = 1400, 1200
	goat, err := NewWildGoatNPC(ctx, cfg, goatSpec, store)
	if err != nil {
		t.Fatalf("NewWildGoatNPC: %v", err)
	}
	if goat.kind != "goat" || goat.name != "goat" {
		t.Errorf("goat kind/name = %q/%q; want goat/goat", goat.kind, goat.name)
	}
	if goat.failureReaction != animals.FailureChargeKnockback {
		t.Errorf("goat failureReaction = %q; want charge_knockback", goat.failureReaction)
	}
	if x, y := goat.ResetPoint(); x != 1400 || y != 1200 {
		t.Errorf("goat reset = (%d,%d); want (1400,1200)", x, y)
	}

	companion, err := NewGoatCompanion(ctx, cfg, 100, 100, "goat_0")
	if err != nil {
		t.Fatalf("NewGoatCompanion: %v", err)
	}
	if companion.SpeciesID() != animals.SpeciesGoat || companion.Role() != animals.RoleBarrierBreaker ||
		!companion.HasRole(animals.RoleBarrierBreaker) || companion.HasRole(animals.RoleNone) {
		t.Errorf("goat companion species/role = %q/%q; want goat/barrier_breaker",
			companion.SpeciesID(), companion.Role())
	}
	dog, err := NewDogNPC(ctx, cfg, 100, 100, "dog_0")
	if err != nil {
		t.Fatalf("NewDogNPC: %v", err)
	}
	if dog.SpeciesID() != animals.SpeciesDog || dog.Role() != animals.RoleNone ||
		dog.HasRole(animals.RoleBarrierBreaker) {
		t.Errorf("dog companion species/role = %q/%q; want dog/none", dog.SpeciesID(), dog.Role())
	}
}

func TestWildGoatFailureChargesKnocksBackAndResets(t *testing.T) {
	ctx, cfg := newSpeciesTestContext(t)
	store := newCowTestStore()
	goat, err := NewWildGoatNPC(ctx, cfg, WildCowConfig{
		ID:              "goat_0",
		Location:        "forest",
		Name:            "goat",
		Behaviour:       animals.BehaviourSkittish,
		Use:             animals.UseCompanion,
		Rule:            puzzles.NewStepRule("call", "call_1", "call_2", "call_3"),
		InteractRadius:  160,
		AwarenessRadius: 320,
		SpookRadius:     80,
		ResetX:          400,
		ResetY:          400,
		X:               400,
		Y:               400,
	}, store)
	if err != nil {
		t.Fatalf("NewWildGoatNPC: %v", err)
	}
	dog, err := NewWildDogNPC(ctx, cfg, WildDogConfig{
		ID: "player", Location: "forest", Behaviour: animals.BehaviourDocile,
		Use: animals.UseCompanion, Rule: animals.NewAutomaticRule(), WanderRadius: 96, X: 500, Y: 400,
	}, nil)
	if err != nil {
		t.Fatalf("NewWildDogNPC(player): %v", err)
	}
	player := &cowDashPlayer{WildDogNPC: dog}
	ctx.ActorManager.RegisterPrimary(player)

	goat.failAttempt(player, nil)
	if goat.mode != cowModeCharge || goat.chargeFrames != GoatChargeFrames {
		t.Fatalf("goat after failure mode=%v frames=%d; want charge", goat.mode, goat.chargeFrames)
	}
	if goat.animal.Mood() != animals.MoodHostile {
		t.Errorf("goat mood = %v; want hostile", goat.animal.Mood())
	}
	for i := 0; i < GoatChargeFrames+2 && goat.mode == cowModeCharge; i++ {
		goat.advanceCharge(player, nil)
	}
	if goat.mode != cowModeNormal {
		t.Errorf("goat mode after charge = %v; want normal", goat.mode)
	}
	if x, y := goat.GetPositionMin(); x != 400 || y != 400 {
		t.Errorf("goat position after charge = (%d,%d); want reset (400,400)", x, y)
	}
	if goat.rootFrames <= 0 {
		t.Error("goat charge did not knock the player back")
	}
	if goat.animal.Progress().Progress != 0 {
		t.Errorf("goat progress after failure = %d; want 0", goat.animal.Progress().Progress)
	}
}
