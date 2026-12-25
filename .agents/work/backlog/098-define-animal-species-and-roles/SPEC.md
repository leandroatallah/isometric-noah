# 098-define-animal-species-and-roles — SPEC

**Status:** Decision record for the animal roster work.

## 1. Scope

- This spec records all agreed decisions for the animal roster expansion.
- Story 098 delivers this spec and the follow-up story folders.
- Code, data, art, and map changes land in stories 099 to 104.
- New animal species do not get map spawn markers in this batch.
- Story 104 adds example barriers and food pickups only.

## 2. Species Roster (5 total)

| Species | Use | Shared role | Taming rule | Behaviour | Key rules |
|---|---|---|---|---|---|
| `dog` | companion | none | automatic | docile | Existing tutorial flow stays the same. Companion follows Noah. No active skill. |
| `cow` | mount | none | call/shout mood (cow variant) | skittish | Existing flow stays the same. Slow one-purpose return mount. Not a traversal upgrade. |
| `horse` | mount | none | call/shout mood (horse variant) | skittish | After a calm call it stays calm and moves away from Noah in a direction far from him, using the avoid movement state (`state_avoid.go`). Failure resets like the cow. Faster than Noah on foot when ridden. |
| `goat` | companion | `barrier_breaker` | call/shout mood (goat variant) | skittish | On failure (dash, shout, or too close), the goat charges Noah, knocks him back, and resets progress and position. No damage and no Game Over. |
| `wolf` | capture-only (`none`) | none | offer-food | hostile | Hostile when Noah is near. F calms it briefly to stop an attack. Food is given by throwing it with X. See section 4.3. |

## 3. Uses and Shared Roles

- `UseKind` stays `companion`, `mount`, or `none` (capture-only).
- Shared utility role list for this batch: `barrier_breaker` only.
- Mount is an existing use kind, not a new utility role.
- Speed boost role is not added in this batch.
- Only the goat has the `barrier_breaker` role.
- Barrier breaker skill:
  - Noah must have an active companion with the `barrier_breaker` role.
  - Noah presses `E` near a barrier object to break it.
  - The barrier is removed from the map, and its collision is removed.
  - No other animal can break barriers. A broken barrier gives no prompt without an active barrier breaker.
  - The broken barrier ID is saved in the session. A broken barrier stays broken when Noah leaves and re-enters the map.
  - Default barriers never grow back. A later story can add a regrowing barrier type. The default persistent barrier is the priority.
- Barrier map object:
  - Lives in the existing Tiled `Items` layer.
  - Uses `item_type = "barrier"` and `required_role = "barrier_breaker"`.
  - A barrier blocks movement until it is broken.

## 4. Taming Rules

### 4.1 Automatic rule — dog

- Existing dog tutorial flow and automatic rule stay the same.
- Capture is still explicit with `E`.

### 4.2 Shared call/shout mood rule — cow, horse, goat

- Cow, horse, and goat share one call/shout mood rule.
- Per-species data or callbacks set the failure reaction and the call-move behaviour.
- Base rules stay as the current cow rules: call (`F`), shout (`G`), awareness radius, 3 calm calls, failure on dash/shout/too close, progress reset, no damage and no Game Over.
- Capture stays explicit with `E` when the rule is complete and Noah touches the animal.

Per-species differences:

- **Cow:** same as today. After a calm call, the cow walks away and returns to its reset point.
- **Horse:** after a calm call, the horse stays calm and moves away from Noah in a direction far from him. It uses the avoid movement state (`state_avoid.go`). Failure resets capture progress and position like the cow.
- **Goat:** on failure, the goat charges Noah, knocks him back, and resets capture progress and position. It does no damage.
- **Horse mount:** the horse is faster than Noah on foot when Noah rides it. Store the mount speed in the species data.

### 4.3 Offer-food rule — wolf

Flow:

1. The wolf is hostile when Noah is close. It can attack and knock Noah back, like a taming failure. No damage and no Game Over.
2. Noah presses `F` to calm the wolf for a short time. While calm, the wolf does not attack.
3. Noah selects food as the throw item and throws it with `X`.
4. The food lands on the ground. The wolf walks toward the food only if the landing point is inside its vision radius.
5. If the wolf reaches and eats the food, one offer step counts. The wolf then becomes hostile again.
6. Repeat `F`, food throw, and eat until the required number of steps is complete.
7. When the rule is complete, Noah presses `E` near the wolf to capture it.

Rules:

