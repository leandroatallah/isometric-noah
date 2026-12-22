# 096-mvp-level-assembly

**Branch:** `096-mvp-level-assembly`
**Bounded Context:** Game Content (`assets/tilemap`, `assets/entities`, `internal/game/app`, `scenes/phases`, Tiled maps) + cross-story playtest

## Story

As a player, I want the complete first-level loop assembled from hub to Ark
unlock, dog tutorial, tameable animal capture, mount return, delivery, and dog
rejoin, so the MVP vertical slice is playable end-to-end without dead ends.

## Acceptance Criteria

- AC-1: Hub, Ark site, forest, and tameable-animal sector maps author valid spawns, exits, landmarks, obstacles, resources, animals, puzzle markers, and return paths for the full loop; no unreachable required marker or dead-end exit.
- AC-2: A fresh session completes in order: start in hub without companion; forest exit locked with visible prompt while Ark incomplete; harvest/deposit partial loads (`6 wood, 3 stone`); complete Ark via construction transition; forest unlocks.
- AC-3: The forest end dog tutorial is reachable and playable: docile limited wander, status label, prompt + `E` capture, companion-action activation, default companion follow, and no duplicate dog.
- AC-4: The next tameable-animal sector is reachable from the forest after the dog tutorial; skittish animal status/puzzle/rule feedback, failure knockback/reset, and successful capture work with the assembled map layout.
- AC-5: The captured mount can be activated, ridden back along the authored route to the Ark site, delivered once, shown housed at the Ark, and the dog rejoins in the next outside location.
- AC-6: All mandatory feedback is visible using placeholder art/text; prompts never disappear into unreachable/occluded geometry, and spawn/exit coordinates are walkable and correctly projected.
- AC-7: A documented manual playtest script runs the full loop from fresh session to completion with no blockers; deterministic integration tests cover the assembled routes, markers, and key state transitions.
- AC-8: Existing hub/forest/Ark flows, cow, throw, harvesting, routing, platformer, and beat-em-up regression suites pass.
- AC-9: No save/load, additional regions/species, final art pass, or out-of-scope systems are introduced in this assembly story.

## Behavioral Edge Cases

- Starting a fresh run or restarting a scene resets actors cleanly while respecting session-owned state.
- Map edits keep return exit spawns aligned and avoid spawning Noah inside obstacles, water/walls, or locked exits.
- Re-entering any location after capture/delivery preserves the expected companion/animal/housed visual state without duplicates.
- Missing optional map markers or malformed objects are reported safely without crashing the full route.
- Locked exits and prompts behave consistently on every map that uses gating.
- Playtest notes record any remaining placeholder limitations explicitly rather than hiding them.
