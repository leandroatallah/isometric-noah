# 096-mvp-level-assembly

**Branch:** `096-mvp-level-assembly`
**Bounded Context:** Game Content (`assets/tilemap`, `assets/entities`, `internal/game/app`, `scenes/phases`, Tiled maps) + cross-story playtest

## Story

As a player, I want the complete first-level loop assembled from hub to Ark
unlock, dog tutorial, dog-gated forest cow taming/capture, mounted farm
homecoming, and farm roster selection, so the MVP vertical slice is playable
end-to-end without dead ends.

## Acceptance Criteria

- AC-1: Hub, Ark site, and forest maps author valid spawns, exits,
  landmarks, obstacles, resources, animal markers, and return paths for the
  full loop; no unreachable required marker or dead-end exit. The tameable
  animal encounter uses the existing forest map cow area; no new phase/map or
  separate animal sector is added.
- AC-2: A fresh session completes in order: start in hub without a companion or
  owned farm animal; forest exit locked with a visible prompt while Ark
  incomplete; harvest/deposit partial loads (`6 wood, 3 stone`); complete Ark
  via construction transition; forest unlocks.
- AC-3: The forest end dog tutorial is reachable and playable: docile dog fixed
  at the forest end, status label, approach dialogue with movement freeze,
  prompt + `E` capture, capture feedback and follow-up dialogue,
  companion-action activation, default companion follow, tutorial mission list,
  and no duplicate dog.
- AC-4: The existing forest cow encounter is gated behind completion of the dog
  tutorial (dog captured, activated, and homed at the farm). Before that gate,
  no cow actor, status label, prompt, or interaction appears in the forest. Once
  the dog is homed, the forest cow appears in its authored area and the full
  skittish behaviour, mood/call rule (`F`), failure knockback/reset, persistent
  progress, and `E` capture work with the assembled layout.
- AC-5: The captured cow can be activated and ridden slowly along the authored
  forest route to the farm exit. The forest-to-hub exit stays locked with the
  `Ride the cow home` prompt while the cow is captured but unmounted; entering
  the farm without riding the cow resets its capture and saved progress with no
  cow homecoming. On first mounted arrival, one-shot cow homecoming dialogue and
  positive feedback play, the cow joins the wandering farm roster, the active
  selection clears, and the dog remains part of the farm roster. The Ark site
  remains construction/plot-event only; no animal delivery or housing is added.
- AC-6: All mandatory feedback is visible using placeholder art/text; prompts
  never disappear into unreachable/occluded geometry, and spawn/exit
  coordinates are walkable and correctly projected. Farm roster animals,
  homecoming feedback, and dog/cow status labels remain readable.
- AC-7: A documented manual playtest script runs the full loop from fresh
  session to completion with no blockers; deterministic integration tests cover
  the assembled routes, markers, dog-to-cow gate, cow return, and key state
  transitions.
- AC-8: Existing hub/forest/Ark flows, dog tutorial, cow taming, mount return,
  throw, harvesting, routing, platformer, and beat-em-up regression suites pass.
- AC-9: No save/load, additional regions/species, final art pass, Ark animal
  delivery/housing, Ark plot events, or other out-of-scope systems are
  introduced in this assembly story.

## Behavioral Edge Cases

- Starting a fresh run or restarting a scene resets actors cleanly while
  respecting session-owned state.
- Map edits keep return exit spawns aligned and avoid spawning Noah inside
  obstacles, water/walls, or locked exits.
- Before the dog tutorial is complete, the forest cow remains absent even if
  Noah revisits the forest after capturing or activating the dog without
  returning home. After the dog is homed, the cow appears exactly once and
  respects restored captured/progress state without duplicating its marker.
- Re-entering any location after capture, homecoming, or farm selection
  preserves the expected companion/animal/roster visual state without
  duplicates.
- Mounted cow routing, unmounted-return reset, farm roster reloads, and active
  selection clearing behave consistently across hub, forest, and Ark-site
  visits.
- Missing optional map markers or malformed objects are reported safely without
  crashing the full route.
- Locked exits and prompts behave consistently on every map that uses gating.
- Playtest notes record any remaining placeholder limitations explicitly rather
  than hiding them.
