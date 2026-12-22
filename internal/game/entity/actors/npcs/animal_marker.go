package gamenpcs

import (
	"strconv"
	"strings"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
)

// MapAnimalSpec is the gameplay configuration parsed from one Tiled Animals
// marker. Invalid or incomplete markers return ok=false so map loading can
// skip them without breaking scene start.
type MapAnimalSpec struct {
	ID           string
	Location     string
	Kind         string
	Behaviour    animals.Behaviour
	Use          animals.UseKind
	Rule         animals.TamingRule
	WanderRadius float64
	X, Y         int
}

// ParseMapAnimalMarker converts a Tiled Animals marker's string properties
// into a MapAnimalSpec. Supported schema:
//
//	body_id=<marker.ID>       (required)
//	animal_type=DOG           (case-insensitive)
//	behaviour=docile          (core parser; unknown defaults docile)
//	use=companion             (none|companion|mount)
//	taming_rule=automatic     (automatic only)
//	wander_radius=96          (positive world pixels)
func ParseMapAnimalMarker(marker tilemap.MarkerPoint, location string) (MapAnimalSpec, bool) {
	id := strings.TrimSpace(marker.ID)
	if id == "" || marker.Properties == nil {
		return MapAnimalSpec{}, false
	}

	kind := strings.ToLower(strings.TrimSpace(marker.Properties["animal_type"]))
	if kind != "dog" {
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

	return MapAnimalSpec{
		ID:           id,
		Location:     location,
		Kind:         kind,
		Behaviour:    animals.ParseBehaviour(marker.Properties["behaviour"]),
		Use:          use,
		Rule:         animals.NewAutomaticRule(),
		WanderRadius: float64(radius),
		X:            marker.X,
		Y:            marker.Y,
	}, true
}
