# 102-shared-call-mood-rule-horse-and-goat

## As a...
Player

## I want...
Cow, horse, and goat to share the call/shout taming flow with clear species differences, and a fast horse mount.

## So that...
New animals are easy to understand and the horse is a real traversal upgrade.

## Acceptance Criteria
- [ ] Refactor the cow call/shout mood flow into one shared rule used by cow, horse, and goat. Per-species data or callbacks set the failure reaction and call-move behaviour.
- [ ] The existing cow flow and tests stay the same: calm/stressed/hostile mood, three calls, call `F`, shout `G`, dash/too-close failure, reset.
- [ ] Horse: skittish. After each calm call it stays calm and moves away from Noah in a direction far from him using the avoid movement state (`state_avoid.go`). Failure resets progress and position like the cow. Capture with `E` after 3 calm calls.
- [ ] Goat: skittish. On failure (dash, shout, or too close), the goat charges Noah, knocks him back, and resets progress and position. No damage and no Game Over. Capture with `E` after 3 calm calls.
- [ ] Horse mount: after capture and companion-action activation, Noah rides the horse. Mounted speed is faster than Noah on foot, stored in the species data and tested. Cow mount speed stays slow and unchanged.
- [ ] Add horse and goat wild/companion actors with tests. Goat companion uses the `barrier_breaker` role from story 100.
- [ ] Do not add map spawn markers or example barriers here.

## Notes
See `../098-define-animal-species-and-roles/SPEC.md` sections 2 and 4.2.
Depends on story 099; goat companion role wiring depends on story 100.
