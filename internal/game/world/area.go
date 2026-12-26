package world

import "github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"

// LocationForCameraArea maps a combined-map camera area ID to its location.
func LocationForCameraArea(id string) (Location, bool) {
	switch id {
	case "farm":
		return LocationHub, true
	case "forest":
		return LocationForest, true
	case "ark_site":
		return LocationArkSite, true
	default:
		return "", false
	}
}

// LocationAt resolves the location of a world point from the camera area that
// contains it, falling back on single-area maps.
func LocationAt(tm *tilemap.Tilemap, x, y int, fallback Location) Location {
	if tm == nil {
		return fallback
	}
	for _, area := range tm.GetCameraAreas() {
		if x < area.X || x >= area.X+area.Width || y < area.Y || y >= area.Y+area.Height {
			continue
		}
		if loc, ok := LocationForCameraArea(area.ID); ok {
			return loc
		}
	}
	return fallback
}
