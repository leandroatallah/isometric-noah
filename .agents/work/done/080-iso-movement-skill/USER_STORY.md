# 080-iso-movement-skill

## As a...
A game developer building an isometric character,

## I want...
A `IsoMovementSkill` that reads WASD input and applies acceleration along the correct isometric world axes,

## So that...
The player moves in the visually expected direction on a diamond-grid map — W for northeast, S for southwest, A for northwest, D for southeast.

## Acceptance Criteria
- [ ] W pressed → `OnMoveLeft` + `OnMoveUp` (world wx--, wy--)
- [ ] S pressed → `OnMoveRight` + `OnMoveDown` (world wx++, wy++)
- [ ] A pressed → `OnMoveLeft` + `OnMoveDown` (world wx--, wy++)
- [ ] D pressed → `OnMoveRight` + `OnMoveUp` (world wx++, wy--)
- [ ] W+D (diagonal) → only `OnMoveUp` + `OnMoveRight` with no X cancel issue (wy cancels via left+right)
- [ ] Movement blocker interface returns true → no acceleration applied
- [ ] `Immobile()` → velocity and acceleration zeroed
- [ ] Constructor `NewIsoMovementSkill()` returns instance in `StateReady`
- [ ] All tests pass: `go test ./internal/kit/skills/...`
