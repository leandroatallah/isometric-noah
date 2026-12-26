# 107-deep-forest-travel

## As a...
Player

## I want...
To travel from the first forest to a deep forest with harder animals, and to come back to the same spot with my companion.

## So that...
The world grows past the starting animals, and each forest has its own difficulty.

## Acceptance Criteria

### Location
- [ ] The deep forest is its own location, backed by the existing `noah-forest.tmj` map. The first forest stays an area of the farm map.
- [ ] The "finish the dog tutorial first" rule applies only to the first forest. The wolf appears in the deep forest in a new session, including after an F2 jump.
- [ ] The F2 menu shows the map as "Deep Forest".

### Travel
- [ ] The farm map has one exit to the deep forest, on the east side of the first forest past the goat. It works on `E` with a prompt, like the other exits.
- [ ] The deep forest exit returns Noah to a spawn point beside that entrance, in the first forest.
- [ ] The active companion or mount stays with Noah in both directions.
- [ ] Returning to the first forest does not count as arriving at the farm: no animal goes home, and there is no homecoming dialogue. That happens when Noah walks into the farm area.
- [ ] When the farm map loads, the current location comes from the area Noah spawns in, not only from the phase. A new game and a return from the Ark site still start at the farm.
- [ ] After Noah returns through the first forest and walks to the farm, the farm animals and villagers are there, with no duplicates.
- [ ] The deep forest exit has no "Ride the cow home" lock. The cow return rule on the farm map does not change.

### Animals
- [ ] The first forest has the dog, cow, goat, and horse. Add the horse marker to the farm map on a valid floor tile.
- [ ] The deep forest has only the wolf. Remove its dog, cow, goat, and horse markers.
- [ ] No animal ID appears in more than one map. Add a test.

### Tests
- [ ] Add tests for the round trip with a companion, a round trip with a mount, area-based arrival, and the tutorial rule per location.
- [ ] Update map tests that expect no exits on the farm map, three farm map animals, or five deep forest animals.
- [ ] Dog tutorial, cow return, and Ark flows stay green.

## Notes
Lane: medium. Build after `106`. The entrance stays open until `104` adds the brambles.

- Arrival: `syncSessionLocation`, `initSceneActors`, and `syncCombinedArea` in `internal/game/scenes/phases/isometric/scene.go`. Loading the farm map always calls `HomeAtFarm` today.
- Story `105-debug-checkpoints` (branch of the same name) also adds area-based arrival on the farm map. Check whether it is merged first, and reuse it instead of building it twice.
- Villagers spawn by current location (`villagers.go`), so arriving in the forest area would skip the farm villagers.
- Location mapping: `PhaseIDForLocation` and `LocationForPhaseID` in `internal/game/world/session.go`.
- This replaces the "no new species markers" rule in `098` sections 1 and 8 (approved 2026-12-26).

Playtest: activate the goat at the farm, enter the deep forest, and come back. The goat must still follow Noah beside the entrance.
