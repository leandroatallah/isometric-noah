# Story 081 — Isometric Character Archetype

**Epic:** Isometric Genre
**Status:** backlog
**Depends on:** 078-iso-coordinate-math, 080-iso-movement-skill

## Goal

Create `kit/actors/isometric/IsoCharacter` — the isometric equivalent of
`BeatEmUpCharacter`. It wires `IsoMovementSkill` + `BeatEmUpMovementModel` and
exposes a `ScreenPosition()` method that projects world position through `IsoConfig`.

## Deliverables

### `internal/kit/actors/isometric/isometric_character.go`

```go
type IsoCharacter struct {
    *actors.Character
    isoConfig isometric.IsoConfig
}

func NewIsoCharacter(
    ctx *app.AppContext,
    fsys fs.FS,
    stateMap map[string]animation.SpriteState,
    spriteData schemas.SpriteData,
    bodyRect *bodyphysics.Rect,
    blocker movement.PlayerMovementBlocker,
    cfg isometric.IsoConfig,
) (*IsoCharacter, error)

// ScreenPosition returns where this entity should be drawn on screen,
// derived from world position + altitude via the iso projection.
func (c *IsoCharacter) ScreenPosition() (sx, sy int)
```

Construction follows `NewBeatEmUpCharacter` exactly, replacing
`EightDirectionalMovementSkill` with `IsoMovementSkill`.

### `internal/kit/actors/isometric/entity.go`

```go
// IsoActorEntity is the interface the iso scene requires from an isometric actor.
type IsoActorEntity interface {
    body.Collidable
    body.Drawable
    ScreenPosition() (sx, sy int)
    State() actors.ActorStateEnum
    GetCharacter() *actors.Character
    Update(body.BodiesSpace) error
}
```

### `internal/kit/actors/isometric/isometric_character_test.go`

- `NewIsoCharacter` constructs without error given valid sprite data
- `ScreenPosition()` returns `isoConfig.WorldToScreen(wx, wy, altitude)` — verify
  by setting a known world position and checking screen coordinates

## Acceptance Criteria

- [ ] `IsoCharacter` compiles and satisfies `IsoActorEntity`
- [ ] `ScreenPosition()` delegates to `IsoConfig.WorldToScreen` correctly
- [ ] `BeatEmUpMovementModel` is used for physics (reuse, not duplicate)
- [ ] `IsoMovementSkill` is registered on the character's skill set
- [ ] Constructor follows same pattern as `NewBeatEmUpCharacter`
- [ ] Tests pass: `go test ./internal/kit/actors/isometric/...`

## Notes

- Do not add iso-specific rendering logic to `actors.Character` — keep the engine
  layer clean. All iso projection stays in `kit/actors/isometric`.
- Shadow rendering: the existing `kit/render/shadow` works at world coordinates.
  The scene is responsible for converting shadow position to screen space via
  `IsoConfig.WorldToScreen(wx, groundY, 0)` before drawing.
