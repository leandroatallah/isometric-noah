# 104-animal-map-examples-and-forest-expansion

## As a...
Player and developer

## I want...
Example barrier objects and food pickups in the current maps, with enough room in the forest.

## So that...
The barrier breaker and food systems have real map examples to test and play.

## Acceptance Criteria
- [ ] Add at least one example barrier object (`Items` layer, `item_type = "barrier"`, `required_role = "barrier_breaker"`) and at least one food pickup (`item_type = "food"`) to current maps.
- [ ] Place a clear barrier path and food spot in the forest map. Increase the forest map size if needed.
- [ ] All example objects sit on valid `Floor` tiles, outside obstacles and exits.
- [ ] Add map validation tests like the existing `NpcSpawns` checks.
- [ ] Do not add new species spawn markers or spawn new animals in maps.
- [ ] Existing map routing and scene tests stay green.

## Notes
See `../098-define-animal-species-and-roles/SPEC.md` section 8.
Depends on stories 100 and 101.
