# Epic: Animal Behavior and Species

> **Status:** Complete. Stories `098`–`107` are done. Future ideas are in the
> [roadmap](ROADMAP.md) parking lot.

## Goal

Expand the MVP animal system beyond the dog and cow into a small roster with
shared and distinct behaviours: 5 species (dog, cow, horse, goat, wolf), a
shared utility role (`barrier_breaker`), food and throw-item selection, a shared
call/shout mood taming rule with species differences, a food-offer taming rule
for the wolf, and a deep forest behind a bramble barrier for harder animals.

This epic builds on the completed [Isometric Noah — MVP](../isometric-noah/EPIC.md)
loop. The design decisions live in story `098`'s `SPEC.md`.

## Acceptance Criteria

- All 5 species (dog, cow, horse, goat, wolf) are defined in
  `assets/entities/animals/species.json` and loaded through a typed Go loader
  with validation and clear errors.
- Each species has a clear use (companion, mount, or capture-only), shared role
  (goat is the only `barrier_breaker`), taming rule, and behaviour.
- All 5 species have final 32x32 art: 4 direction images (`e`, `se`, `ne`, `n`)
  with idle (4 frames) and walk (6 frames), and the other 4 directions use
  horizontal mirroring. Dog and cow hurt/die images are removed.
- The active goat companion breaks marked barriers on `E`, removes their
  collision, and broken barriers stay broken for the session. Barriers are
  parsed from the Tiled `Items` layer (`item_type = "barrier"`,
  `required_role = "barrier_breaker"`).
- `world.Session` holds a finite food count starting at 99. `Q` cycles the
  throw item between `rock` (default) and `food`; the HUD shows the selected
  item and food count; `X` uses the existing charged throw flow, and a food
  throw does no damage, uses one food, and emits a food-landing event. Food
  pickups in the `Items` layer give +1 food on `E`.
- Cow, horse, and goat share one call/shout mood rule. After a calm call the
  animal walks away and stays there, so Noah must follow it. The cow goes a bit
  far and the horse goes farther (`call_retreat_distance` in `species.json`);
  the goat walks like the cow. On failure the goat charges and knocks Noah
  back. No damage and
  no Game Over. The horse mount is faster than Noah on foot; the cow mount
  stays slow.
- The wolf is capture-only and hostile when Noah is near. `F` calms it briefly.
  Thrown food inside the wolf's vision radius makes it walk over and eat,
  counting one of 3 steps; food outside the radius is ignored and still used
  up. After 3 steps, `E` near the wolf captures it. All timing uses frame
  counters, not wall clock.
- The first forest (an area of the farm map) has the dog, cow, goat, and horse.
  The deep forest (`noah-forest.tmj`) is its own location and has the wolf.
- Thorny brambles block the deep forest entrance until the goat clears them.
  Noah cannot walk around them, and every first-forest animal stays reachable.
- Noah returns from the deep forest beside the entrance and keeps his companion
  or mount. Animals go home only when he walks into the farm area.
- A captured wolf wanders calmly at the farm and has no companion use.
- The deep forest has one food pickup. Map tests check that barriers and food
  sit on valid `Floor` tiles and that barrier IDs are unique across maps.
- Existing dog tutorial, cow return flow, map routing, and scene tests stay
  green. All gameplay rules are covered by deterministic tests.
- Taming failure is knockback and reset, never Game Over. Physics and gameplay
  run in flat world XY space. Tiled maps remain the source of map objects.

## Child Stories

Full story scopes live in `.agents/work/done/` (`098`–`107`), and the sequencing lives in [`ROADMAP.md`](ROADMAP.md).

| Story | Status | Notes |
|---|---|---|
| `098-define-animal-species-and-roles` | done (design record) | Decision spec: 5 species, uses, barrier-breaker role, taming rules, food/throw items, art rules, map examples; implementation split into 099–104 |
| `099-animal-species-data-and-8dir-sprites` | done | Species JSON, typed loader, 5 species art and entity JSON updates, remove hurt/die |
| `100-barrier-breaker-role-and-barrier-items` | done | Shared role model, barrier Items parsing, `E` break with active goat companion, session broken barriers |
| `101-throw-item-cycle-and-food` | done | Session food (start 99), `Q` throw-item cycle, HUD selected item, `X` food throw with landing event, food pickup |
| `102-shared-call-mood-rule-horse-and-goat` | done | Shared call/shout mood rule for cow/horse/goat variants; horse avoid move and fast mount; goat charge+knockback |
| `103-wolf-food-taming` | done | Capture-only wolf, hostile/F calm flow, food walk inside vision radius, 3-step offer rule, `E` capture |
| `106-wolf-obstacles-and-farm-roster` | done | Wolf respects obstacles, captured wolf lives at the farm, homecoming text names the animal |
| `107-deep-forest-travel` | done | Deep forest location, entrance and return trip with companion, animals moved to their agreed maps |
| `104-animal-map-examples-and-forest-expansion` | done | Bramble barrier at the deep forest entrance, one food pickup, map validation tests |

## Out of Scope

- Speed boost shared role
- Regrowing barriers (default barriers stay persistent)
- Real food source from the house or a plot unlock
- Side pockets with food behind brambles
- Food from trees
- More dangerous animals such as bears and lions
- Save/load across sessions

## Design References

- `098-define-animal-species-and-roles/SPEC.md` (decision record)
- [GDD](../../../../docs/GDD.md)
- [Isometric Noah — MVP](../isometric-noah/EPIC.md)
