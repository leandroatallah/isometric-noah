# 101-throw-item-cycle-and-food

## As a...
Player

## I want...
To switch the `X` throw item between rock and food, and to have a finite food count in the session.

## So that...
Food throwing works for future taming rules and the HUD shows what Noah will throw.

## Acceptance Criteria
- [ ] `world.Session` has a finite food count that starts at 99, with methods to read, add, and use food. Tests cover start value, add, and use at zero.
- [ ] Add `ThrowItemCycle` on `Q` that cycles the selected throw item between `rock` (default) and `food`. Existing keys stay unchanged.
- [ ] The HUD shows the selected throw item and the food count. Add headless draw tests.
- [ ] `X` uses the existing charged throw flow for the selected item. Rock keeps its current behavior.
- [ ] Food follows the same charge and throw flow. It does no damage, uses one food on throw, and emits a food-landing event with the landing point for the wolf rule.
- [ ] With 0 food and food selected, `X` does not throw.
- [ ] Parse and collect food pickup objects from the Tiled `Items` layer (`item_type = "food"`): `E` gives +1 food and removes the object. Add tests.
- [ ] Do not add wolf reaction to food (story 103) or map examples (story 104).

## Notes
See `../098-define-animal-species-and-roles/SPEC.md` section 5.
