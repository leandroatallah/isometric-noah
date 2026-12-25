package tilemap

import (
	"fmt"
	"strings"
)

// ExitPoint is one Tiled Exits object converted to world-space coordinates.
// X and Y are the center of the authored object rect in world space; point
// objects (zero width/height) keep their marker position. Width and Height are
// the authored rect dimensions in world units, or zero for point objects.
type ExitPoint struct {
	ID                  string
	TargetLocation      string
	TargetSpawn         string
	Prompt              string
	LockedPrompt        string
	RequiresArkComplete bool
	X, Y                int
	Width, Height       int
}

// CameraArea is one Tiled camera area rectangle in world space.
type CameraArea struct {
	ID            string
	X, Y          int
	Width, Height int
}

// SpawnPoint is one named Tiled SpawnPoints marker in world space.
type SpawnPoint struct {
	Name string
	X, Y int
}

// LandmarkPoint is one Tiled Landmarks object rect in world space.
type LandmarkPoint struct {
	ID         string
	Type       string
	X, Y       int
	Width      int
	Height     int
	Properties map[string]string
}

// MarkerPoint is a generic Tiled marker object with all authored string
// properties preserved. Game-layer code interprets the properties.
type MarkerPoint struct {
	ID         string
	X, Y       int
	Width      int
	Height     int
	Properties map[string]string
}

// objectProperty returns the string value of the named property, or "".
func objectProperty(obj *Obstacle, name string) string {
	if obj == nil {
		return ""
	}
	for _, p := range obj.Properties {
		if p.Name == name {
			return p.Value
		}
	}
	return ""
}

func parseBoolProp(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1":
		return true
	default:
		return false
	}
}

// objectLayer returns an object layer by name regardless of visibility.
// Hidden Tiled layers are still authoritative gameplay data; visibility is
// only a presentation concern.
func (t *Tilemap) objectLayer(name string) (*Layer, bool) {
	if t == nil {
		return nil, false
	}
	for _, layer := range t.Layers {
		if layer == nil {
			continue
		}
		if layer.Name == name && layer.Type == "objectgroup" {
			return layer, true
		}
	}
	return nil, false
}

// GetExits parses the Exits object layer into world-space exit points.
func (t *Tilemap) GetExits() []ExitPoint {
	layer, ok := t.objectLayer("Exits")
	if !ok {
		return nil
	}
	res := make([]ExitPoint, 0, len(layer.Objects))
	for _, obj := range layer.Objects {
		if obj == nil {
			continue
		}
		id := objectProperty(obj, "body_id")
		if id == "" {
			id = obj.Name
		}
		if id == "" {
			id = fmt.Sprintf("exit_%d", obj.Id)
		}
		x, y, w, h := t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)
		if w > 0 && h > 0 {
			x += w / 2
			y += h / 2
		}
		res = append(res, ExitPoint{
			ID:                  id,
			TargetLocation:      objectProperty(obj, "target_location"),
			TargetSpawn:         objectProperty(obj, "target_spawn"),
			Prompt:              objectProperty(obj, "prompt"),
			LockedPrompt:        objectProperty(obj, "locked_prompt"),
			RequiresArkComplete: parseBoolProp(objectProperty(obj, "requires_ark_complete")),
			X:                   x,
			Y:                   y,
			Width:               w,
			Height:              h,
		})
	}
	return res
}

// GetCameraAreas parses the CameraAreas object layer into world-space
// rectangles. When the layer is absent it falls back to rectangular objects on
// the legacy Camera layer. Point objects and degenerate rects are skipped.
func (t *Tilemap) GetCameraAreas() []CameraArea {
	layer, ok := t.objectLayer("CameraAreas")
	if !ok {
		layer, ok = t.objectLayer("Camera")
	}
	if !ok {
		return nil
	}
	res := make([]CameraArea, 0, len(layer.Objects))
	for i, obj := range layer.Objects {
		if obj == nil || obj.Width <= 0 || obj.Height <= 0 {
			continue
		}
		id := objectProperty(obj, "body_id")
		if id == "" {
			id = obj.Name
		}
		if id == "" {
			id = fmt.Sprintf("camera_area_%d", i)
		}
		x, y, w, h := t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)
		if w <= 0 || h <= 0 {
			continue
		}
		res = append(res, CameraArea{ID: id, X: x, Y: y, Width: w, Height: h})
	}
	return res
}

