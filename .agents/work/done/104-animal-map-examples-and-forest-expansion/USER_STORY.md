# 104-animal-map-examples-and-forest-expansion

## As a...
Player

## I want...
Thorny brambles to block the deep forest until my goat clears them, and food to find on the other side.

## So that...
The goat has a clear purpose, and taming it opens the way to harder animals.

## Acceptance Criteria

### Brambles
- [x] The barrier looks like a thorny bramble thicket instead of a wooden crate. The pixel art matches the current style and tile footprint.
- [x] The prompt says "Clear brambles". The break rules from story `100` do not change.
- [x] Move the existing barrier to the deep forest entrance and rename its ID to `barrier_deep_forest`. The farm map keeps exactly one barrier.
- [x] While the brambles stand, Noah cannot reach or use the deep forest exit. `Obstacles` close it on every side, including the floor strip east of the trees and the empty area off the floor, so he cannot walk around or chop a way past.
- [x] After the goat clears the brambles, the exit works. They stay cleared for the session, also after a trip to the deep forest, so Noah can return with the horse or alone.
- [x] The dog, cow, goat, and horse are all reachable while the brambles stand.
- [x] The brambles stand directly in front of the exit. Noah's return spot is on the farm side of them, so an F2 jump or the Wolf checkpoint never leaves him closed in.

### Food
- [x] Add one food pickup in the deep forest, near the wolf but outside its vision radius.

### Map checks
- [x] Barriers and food pickups sit on `Floor` tiles, outside obstacles and exits. Check every map.
- [x] Barrier IDs are unique across all maps.
- [x] A test proves Noah cannot get within `E` range of the exit with the brambles, and can without them. It uses the loaded scene's collision bodies and Noah's real body size, and allows walking off the floor.
- [x] A test proves the four first-forest animals are reachable from the farm with the brambles standing.
- [x] The "After goat" checkpoint uses the new barrier ID and stays valid.
- [x] Update tests that expect the old barrier ID, position, or item counts. Map routing and scene tests stay green.

## Notes
Lane: medium. Build last, after `106` and `107`.

- Rewritten 2026-12-26. The first version asked for example objects and a bigger forest map. Story `100` already added a barrier, and the deep forest map has enough room. The folder keeps its old name.
- Tree patches do not block Noah: he can walk between trunks or chop them. Only `Obstacles` seal a path.
- The food pickup comes back when the map reloads. This is accepted while Noah starts with 99 food.
- Refined 2026-12-26 after a code check: sealing on every side, return spot side, and how the reachability test works.
- F2 still jumps past the brambles for testing.

Playtest: walk to the entrance without the goat and try to get around the brambles. Then bring the goat, press `E`, and enter the deep forest.
