# 100-barrier-breaker-role-and-barrier-items

## As a...
Player

## I want...
My active goat companion to break marked barriers when I press `E`, and broken barriers to stay broken.

## So that...
The goat has a useful shared utility role and can open blocked paths.

## Acceptance Criteria
- [ ] Add a shared animal role model with the `barrier_breaker` role. Only active companions with this role can break barriers.
- [ ] Parse barrier objects from the Tiled `Items` layer: `item_type = "barrier"` and `required_role = "barrier_breaker"`, with tests.
- [ ] Show an interaction prompt and break the barrier on `E` edge press when Noah is in range and has an active `barrier_breaker` companion.
- [ ] Breaking removes the barrier object and its collision. Without an active barrier breaker, no break happens and no break prompt shows.
- [ ] Save broken barrier IDs in `world.Session` (`MarkBarrierBroken`, `BarrierBroken`, or similar). A broken barrier stays gone after Noah leaves and re-enters the map.
- [ ] Default barriers never grow back. Do not implement regrowing barriers in this story.
- [ ] Add table-driven tests for role checks, marker parsing, E edge handling, collision removal, and session persistence.
- [ ] Do not add example barrier objects to maps here. Story 104 does that.

## Notes
See `../098-define-animal-species-and-roles/SPEC.md` section 3.
