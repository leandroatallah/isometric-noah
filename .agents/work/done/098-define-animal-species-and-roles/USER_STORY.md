# 098-define-animal-species-and-roles

## As a...
Player and developer

## I want...
A defined animal roster with clear species, uses, shared roles, taming rules, food and throw-item rules, art rules, and map example rules.

## So that...
The game grows beyond the dog and cow without losing design context. Each implementation story can build one clear part.

## Acceptance Criteria
- [x] Define the 5 species: dog, cow, horse, goat, and wolf.
- [x] Define each species use: companion, mount, or capture-only.
- [x] Define the shared role list: barrier breaker only. Mount stays an existing use kind. No speed boost yet.
- [x] Define taming rules: automatic for dog, shared call/shout mood rule for cow/horse/goat variants, and offer-food rule for wolf.
- [x] Define food supply and throw-item selection: finite food with start value 99, Q cycles rock/food, X throws the selected item.
- [x] Define barrier rules: Items layer barrier objects, active barrier-breaker companion, E to break, broken barriers stay broken for the session.
- [x] Define art rules: 5 species, 4 direction images (e, se, ne, n) mirrored for 8-way movement, 32x32 frames, idle 4 frames, walk 6 frames, no hurt/die images.
- [x] Define map examples: add example barriers and food pickups; grow the forest map if needed; no new species spawns yet.
- [x] Write all decisions to `SPEC.md`.
- [x] Split the work into stories 099 to 104.

## Notes
This story is the design and decision record. Code and art land in stories 099 to 104.
See `SPEC.md` for full details.
