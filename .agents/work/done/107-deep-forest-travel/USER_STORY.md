# 107-deep-forest-travel

## As a...
Player

## I want...
To travel from the first forest to a deep forest with harder animals, and to come back to the same spot with my companion.

## So that...
The world grows past the starting animals, and each forest has its own difficulty.

## Acceptance Criteria

### Location
- [x] The deep forest is its own location, backed by the existing `noah-forest.tmj` map. The first forest stays an area of the farm map.
- [x] A new `deep_forest` location maps to `noah-forest.tmj`. The `forest` location now leads to the farm map.
- [x] The "finish the dog tutorial first" rule applies only to the first forest. The wolf appears in the deep forest in a new session, including after an F2 jump.
- [x] The F2 menu shows the map as "Deep Forest".

### Travel
- [x] The farm map has one exit to the deep forest, on the east side of the first forest past the goat. It works on `E` with a prompt, like the other exits.
- [x] The entrance does not require a finished Ark.
- [x] The entrance and the return point sit on clear, reachable floor, outside trees and obstacles, with room for the brambles from `104`.
- [x] The deep forest exit returns Noah to a spawn point beside that entrance, in the first forest.
- [x] The active companion or mount stays with Noah in both directions.
- [x] Returning to the first forest does not count as arriving at the farm: no animal goes home, and there is no homecoming dialogue. That happens when Noah walks into the farm area.
- [x] Keep the area-based arrival from `105`: when the farm map loads, the current location comes from the area Noah spawns in. A new game and a return from the Ark site still start at the farm.
- [x] After Noah returns through the first forest and walks to the farm, the farm animals and villagers are there, with no duplicates.
- [x] The deep forest exit has no "Ride the cow home" lock. Remove the unused lock code and the locked prompt from `noah-forest.tmj`. Walking into the farm area without riding a captured cow still resets it.

### Animals
- [x] The first forest has the dog, cow, goat, and horse. Add the horse marker to the farm map on a valid floor tile.
- [x] The deep forest has only the wolf. Remove its dog, cow, goat, and horse markers.
- [x] No animal ID appears in more than one map. Add a test.
- [x] A captured wolf stays captured when Noah leaves the deep forest and re-enters before visiting the farm. It is not hostile, and it still goes home when Noah walks into the farm area.
- [x] The wolf keeps its food steps when Noah leaves and re-enters.

### Checkpoints
- [x] `checkpoints.json` accepts `deep_forest` as a map name, and the Wolf checkpoint uses it. Remove the `forest` map name, because the first forest is part of `farm`.
- [x] Update the checkpoint tests and `.agents/skills/checkpoint/SKILL.md`.

### Tests
- [x] Add tests for the round trip with a companion, a round trip with a mount, area-based arrival, villagers after a forest arrival, wolf re-entry (captured and partly fed), and the tutorial rule per location.
- [x] Update map tests that expect no exits on the farm map, three farm map animals, or five deep forest animals. Rewrite `TestForestHubExitRequiresRidingCapturedCow` for the unlocked exit.
- [x] Dog tutorial, cow return, and Ark flows stay green.

## Notes
Lane: medium. Build after `106`. The entrance stays open until `104` adds the brambles.

- Arrival: `105` is merged, and `syncStartArea` in `internal/game/scenes/phases/isometric/scene.go` already handles a forest start. Reuse it.
- Villagers spawn by current location (`villagers.go`) only when the scene loads. `enterFarm` in `animals.go` brings back the farm animals but not the villagers.
- `NewWildWolfNPC` never reads the saved capture or food progress. The restore code in `wild_cow.go` shows the pattern.
- A tree area covers almost the whole east edge of the first forest, so the entrance may need a change to it.
- Ark gate: the GDD says the forest stays locked until the Ark is finished, but the farm map does not enforce it. Left out for now (decided 2026-12-26); see the epic parking lot.
- Location mapping: `PhaseIDForLocation` and `LocationForPhaseID` in `internal/game/world/session.go`.
- This replaces the "no new species markers" rule in `098` sections 1 and 8 (approved 2026-12-26).

Playtest: activate the goat at the farm, enter the deep forest, and come back. The goat must still follow Noah beside the entrance.
