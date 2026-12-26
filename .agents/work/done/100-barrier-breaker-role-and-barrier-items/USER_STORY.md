# 100-barrier-breaker-role-and-barrier-items

## As a...
Player

## I want...
My active goat companion to break marked barriers when I press `E`, and broken barriers to stay broken.

## So that...
The goat has a useful shared utility role and can open blocked paths.

## Acceptance Criteria
- [x] Add a shared animal role model with the `barrier_breaker` role. Only active companions with this role can break barriers.
- [x] Parse barrier objects from the Tiled `Items` layer: `item_type = "barrier"` and `required_role = "barrier_breaker"`, with tests. The item parser reads only `item_type` and `body_id` today, so extend `ItemPosition` in `internal/engine/render/tilemap` to carry `required_role`.
- [x] A barrier is a Tiled point object with a one-tile collision footprint.
- [x] Each barrier requires a `body_id` that is unique across all maps. The session keys broken barriers on it, never on an auto-generated item ID. A barrier without `body_id` fails with a clear error.
- [x] Add a barrier sprite.
- [x] Show an interaction prompt and break the barrier on `E` edge press when Noah is in range and has an active `barrier_breaker` companion.
- [x] Breaking removes the barrier object and its collision. Without an active barrier breaker, no break happens and no break prompt shows.
- [x] Save broken barrier IDs in `world.Session` (`MarkBarrierBroken`, `BarrierBroken`, or similar). A broken barrier stays gone after Noah leaves and re-enters the map.
- [x] Default barriers never grow back. Do not implement regrowing barriers in this story.
- [x] Activating a homed goat at the farm spawns its follower at once. Today farm roster entries have no `kind`, so `activate` in `internal/game/scenes/phases/isometric/animals.go` spawns it only after a scene reload. Add a test.
- [x] Only one companion follows Noah. Activating the goat while the dog follows removes the dog follower (and the reverse). Add a test.
- [x] Add table-driven tests for role checks, marker parsing, E edge handling, collision removal, and session persistence.
- [x] Add one goat marker and one example barrier in the forest area of the main farm map, so the story can be playtested (scope change approved 2026-12-26). The other examples stay in story 104.

## Notes
See `../098-define-animal-species-and-roles/SPEC.md` section 3.

Lane: medium (no `internal/engine/contracts/` change, no new package or state machine).

Playtest: finish the dog tutorial, tame the goat in the forest area, take it to the farm, press `C` on it, then press `E` at the crate barrier in the forest area.
