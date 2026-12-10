# SPEC — 081-iso-character-archetype

## Package
`internal/kit/actors/isometric`

## Files

| File | Action |
|---|---|
| `internal/kit/actors/isometric/entity.go` | new — `IsoActorEntity` interface |
| `internal/kit/actors/isometric/isometric_character.go` | new — `IsoCharacter` struct + constructor |
| `internal/kit/actors/isometric/isometric_character_test.go` | new — tests |

## `entity.go`

```go
package isometric

import (
    "github.com/boilerplate/ebiten-template/internal/engine/entity/actors"
)

// IsoActorEntity is the genre contract for isometric actor entities.
// Extends ActorEntity with ScreenPosition for the iso projection.
type IsoActorEntity interface {
    actors.ActorEntity
    ScreenPosition() (sx, sy int)
}
```

## `isometric_character.go`

```go
type IsoCharacter struct {
    *actors.Character
    cfg isometric.IsoConfig
}

func NewIsoCharacter(
    ctx *app.AppContext,
    fsys fs.FS,
    stateMap map[string]animation.SpriteState,
    spriteData schemas.SpriteData,
    bodyRect *bodyphysics.Rect,
    blocker physicsmovement.PlayerMovementBlocker,
    cfg IsoConfig,
) (*IsoCharacter, error)
```

Construction (mirrors `NewBeatEmUpCharacter`):
```
s, err = sprites.GetSpritesFromAssets(fsys, spriteData.Assets, stateMap)
c = actors.NewCharacter(ctx, s, bodyRect)
builder.ApplyRenderOffsets(c, spriteData, stateMap)
ic = &IsoCharacter{Character: c, cfg: cfg}
c.SetMovementModel(physicsmovement.NewBeatEmUpMovementModel(blocker))
c.SetFaceDirection(spriteData.FacingDirection)
c.SetFrameRate(spriteData.FrameRate)
c.SetOwner(ic)
c.AddSkill(kitskills.NewIsoMovementSkill())
return ic, nil
```

```go
// ScreenPosition converts the body's current world position + altitude to
// screen coordinates using the stored IsoConfig.
func (c *IsoCharacter) ScreenPosition() (sx, sy int) {
    x, y := c.GetPositionMin()
    return c.cfg.WorldToScreen(x, y, c.Altitude())
}
```

## Test triples

### Constructor — non-nil result `[AC-1][AC-2]`
```
pre:  minimal fixtures (empty fsys, stateMap, spriteData, 8×8 bodyRect)
act:  NewIsoCharacter(nil, fsys, stateMap, spriteData, bodyRect, nil, DefaultIsoConfig())
post: err==nil; c!=nil; c.Character!=nil
```

### Movement model is BeatEmUp `[AC-3]`
```
pre:  same fixtures
act:  c.MovementModel()
post: type is *movement.BeatEmUpMovementModel
```

### IsoMovementSkill registered `[AC-4]`
```
pre:  same fixtures
act:  c.Skills()
post: len >= 1; at least one element is *kitskills.IsoMovementSkill
```

### ScreenPosition delegates to IsoConfig `[AC-5]`
```
pre:  c constructed with DefaultIsoConfig(); body at world (0,0), altitude=0
act:  sx, sy = c.ScreenPosition()
post: sx == 0, sy == 0   (origin maps to origin)
```

### IsoActorEntity satisfied `[AC-6]`
```
pre:  compile-time interface check
act:  var _ IsoActorEntity = (*IsoCharacter)(nil)
post: compiles
```

## Post-conditions
- No import of `internal/game` anywhere in `kit/actors/isometric`
- `go test ./internal/kit/actors/isometric/...` exits 0
