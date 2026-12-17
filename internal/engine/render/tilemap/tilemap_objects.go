package tilemap

import "fmt"

const (
	// ExitsLayerName is the Tiled object layer holding world-routing exits.
	ExitsLayerName = "Exits"
	// SpawnPointsLayerName is the Tiled object layer holding named spawn markers.
	SpawnPointsLayerName = "SpawnPoints"
	// LandmarksLayerName is the Tiled object layer holding non-interactive landmarks.
	LandmarksLayerName = "Landmarks"
)

// Exit is one world-routing exit parsed from the Tiled Exits object layer.
// Positions are in engine world pixels (projection-ready world space).
type Exit struct {
	ID             string
	Name           string
	X              int
	Y              int
	Width          int
	Height         int
	TargetLocation string
	TargetSpawn    string
	PromptLabel    string
}

// SpawnPoint is one named spawn marker parsed from the Tiled SpawnPoints object
// layer. Positions are world-space ground points, like PlayerStart.
type SpawnPoint struct {
	ID   string
	Name string
	X    int
	Y    int
}

// Landmark is a non-interactive placeholder marker parsed from the Tiled
// Landmarks object layer (for example the hub house landmark).
type Landmark struct {
	ID     string
	Name   string
	Type   string
	X      int
	Y      int
	Width  int
	Height int
}

// GetExits parses all Exits object layers in map order. Visibility is ignored
// because object layers are often hidden in Tiled for authoring convenience.
func (t *Tilemap) GetExits() []*Exit {
	if t == nil {
		return nil
	}
	var result []*Exit
	seen := make(map[string]bool)
	count := 0
	for _, layer := range t.Layers {
		if layer == nil || layer.Name != ExitsLayerName {
			continue
		}
		for _, obj := range layer.Objects {
			if obj == nil {
				continue
			}
			wx, wy, ww, wh := t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)
			id := firstProperty(obj, "exit_id", "body_id")
			if id == "" {
				id = obj.Name
			}
			if id == "" {
				id = fmt.Sprintf("exit_%d", count)
			}
			if seen[id] {
				id = fmt.Sprintf("%s_%d", id, count)
			}
			seen[id] = true
			count++

			result = append(result, &Exit{
				ID:             id,
				Name:           obj.Name,
				X:              wx,
				Y:              wy,
				Width:          ww,
				Height:         wh,
				TargetLocation: firstProperty(obj, "target_location", "target", "location"),
				TargetSpawn:    firstProperty(obj, "target_spawn", "spawn"),
				PromptLabel:    firstProperty(obj, "prompt_label", "prompt"),
			})
		}
	}
	return result
}

// GetSpawnPoints parses all SpawnPoints object layers in map order. Visibility
// is ignored so hidden authoring layers still work.
func (t *Tilemap) GetSpawnPoints() []*SpawnPoint {
	if t == nil {
		return nil
	}
	var result []*SpawnPoint
	seen := make(map[string]bool)
	count := 0
	for _, layer := range t.Layers {
		if layer == nil || layer.Name != SpawnPointsLayerName {
			continue
		}
		for _, obj := range layer.Objects {
			if obj == nil {
				continue
			}
			x, y := t.objectToWorldPoint(obj.X, obj.Y)
			id := firstProperty(obj, "spawn_id", "body_id")
			if id == "" {
				id = obj.Name
			}
			if id == "" {
				id = fmt.Sprintf("spawn_%d", count)
			}
			if seen[id] {
				id = fmt.Sprintf("%s_%d", id, count)
			}
			seen[id] = true
			count++

			result = append(result, &SpawnPoint{
				ID:   id,
				Name: obj.Name,
				X:    x,
				Y:    y,
			})
		}
	}
	return result
}

// FindSpawnPoint returns the named spawn marker, if it exists.
func (t *Tilemap) FindSpawnPoint(name string) (*SpawnPoint, bool) {
	if name == "" {
		return nil, false
	}
	for _, sp := range t.GetSpawnPoints() {
		if sp != nil && sp.ID == name {
			return sp, true
		}
	}
	return nil, false
}

// GetSpawnPoint returns the named spawn marker's world-space position.
func (t *Tilemap) GetSpawnPoint(name string) (x, y int, found bool) {
	sp, ok := t.FindSpawnPoint(name)
	if !ok {
		return 0, 0, false
	}
	return sp.X, sp.Y, true
}

// HasSpawnPoint reports whether the map has a named spawn marker.
func (t *Tilemap) HasSpawnPoint(name string) bool {
	_, ok := t.FindSpawnPoint(name)
	return ok
}

// GetLandmarks parses all Landmarks object layers. Landmarks are non-interactive
// placeholder markers; this story defines no save, interior or time-travel
// behaviour for them.
func (t *Tilemap) GetLandmarks() []*Landmark {
	if t == nil {
		return nil
	}
	var result []*Landmark
	seen := make(map[string]bool)
	count := 0
	for _, layer := range t.Layers {
		if layer == nil || layer.Name != LandmarksLayerName {
			continue
		}
		for _, obj := range layer.Objects {
			if obj == nil {
				continue
			}
			wx, wy, ww, wh := t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)
			id := firstProperty(obj, "landmark_id", "body_id")
			if id == "" {
				id = obj.Name
			}
			if id == "" {
				id = fmt.Sprintf("landmark_%d", count)
			}
			if seen[id] {
				id = fmt.Sprintf("%s_%d", id, count)
			}
			seen[id] = true
			count++

			landmarkType := firstProperty(obj, "landmark_type", "type")
			if landmarkType == "" {
				landmarkType = obj.Type
			}
			result = append(result, &Landmark{
				ID:     id,
				Name:   obj.Name,
				Type:   landmarkType,
				X:      wx,
				Y:      wy,
				Width:  ww,
				Height: wh,
			})
		}
	}
	return result
}

func firstProperty(obj *Obstacle, names ...string) string {
	if obj == nil {
		return ""
	}
	for _, want := range names {
		for _, p := range obj.Properties {
			if p.Name == want && p.Value != "" {
				return p.Value
			}
		}
	}
	return ""
}
