package gamenpcs

import (
	"strconv"
	"strings"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	"github.com/boilerplate/ebiten-template/internal/game/puzzles"
)

// MapAnimalSpec is the gameplay configuration parsed from one Tiled Animals
// marker. Invalid or incomplete markers return ok=false so map loading can
// skip them without breaking scene start.
type MapAnimalSpec struct {
	ID              string
	Location        string
	Kind            string
	Name            string
	Behaviour       animals.Behaviour
	Use             animals.UseKind
	Rule            animals.TamingRule
	WanderRadius    float64
	InteractRadius  int
	AwarenessRadius int
	SpookRadius     int
	ResetX, ResetY  int
	HasReset        bool
	FoodSteps       int
	VisionRadius    int
	CalmHoldFrames  int
	X, Y            int
}

// ParseMapAnimalMarker converts a Tiled Animals marker's string properties
// into a MapAnimalSpec. Supported schema:
//
//	body_id=<marker.ID>       (required)
//	animal_type=DOG|COW|HORSE|GOAT|WOLF (case-insensitive)
//	behaviour=docile          (core parser; unknown defaults docile)
//	use=companion             (none|companion|mount)
//	taming_rule=automatic     (dog only)
//	wander_radius=96          (dog: positive world pixels)
//
// Cow markers also require:
//
//	taming_rule=call
//	call_steps=call_1,call_2,call_3   (comma-separated non-empty steps)
//	awareness_radius=<int>            (positive world pixels)
//	spook_radius=<int>                (positive, less than awareness_radius)
//	interact_radius=<int>             (positive, <= awareness_radius)
//	reset_x=<int>, reset_y=<int>      (optional; defaults to spawn point)
//
// Dog markers may also set interact_radius (optional; defaults to the dog
// default interaction range).
func ParseMapAnimalMarker(marker tilemap.MarkerPoint, location string) (MapAnimalSpec, bool) {
	id := strings.TrimSpace(marker.ID)
	if id == "" || marker.Properties == nil {
		return MapAnimalSpec{}, false
	}

	kind := strings.ToLower(strings.TrimSpace(marker.Properties["animal_type"]))
	if kind != "dog" && kind != "cow" && kind != "horse" && kind != "goat" && kind != "wolf" {
		return MapAnimalSpec{}, false
	}

	useRaw := strings.ToLower(strings.TrimSpace(marker.Properties["use"]))
	var use animals.UseKind
	switch useRaw {
	case "none":
		use = animals.UseNone
	case "companion":
		use = animals.UseCompanion
	case "mount":
		use = animals.UseMount
	default:
		return MapAnimalSpec{}, false
	}

	ruleRaw := strings.ToLower(strings.TrimSpace(marker.Properties["taming_rule"]))
	spec := MapAnimalSpec{
		ID:        id,
		Location:  location,
		Kind:      kind,
		Behaviour: animals.ParseBehaviour(marker.Properties["behaviour"]),
		Use:       use,
		X:         marker.X,
		Y:         marker.Y,
	}

	switch kind {
	case "dog":
		if ruleRaw != "automatic" {
			return MapAnimalSpec{}, false
		}
		radiusRaw := strings.TrimSpace(marker.Properties["wander_radius"])
		if radiusRaw == "" {
			return MapAnimalSpec{}, false
		}
		radius, err := strconv.Atoi(radiusRaw)
		if err != nil || radius <= 0 {
			return MapAnimalSpec{}, false
		}
		spec.Rule = animals.NewAutomaticRule()
		spec.WanderRadius = float64(radius)
		if raw, present := marker.Properties["interact_radius"]; present {
			interact, ok := parsePositiveInt(raw)
			if !ok {
				return MapAnimalSpec{}, false
			}
			spec.InteractRadius = interact
		}
		return spec, true
	case "wolf":
		if ruleRaw != "offer_food" || use != animals.UseNone {
			return MapAnimalSpec{}, false
		}
		foodSteps, ok := parsePositiveInt(marker.Properties["food_steps"])
		if !ok {
			return MapAnimalSpec{}, false
		}
		vision, ok := parsePositiveInt(marker.Properties["vision_radius"])
		if !ok {
			return MapAnimalSpec{}, false
		}
		calm, ok := parsePositiveInt(marker.Properties["calm_hold_frames"])
		if !ok {
			return MapAnimalSpec{}, false
		}
		interact, ok := parsePositiveInt(marker.Properties["interact_radius"])
		if !ok {
			return MapAnimalSpec{}, false
		}
		spec.Name = "wolf"
		spec.Rule = animals.NewOfferFoodRule(foodSteps)
		spec.FoodSteps = foodSteps
		spec.VisionRadius = vision
		spec.CalmHoldFrames = calm
		spec.InteractRadius = interact
		spec.ResetX, spec.ResetY = spec.X, spec.Y
		return spec, true
	case "cow", "horse", "goat":
		if ruleRaw != "call" {
			return MapAnimalSpec{}, false
		}
		steps := parseCallSteps(marker.Properties["call_steps"])
		if len(steps) == 0 {
			return MapAnimalSpec{}, false
		}
		awareness, ok := parsePositiveInt(marker.Properties["awareness_radius"])
		if !ok {
			return MapAnimalSpec{}, false
		}
		spook, ok := parsePositiveInt(marker.Properties["spook_radius"])
		if !ok || spook >= awareness {
			return MapAnimalSpec{}, false
		}
		interact, ok := parsePositiveInt(marker.Properties["interact_radius"])
		if !ok || interact <= spook || interact > awareness {
			return MapAnimalSpec{}, false
		}
		spec.Name = kind
		spec.Rule = puzzles.NewStepRule("call", steps...)
		spec.AwarenessRadius = awareness
		spec.SpookRadius = spook
		spec.InteractRadius = interact
		spec.ResetX, spec.ResetY = spec.X, spec.Y
		if rawX, okX := parseNonNegativeInt(marker.Properties["reset_x"]); okX {
			if rawY, okY := parseNonNegativeInt(marker.Properties["reset_y"]); okY {
				spec.ResetX, spec.ResetY = rawX, rawY
				spec.HasReset = true
			}
		}
		return spec, true
	default:
		return MapAnimalSpec{}, false
	}
}

func parseCallSteps(raw string) []string {
	var steps []string
	for _, part := range strings.Split(raw, ",") {
		step := strings.TrimSpace(part)
		if step != "" {
			steps = append(steps, step)
		}
	}
	return steps
}

func parsePositiveInt(raw string) (int, bool) {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value <= 0 {
		return 0, false
	}
	return value, true
}

func parseNonNegativeInt(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, false
	}
	return value, true
}
