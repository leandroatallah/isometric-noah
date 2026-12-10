# 081-iso-character-archetype

## As a...
A game developer building an isometric game with this framework,

## I want...
A `IsoCharacter` archetype in `kit/actors/isometric` that wraps the engine's
`actors.Character` with `IsoMovementSkill` + `BeatEmUpMovementModel` and exposes
a `ScreenPosition()` method,

## So that...
The isometric scene can place each actor on screen via the diamond projection
without caring about the internal world coordinates.

## Acceptance Criteria
- [ ] `NewIsoCharacter(ctx, fsys, stateMap, spriteData, bodyRect, blocker, cfg)` constructs without error given minimal sprite data
- [ ] `IsoCharacter` embeds `*actors.Character`
- [ ] `IsoCharacter` owns a `BeatEmUpMovementModel` (not TopDown or Platform)
- [ ] `IsoCharacter` has `IsoMovementSkill` registered in its skill set
- [ ] `ScreenPosition()` returns `isoConfig.WorldToScreen(wx, wy, altitude)` derived from the body position
- [ ] `IsoActorEntity` interface is defined and `*IsoCharacter` satisfies it
- [ ] All tests pass: `go test ./internal/kit/actors/isometric/...`
