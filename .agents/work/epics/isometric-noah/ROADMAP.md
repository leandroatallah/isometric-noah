# Isometric Noah MVP — Roadmap

Cross-story sequencing. **Story IDs do not imply execution order — read this
file.** Update it when a story moves to `active/` or `done/`.

## Sequence

Build the loop as a vertical slice. The first stories are ordered so the player
can walk the GDD's first level without waiting for later polish.

```
085-noah-actor-and-controls
  └─► 086-tiled-object-spawns
        ├─► 087-dog-companion-follow
        └─► 088-resource-harvesting
              └─► 089-ark-construction
                    └─► 090-animal-taming-puzzle
                          └─► 091-mount-return-flow
                                └─► 092-mvp-level-assembly
```

`086-tiled-object-spawns` can land before or alongside `087`; both depend on the
map object schema. Taming (`090`) must not assume combat: failure is knockback
and reset, not death.

---

## Status

| Story | Status |
|---|---|
| `085-noah-actor-and-controls` | planned |
| `086-tiled-object-spawns` | planned |
| `087-dog-companion-follow` | planned |
| `088-resource-harvesting` | planned |
| `089-ark-construction` | planned |
| `090-animal-taming-puzzle` | planned |
| `091-mount-return-flow` | planned |
| `092-mvp-level-assembly` | planned |

IDs are provisional until the story folder is created.

---

## Parking Lot

Future stories not yet written. One line each.

- Shared animal utility roles (barrier breakers, speed boosters).
- Additional regions and Ark upgrade tiers.
- Save/load for Ark progress and rescued animals.
- Day/night or weather ambience.
- Isometric camera bounds clamping to map extents.
- Per-entity iso Z-offset for raised objects (crates, walls).
- Pump/irrigation or farming systems beyond the MVP.
- Sound design pass for harvest, build, taming, and Ark delivery.

---

## Recently Completed Foundation

- `084-iso-kenney-farm-map` — Tiled-exact projection, tall sprites, sample map.
- `083-iso-game-wiring` — game-layer isometric phase + demo map.
- `082-iso-phase-scene` — kit isometric scene with draw order and camera.
- `081-iso-character-archetype` — `IsoCharacter` and actor entity.
- `080-iso-movement-skill` — WASD-to-world-axis movement.
- `079-iso-tilemap-rendering` — isometric Tiled rendering path.
- `078-iso-coordinate-math` — projection and depth-key math.
