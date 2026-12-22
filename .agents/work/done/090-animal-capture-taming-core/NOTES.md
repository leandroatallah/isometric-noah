# NOTES — 090-animal-capture-taming-core

## Design Choices

- Behaviour, lifecycle, and use are separate enums so behaviour AI can change
  without affecting capture progress, and capture never implies companion/mount
  use. `UseNone` is valid captured state (capture-only animals).
- Taming rules are event-driven via `animals.TamingRule`; mechanics submit
  typed triggers (`step`, `failure`, `reset`). `puzzles.StepRule` is the generic
  puzzle-backed reference; `animals.AutomaticRule` is the no-step tutorial rule.
  Concrete area/food/environment recipes stay for `094`.
- Capture and activation are separate explicit edges: `E` (`Interact`) captures
  once the rule is complete; `C` (`CompanionAction`) activates captured usable
  animals. This avoids a single key both capturing and immediately activating.
- `world.Session` owns animal records so captured/active state survives scene
  swaps; it keeps the existing default dog companion slot for `090` so boot,
  hub, Ark, and tests stay unchanged until `091` replaces boot-time dog wiring.
- Tilemap parsing returns generic string-property markers and ignores unknown
  fields; game-layer rules interpret them later.

## Risks & Quirks

- `KeyC` is newly added to `input.PlayerCommands`; no existing key mapping
  changes. `[C]` prompt uses the same bottom-center sheltered box style as `[E]`.
- Status labels use a frame hold (default 120 frames), not wall clock, so tests
  stay deterministic; a status event can keep a label visible briefly out of
  range. Approach range derives from `IsoConfig` with an 8-world-pixel fallback
  for zero configs.
- Existing boot-time dog still spawns because `NewSession` keeps the dog
  companion slot and `spawnCompanion` is untouched. Capturing/activating an
  animal changes the companion slot only when session activation succeeds.
- `StatusOverlay.Track` ignores duplicate IDs until untracked; untrack callback
  unsubscribes and removes the entry. HUD draw is headless-safe with nil inputs.
- No dog map content, `Animals`/`Puzzles` objects in existing `.tmj` files, or
  scene wiring yet; `091` and `094` consume these contracts.

## Future

- `091`: author forest-end dog in `Animals`, remove boot-time dog spawn,
  spawn/interact/status HUD from markers, and use automatic rule.
- `094`: concrete skittish rule/recipe using `StepRule`/triggers, failure
  knockback/reset, `095` mount/delivery/dog rejoin, `096` level assembly.
- Optional species names/labels for prompts, richer status UI, and save/load.

## Playtest

- Core is testable headlessly now via unit tests (`go test ./...`).
- Full player-visible dog capture/activation and locked-forest tutorial loop
  become playable after `091` map/scene wiring.
