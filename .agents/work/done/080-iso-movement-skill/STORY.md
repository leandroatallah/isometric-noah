# Story 080 — Isometric Movement Skill

**Epic:** Isometric Genre
**Status:** backlog
**Depends on:** 078-iso-coordinate-math

## Goal

Create `IsoMovementSkill` in `kit/skills/isometric_move.go`. It reads WASD input
and translates it into world XY acceleration so that visual movement follows the
projected diamond axes. Physics delegation is entirely to the existing
`BeatEmUpMovementModel`.

## WASD → World Axis Mapping

In a classic diamond-grid iso view (W = up-right visually):

```
Key  Visual direction    World XY delta
W    up-right            wx--, wy--
S    down-left           wx++, wy++
A    up-left             wx--, wy++
D    down-right          wx++, wy--
```

Diagonals (e.g. W+D) combine to `wx=0, wy--` (straight up visually). The existing
`smoothDiagonalMovement` in `movement` already handles the magnitude normalization,
so `IsoMovementSkill` just sets acceleration axes.

## Deliverables

### `internal/kit/skills/isometric_move.go`

```go
type IsoMovementSkill struct {
    blocker movement.PlayerMovementBlocker
}

func NewIsoMovementSkill(blocker movement.PlayerMovementBlocker) *IsoMovementSkill

// Update reads WASD and calls body.OnMoveLeft/Right/Up/Down accordingly.
// Called once per frame before the movement model runs.
func (s *IsoMovementSkill) Update(b body.MovableCollidable)
```

No `IsoConfig` needed here — the visual projection is irrelevant to movement.
The model moves in world XY; the scene handles converting world position to screen
for rendering.

### `internal/kit/skills/isometric_move_test.go`

Table-driven tests (use existing mock pattern from `kit/skills/`):
- W pressed → body acceleration set to `(-speed, -speed)` before normalization
- S pressed → `(+speed, +speed)`
- A pressed → `(-speed, +speed)`
- D pressed → `(+speed, -speed)`
- W+D pressed → `(0, -speed)` (diagonal cancel on X)
- No keys → acceleration stays zero
- Movement blocked → no acceleration applied

## Acceptance Criteria

- [ ] Each WASD key produces the correct world XY acceleration
- [ ] Diagonal combinations normalize correctly (uses existing `smoothDiagonalMovement`)
- [ ] Movement blocker interface is respected
- [ ] No direct input polling in tests (inject `InputSource` interface or use the
      existing `input.Commands` mock pattern)
- [ ] All tests pass: `go test ./internal/kit/skills/...`

## Notes

- The skill's `Update` signature matches the `engine/skill.Skill` interface so it
  can be registered via `SkillSet` like all other skills.
- Facing direction: when moving, call `body.CheckMovementDirectionX()` consistent
  with other movement models. The iso visual facing (NE/NW/SE/SW) can be added
  later as a separate story.
