# Isometric Noah MVP — Roadmap

Cross-story sequencing. **Story IDs do not imply execution order — read this
file.** Update it when a story moves to `active/` or `done/`.

## Sequence

Build the loop as a vertical slice. The first stories are ordered so the player
can walk the GDD's first level without waiting for later polish.

```
085-noah-actor-and-controls (done)
  └─► 086-tiled-object-spawns (partial)
        ├─► 087-dog-companion-follow (partial)
        └─► 088-resource-harvesting (done)
              └─► 093-hub-and-world-routing (done)
                    ├─► 089-ark-construction (active)
                    └─► 090-animal-taming-puzzle
                          └─► 091-mount-return-flow
                                └─► 092-mvp-level-assembly
```

`086-tiled-object-spawns` can land before or alongside `087`; both depend on the
map object schema. Taming (`090`) must not assume combat: failure is knockback
and reset, not death.

`085`–`088` were implemented directly on `main` before story folders existed.
Their status below reflects the code, not SDD bookkeeping.

`093-hub-and-world-routing` sets up the shared session, location scenes,
companion slot, and Tiled exit/spawn schema needed by both Ark construction and
taming. It runs before `089` and `090`. Location scenes are separate fresh
isometric phases: hub is existing farm phase `3`; forest and Ark site are stub
phases `4` and `5`. The dog companion is session-spawned in every location.

---

## Status

| Story | Status | Notes |
|---|---|---|
| `085-noah-actor-and-controls` | done | Noah actor, JSON, 8-way sprites, movement and animation states |
| `086-tiled-object-spawns` | partial | Player, NPC, item, and obstacle layers read. Puzzle markers remain and belong with `090` |
| `087-dog-companion-follow` | partial | Follow landed. Tutorial discovery beat deferred to `092` |
| `088-resource-harvesting` | done | Interact harvesting, HUD, outline, prompt, audio, obstacle removal |
| `093-hub-and-world-routing` | done | Session-owned materials/location/pending spawn/companion; hub phase 3 plus forest/Ark-site phases 4/5; Tiled `Exits`/`SpawnPoints`/`Landmarks`; session-spawned dog; cow-only Tiled NPCs; house placeholder |
| `089-ark-construction` | active | Spec in `active/089-ark-construction/`: `ark.Progress` stages + `Materials.Spend`, `Session.Ark`, Tiled `ark` landmark and `ark.Site`, Ark HUD, hub forest exit gated by `requires_ark_complete` |
| `090-animal-taming-puzzle` | planned | Cow wanderer and charged rock throw are precursors; taming states and puzzle markers still missing |
| `091-mount-return-flow` | planned | Mount, delivery, dog rejoin, and animal housing still missing |
| `092-mvp-level-assembly` | planned | Full level assembly and playtest; fold in the dog discovery beat |

IDs are provisional until the story folder is created. `085`–`088` have no story
folders and are recorded here and in the epic instead.

---

## Next

Implement `089-ark-construction` from `active/089-ark-construction/` — spec is
ready; next pipeline stages are TDD Specialist → Feature Implementer →
Workflow Gatekeeper (Mock Generator can be skipped; no new engine contracts).
Reuse the session/routing foundation from `093`: the Ark site is phase `5`, and
materials plus Ark progress persist through `world.Session`. Puzzle markers can
wait for `090`.

Unplanned work already landed and should be reused rather than rebuilt:

- Charged rock throw (`X` hold/release) as a `090` puzzle tool.
- Wandering cow NPC as the `090` animal placeholder.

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

## Landed Without Story Folders

- `085-noah-actor-and-controls` — Noah actor, entity JSON, 8-way sprites.
- `086-tiled-object-spawns` — partial: player, NPC, item, obstacle layers.
- `087-dog-companion-follow` — partial: dog actor and leash follow.
- `088-resource-harvesting` — tree/rock harvesting, materials HUD, prompts.
- Charged rock throw — `X` charge/release projectile with HUD bar.
- Wandering cow — Tiled-spawned animal placeholder for `090`.

---

## Recently Completed Foundation

- `084-iso-kenney-farm-map` — Tiled-exact projection, tall sprites, sample map.
- `083-iso-game-wiring` — game-layer isometric phase + demo map.
- `082-iso-phase-scene` — kit isometric scene with draw order and camera.
- `081-iso-character-archetype` — `IsoCharacter` and actor entity.
- `080-iso-movement-skill` — WASD-to-world-axis movement.
- `079-iso-tilemap-rendering` — isometric Tiled rendering path.
- `078-iso-coordinate-math` — projection and depth-key math.
