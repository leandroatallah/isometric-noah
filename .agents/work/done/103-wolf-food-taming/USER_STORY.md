# 103-wolf-food-taming

## As a...
Player

## I want...
To calm a hostile wolf with `F`, throw food with `X`, and capture it after enough food offers.

## So that...
The wolf has a taming flow that feels different from the cow.

## Acceptance Criteria
- [ ] Add the wolf as a capture-only species actor with the `offer_food` taming rule and species data from story 099.
- [ ] The wolf is hostile when Noah is close and can attack with knockback. No damage and no Game Over.
- [ ] `F` calms the wolf for a short time (`calm_hold_frames`) so it does not attack.
- [ ] Food thrown with `X` lands and sends a food-landing event from story 101.
- [ ] The wolf walks toward the food only if the landing point is inside its `vision_radius`. When it reaches and eats the food, one step counts, and the wolf becomes hostile again.
- [ ] Food outside the vision radius is ignored and no step counts. Food is used up on throw.
- [ ] After 3 food steps by default (from species data), the wolf is tame and Noah can capture it with `E` near it.
- [ ] Use frame counters, not wall clock. Add table-driven tests for calm hold, edge input, vision check, walking to food, step count, hostility reset, and capture.
- [ ] Do not add map spawn markers or map examples here.

## Notes
See `../098-define-animal-species-and-roles/SPEC.md` section 4.3.
Depends on stories 099, 101, and 102.
