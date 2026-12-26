# Animal Behavior and Species — Roadmap

Cross-story sequencing. **Story IDs do not imply execution order — read this
file.** Update it when a story moves to `active/` or `done/`.

## Sequence

```
098-define-animal-species-and-roles (design record, done when implemented split is accepted)
  └─► 099-animal-species-data-and-8dir-sprites
        ├─► 100-barrier-breaker-role-and-barrier-items
        ├─► 101-throw-item-cycle-and-food
        │     └─► 103-wolf-food-taming
        └─► 102-shared-call-mood-rule-horse-and-goat
              └─► 103-wolf-food-taming

100 + 103
  └─► 106-wolf-obstacles-and-farm-roster
        └─► 107-deep-forest-travel
              └─► 104-animal-map-examples-and-forest-expansion
```

`098` holds the original decision spec; code, art, and map changes land in
`099`–`107`. The deep forest decisions below replace `098` section 8 and its
"no new species markers" rule.
`099` is the dependency for every other implementation story.

---

## Status

| Story | Status | Notes |
|---|---|---|
| `098-define-animal-species-and-roles` | done (design record) | Design decision record in SPEC.md: 5 species (dog, cow, horse, goat, wolf), uses, barrier-breaker role, taming rules, food/throw items, art rules, map examples; implementation split into 099–104 |
| `099-animal-species-data-and-8dir-sprites` | done | Species JSON, typed loader, 32x32 4-dir idle+walk final art for 5 species, dog/cow art update, remove hurt/die |
| `100-barrier-breaker-role-and-barrier-items` | done | Shared role model, barrier `Items` parsing, `E` break with active goat companion, persistent broken barriers in session |
| `101-throw-item-cycle-and-food` | done | Session food (start 99), `Q` throw-item cycle, HUD selected item, `X` food throw with landing event, food pickup |
| `102-shared-call-mood-rule-horse-and-goat` | done | Shared call/shout mood rule for cow/horse/goat variants; horse avoid move and fast mount; goat charge+knockback |
| `103-wolf-food-taming` | done | Capture-only wolf, hostile/F calm flow, food walk inside vision radius, 3-step offer rule, `E` capture |
| `106-wolf-obstacles-and-farm-roster` | done | Wolf respects obstacles, captured wolf lives at the farm, homecoming text names the animal |
| `107-deep-forest-travel` | done | Deep forest location, entrance and return trip with companion, animals moved to their agreed maps |
| `104-animal-map-examples-and-forest-expansion` | done | Bramble barrier at the deep forest entrance, one food pickup, map validation tests |

All stories are in `done/`. `098` holds the design spec.

---

## Next

The epic is complete. Nothing is queued here.

Decisions from 2026-12-26:

- The first forest is an area of the farm map: dog, cow, goat, horse.
- `noah-forest.tmj` becomes the deep forest: wolf now, harder animals later.
- Brambles block the deep forest entrance, and only the goat clears them.
- Noah returns beside the entrance with his companion. Animals go home only
  when he walks into the farm area.
- Cow and horse share one behaviour: after a calm call they walk away and stay
  there. The horse goes twice as far. This replaces the return walk and the
  `avoid` move from `102`.
- A captured wolf wanders at the farm with no companion use.

---

## Parking Lot

Future stories not yet written. One line each.

- Ark completion gate for the forest: the GDD asks for it, the farm map does not enforce it.
- Speed boost shared role.
- Regrowing barrier type (default barriers stay persistent).
- Real food source from the house or a plot unlock.
- Side pocket with food behind a second bramble barrier.
- Food from trees.
- More dangerous deep forest animals such as bears and lions, with deeper rules.
