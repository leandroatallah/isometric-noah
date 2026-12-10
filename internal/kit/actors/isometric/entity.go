// Package isometric provides the isometric character archetype for the kit layer.
// It wires IsoMovementSkill and BeatEmUpMovementModel together and exposes a
// ScreenPosition method so scenes can place actors using the diamond projection.
package isometric

import (
	"github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
)

// IsoActorEntity is the genre contract for isometric actor entities.
// It extends the engine's ActorEntity with ScreenPosition so the scene can
// project each entity onto the diamond-grid screen space.
type IsoActorEntity interface {
	actors.ActorEntity
	ScreenPosition() (sx, sy int)
}