// GetSpawnPoints parses the SpawnPoints object layer into named world markers.
func (t *Tilemap) GetSpawnPoints() []SpawnPoint {
	layer, ok := t.objectLayer("SpawnPoints")
	if !ok {
		return nil
	}
	res := make([]SpawnPoint, 0, len(layer.Objects))
	for _, obj := range layer.Objects {
		if obj == nil {
			continue
		}
		name := objectProperty(obj, "spawn_id")
		if name == "" {
			name = obj.Name
		}
		if name == "" {
			continue
		}
		x, y := t.objectToWorldPoint(obj.X, obj.Y)
		res = append(res, SpawnPoint{Name: name, X: x, Y: y})
	}
	return res
}

// GetSpawnPointPosition resolves a named SpawnPoints marker.
func (t *Tilemap) GetSpawnPointPosition(name string) (x, y int, ok bool) {
	if t == nil || name == "" {
		return 0, 0, false
	}
	for _, sp := range t.GetSpawnPoints() {
		if sp.Name == name {
			return sp.X, sp.Y, true
		}
	}
	return 0, 0, false
}

// HasSpawnPoint reports whether a named SpawnPoints marker exists.
func (t *Tilemap) HasSpawnPoint(name string) bool {
	_, _, ok := t.GetSpawnPointPosition(name)
	return ok
}

// ResolveSpawnPosition returns the named marker when present, otherwise the
// map's PlayerStart. It reports false when neither resolves.
func (t *Tilemap) ResolveSpawnPosition(name string) (x, y int, ok bool) {
	if t == nil {
		return 0, 0, false
	}
	if name != "" {
		if sx, sy, found := t.GetSpawnPointPosition(name); found {
			return sx, sy, true
		}
	}
	return t.GetPlayerStartPosition()
}

// GetLandmarks parses the Landmarks object layer into world-space rects.
func (t *Tilemap) GetLandmarks() []LandmarkPoint {
	layer, ok := t.objectLayer("Landmarks")
	if !ok {
		return nil
	}
	res := make([]LandmarkPoint, 0, len(layer.Objects))
	for _, obj := range layer.Objects {
		if obj == nil {
			continue
		}
		id := objectProperty(obj, "body_id")
		if id == "" {
			id = obj.Name
		}
		if id == "" {
			id = fmt.Sprintf("landmark_%d", obj.Id)
		}
		lmType := objectProperty(obj, "landmark_type")
		if lmType == "" {
			lmType = obj.Type
		}
		if lmType == "" {
			lmType = obj.Name
		}
		x, y, w, h := t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)
		props := make(map[string]string, len(obj.Properties))
		for _, p := range obj.Properties {
			props[p.Name] = p.Value
		}
		res = append(res, LandmarkPoint{
			ID:         id,
			Type:       lmType,
			X:          x,
			Y:          y,
			Width:      w,
			Height:     h,
			Properties: props,
		})
	}
	return res
}

// GetAnimals parses the Animals object layer into generic world-space markers.
func (t *Tilemap) GetAnimals() []MarkerPoint {
	return t.getMarkerPoints("Animals")
}

// GetPuzzles parses the Puzzles object layer into generic world-space markers.
func (t *Tilemap) GetPuzzles() []MarkerPoint {
	return t.getMarkerPoints("Puzzles")
}

// GetNpcSpawnPoints parses the NpcSpawns object layer into allowed random NPC
// spawn markers. Maps without the layer return nil, so they spawn no random
// NPCs.
func (t *Tilemap) GetNpcSpawnPoints() []MarkerPoint {
	return t.getMarkerPoints("NpcSpawns")
}

func (t *Tilemap) getMarkerPoints(layerName string) []MarkerPoint {
	layer, ok := t.objectLayer(layerName)
	if !ok {
		return nil
	}
	prefix := strings.ToLower(layerName)
	res := make([]MarkerPoint, 0, len(layer.Objects))
	for _, obj := range layer.Objects {
		if obj == nil {
			continue
		}
		id := objectProperty(obj, "body_id")
		if id == "" {
			id = obj.Name
		}
		if id == "" {
			id = fmt.Sprintf("%s_%d", prefix, obj.Id)
		}
		x, y, w, h := t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)
		if w < 0 {
			w = 0
		}
		if h < 0 {
			h = 0
		}
		if w > 0 && h > 0 {
			x += w / 2
			y += h / 2
		}
		props := make(map[string]string, len(obj.Properties))
		for _, p := range obj.Properties {
			props[p.Name] = p.Value
		}
		res = append(res, MarkerPoint{
			ID:         id,
			X:          x,
			Y:          y,
			Width:      w,
			Height:     h,
			Properties: props,
		})
	}
	return res
}
