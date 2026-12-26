# Animal Behavior and Species — Roadmap

Cross-story sequencing. **Story IDs do not imply execution order — read this
file.** Update it when a story moves to `active/` or `done/`.

## Sequence

```
098-define-animal-species-and-roles (design record, done when implemented split is accepted)
  └─► 099-animal-species-data-and-8dir-sprites
        ├─► 100-barrier-breaker-role-and-barrier-items
        │     └─► 104-animal-map-examples-and-forest-expansion
        ├─► 101-throw-item-cycle-and-food
        │     ├─► 103-wolf-food-taming
        │     └─► 104-animal-map-examples-and-forest-expansion
        └─► 102-shared-call-mood-rule-horse-and-goat
              └─► 103-wolf-food-taming
```

`098` holds the full decision spec; code, art, and map changes land in `099`–`104`.
`099` is the dependency for every other implementation story.

---

## Status

| Story | Status | Notes |
|---|---|---|
| `098-define-animal-species-and-roles` | backlog (design record) | Design decision record in SPEC.md: 5 species (dog, cow, horse, goat, wolf), uses, barrier-breaker role, taming rules, food/throw items, art rules, map examples; implementation split into 099–104 |
| `099-animal-species-data-and-8dir-sprites` | done | Species JSON, typed loader, 32x32 4-dir idle+walk final art for 5 species, dog/cow art update, remove hurt/die |
| `100-barrier-breaker-role-and-barrier-items` | done | Shared role model, barrier `Items` parsing, `E` break with active goat companion, persistent broken barriers in session |
| `101-throw-item-cycle-and-food` | done | Session food (start 99), `Q` throw-item cycle, HUD selected item, `X` food throw with landing event, food pickup |
| `102-shared-call-mood-rule-horse-and-goat` | done | Shared call/shout mood rule for cow/horse/goat variants; horse avoid move and fast mount; goat charge+knockback |
| `103-wolf-food-taming` | done | Capture-only wolf, hostile/F calm flow, food walk inside vision radius, 3-step offer rule, `E` capture |
| `104-animal-map-examples-and-forest-expansion` | backlog | Example barriers and food pickups in current maps, forest size increase if needed, map validation tests |

Story folders `098`–`104` are in `backlog/` with full scopes; `098` holds the
design spec.

---

## Next

`099`–`103` are done. Next is `104-animal-map-examples-and-forest-expansion`. `100` already added one barrier (`barrier_forest_0`) and a reachable goat to the main farm map; `104` must not duplicate them.
Horse, goat, and wolf markers
are already placed in the forest at empty floor areas (the map-marker part of `104` landed early).

---

## Parking Lot

Future stories not yet written. One line each.

- Speed boost shared role.
- Regrowing barrier type (default barriers stay persistent).
- Real food source from the house or a plot unlock.
- Map spawn markers for new species.
- More dangerous animals such as bears and lions with deeper rules.