- If food lands outside the wolf vision radius, the wolf ignores it and no step counts.
- Food is used up when thrown.
- The required number of food steps is 3 by default and lives in the species data.
- Initial data defaults to tune in story 103: `food_steps = 3`, `calm_hold_frames = 180`, `vision_radius = 160`.
- Use frame counters, not wall clock, so tests stay deterministic.
- The wolf is capture-only. It has no companion or mount use.

## 5. Food and Throw-Item Selection

- Food is a finite session count for development. It starts at 99.
- A later story adds a real food source from the house or a plot unlock.
- Food is used up when Noah throws it.
- A food pickup object in the `Items` layer (`item_type = "food"`) gives +1 food when Noah interacts with `E`, then removes the object.
- Throw item selection:
  - `Q` cycles the selected throw item between `rock` and `food`.
  - The HUD shows the selected throw item and the food count.
  - `rock` is selected by default.
  - `X` uses the existing charged throw flow for the selected item.
  - `rock` keeps its current behavior.
  - `food` follows the same charge and throw flow, does no damage, uses up one food on throw, and emits a food-landing event with the landing point for the wolf rule.
  - With 0 food and food selected, `X` does not throw.
- Add a new `ThrowItemCycle` input on `Q`. Keep existing keys unchanged.

## 6. Data Storage

- Species definitions live in one JSON file: `assets/entities/animals/species.json`.
- A typed Go loader validates the data and returns clear errors.
- Each entry includes:
  - `id` (species key)
  - `name` (prompt noun, for example `cow` or `wolf`)
  - `entity` (entity JSON path)
  - `use` (`companion`, `mount`, `none`)
  - `role` (empty or `barrier_breaker`)
  - `taming_rule` (`automatic`, `call_shout_mood`, `offer_food`)
  - `variant` (optional, for `cow`, `horse`, `goat`)
  - `behaviour` (`docile`, `skittish`, `hostile`)
  - `mount_speed` (for mounts)
  - Wolf values: `food_steps`, `vision_radius`, `calm_hold_frames`
  - Species rule values such as radii, call steps, failure reaction, and call-move style.
- Dog and cow data must match their current behavior.

## 7. Art Rules

- Final art for all 5 species: dog, cow, horse, goat, and wolf.
- All species use 32x32 frames.
- Each species has 4 direction images: `e`, `se`, `ne`, `n`.
- The other 4 directions use horizontal mirroring.
- Animations: `idle` with 4 frames and `walk` with 6 frames.
- Do not create `hurt` or `die` images for the new species.
- Remove `hurt` and `die` images from dog and cow.
- Update dog and cow entity JSON and images. Add horse, goat, and wolf entity JSON and images.
- Keep the visual style close to the current Noah and cow pixel art.

## 8. Map Examples

- Story 104 adds example barrier objects and example food pickup objects to current Tiled maps.
- Use the `Items` layer schema from sections 3 and 5.
- Put barriers and food on valid `Floor` tiles, outside obstacles and exits.
- Add map validation tests like the existing `NpcSpawns` checks.
- Increase the forest map size if needed to give a clear barrier path and food spot.
- Do not add new species spawn markers in this batch.

## 9. Story Split

| Story | Scope | Depends on |
|---|---|---|
| `099-animal-species-data-and-8dir-sprites` | Species JSON, typed loader, 5 species art and entity JSON updates, remove hurt/die | 098 |
| `100-barrier-breaker-role-and-barrier-items` | Shared role check, barrier Items parsing, E barrier break, session broken barriers | 099 |
| `101-throw-item-cycle-and-food` | Food session count, food pickup, Q cycle input, HUD selection, X food throw and food-landing event, tests | 099 |
| `102-shared-call-mood-rule-horse-and-goat` | Shared call/shout rule, cow/horse/goat variants, horse avoid move and fast mount, goat charge | 099 |
| `103-wolf-food-taming` | Wolf actor, hostile/F calm flow, food walk and steps, hook to food-landing event, E capture | 101, 102 |
| `104-animal-map-examples-and-forest-expansion` | Example barriers and food pickups in maps, forest size increase if needed, map validation tests | 100, 101 |

## 10. Rules Kept From the GDD

- Taming failure is knockback and reset. No Game Over and no death loop.
- Physics and gameplay run in flat world XY space.
- Tiled maps are the source of map objects.
- Tests are deterministic and use frame counters, not `time.Sleep`.
- Keep existing dog tutorial and cow return flows working.

## 11. Future Work (Not in This Batch)

- Speed boost shared role.
- Regrowing barrier type (default barriers stay persistent).
- Real food source from the house or a plot unlock.
- Map spawn markers for new species.
- More dangerous animals such as bears and lions with deeper rules.
