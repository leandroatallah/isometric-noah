package tilemap

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
)

type LayerNameID int

const (
	ObstaclesLayer LayerNameID = iota
	CollisionLayer
	EnemiesLayer
	ItemsLayer
	PlayerStartLayer
	EndpointLayer
)

// Immutable lookup table: read-only after init
//
//nolint:gochecknoglobals
var LayerNameMap = map[string]LayerNameID{
	"Obstacles":   ObstaclesLayer,
	"Collision":   CollisionLayer,
	"Enemies":     EnemiesLayer,
	"Items":       ItemsLayer,
	"PlayerStart": PlayerStartLayer,
	"Endpoint":    EndpointLayer,
}

// isObstacleLayer reports whether a layer name marks blocking cells. Both the
// legacy "Obstacles" convention and the more common Tiled "Collision" name are
// accepted, case-insensitively.
func isObstacleLayer(name string) bool {
	name = strings.ToLower(name)
	return strings.Contains(name, "obstacle") || strings.Contains(name, "collision")
}

func isEndpointLayer(name string) bool {
	return strings.Contains(strings.ToLower(name), "endpoint")
}

func (t *Tilemap) CreateCollisionBodies(space body.BodiesSpace, endpointTriggerFactory func(id string) body.Touchable) {
	foundEndpoint := false
	foundObstacles := false

	eventCount := 0
	for _, layer := range t.Layers {
		isEndpoint := isEndpointLayer(layer.Name)
		isObstacles := isObstacleLayer(layer.Name)

		// Collision layers are commonly hidden in Tiled so they do not render;
		// visibility is a presentation concern and must not disable physics.
		if !layer.Visible && !isObstacles {
			continue
		}

		if isEndpoint {
			foundEndpoint = true
			if layer.Type == "tilelayer" {
				for i, tileID := range layer.Data {
					if tileID == 0 {
						continue
					}

					// Calculate the x and y coordinates of the tile
					x := (i % layer.Width) * t.Tilewidth
					y := (i / layer.Width) * t.Tileheight

					rect := bodyphysics.NewRect(x, y, t.Tilewidth, t.Tileheight)
					obstacle := bodyphysics.NewObstacleRect(rect)
					obstacle.SetPosition(x, y)
					// Generate a unique ID for the obstacle based on its position
					id := fmt.Sprintf("ENDPOINT_%d_%d", x, y)
					obstacle.SetID(id)
					obstacle.AddCollisionBodies()
					obstacle.SetIsObstructive(false)
					if endpointTriggerFactory != nil {
						obstacle.SetTouchable(endpointTriggerFactory(id))
					}
					space.AddBody(obstacle)
				}
			} else {
				for _, obj := range layer.Objects {
					obstacle := t.NewObstacleRect(obj, "Endpoint", false)

					// Get event type (e.g., "SPIKE", "CUTSCENE"), event_id and cutscene_id
					var eventType string
					var eventID string
					var cutsceneID string
					for _, p := range obj.Properties {
						switch p.Name {
						case "event_type":
							eventType = p.Value
						case "event_id":
							eventID = p.Value
						case "cutscene_id":
							cutsceneID = p.Value
						}
					}

					// Use event_type if available, otherwise use event_id.
					// If this endpoint is a cutscene trigger, surface the cutscene id
					// so the scene can map it to a sequence file.
					triggerID := eventType
					if triggerID == "" {
						triggerID = eventID
					}
					if triggerID == "CUTSCENE" && cutsceneID != "" {
						triggerID = cutsceneID
					}
					if triggerID == "" {
						triggerID = fmt.Sprintf("EVENT_%d", eventCount)
						eventCount++
					}

					// Set unique body ID using object's unique ID
					obstacle.SetID(fmt.Sprintf("Endpoint_%d", obj.Id))

					if endpointTriggerFactory != nil {
						obstacle.SetTouchable(endpointTriggerFactory(triggerID))
					}
					space.AddBody(obstacle)
				}
			}
		}

		if isObstacles {
			foundObstacles = true
			if layer.Type == "tilelayer" {
				for i, tileID := range layer.Data {
					if tileID == 0 {
						continue
					}

					// Calculate the x and y coordinates of the tile
					x := (i % layer.Width) * t.Tilewidth
					y := (i / layer.Width) * t.Tileheight

					rect := bodyphysics.NewRect(x, y, t.Tilewidth, t.Tileheight)
					obstacle := bodyphysics.NewObstacleRect(rect)
					obstacle.SetPosition(x, y)
					// Generate a unique ID for the obstacle based on its position
					obstacle.SetID(fmt.Sprintf("OBSTACLE_%d_%d", x, y))
					obstacle.AddCollisionBodies()
					obstacle.SetIsObstructive(true)
					space.AddBody(obstacle)
				}
			} else {
				for _, obj := range layer.Objects {
					obstacle := t.NewObstacleRect(obj, "OBSTACLE", true)
					space.AddBody(obstacle)
				}
			}
		}
	}

	if !foundEndpoint {
		log.Printf("Endpoint layer not found in tilemap")
	}

	if !foundObstacles {
		log.Printf("Obstacles layer not found in tilemap")
	}
}

func (t *Tilemap) NewObstacleRect(obj *Obstacle, prefix string, isObstructive bool) *bodyphysics.ObstacleRect {
	x, y := t.objectToWorldPoint(obj.X, obj.Y)
	width, height := int(math.Round(obj.Width)), int(math.Round(obj.Height))
	if obj.Gid == 0 {
		// Plain rectangle objects store their size in Tiled's isometric pixel
		// grid, so the width needs the same X scaling as the position. Tile
		// objects already carry their image size in screen pixels.
		_, _, width, _ = t.objectToWorldRect(obj.X, obj.Y, obj.Width, obj.Height)
	}

	rect := bodyphysics.NewRect(x, y, width, height)
	o := bodyphysics.NewObstacleRect(rect)
	o.SetPosition(x, y)
	var id string
	for _, p := range obj.Properties {
		if p.Name == "body_id" {
			id = p.Value
			break
		}
	}
	if id == "" {
		// The physics space keys bodies by ID, so every obstacle needs a
		// distinct one. Tiled object IDs are unique per map; fall back to the
		// converted position for hand-built maps without IDs.
		if obj.Id != 0 {
			id = fmt.Sprintf("%d", obj.Id)
		} else {
			id = fmt.Sprintf("%d_%d", x, y)
		}
	}
	o.SetID(fmt.Sprintf("%v_%v", prefix, id))
	o.AddCollisionBodies()
	o.SetIsObstructive(isObstructive)
	return o
}
