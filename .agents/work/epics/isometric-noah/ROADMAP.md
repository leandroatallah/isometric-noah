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
                    ├─► 089-ark-construction (done)
                    └─► 090-animal-capture-taming-core (done)
                          └─► 091-dog-tutorial-capture (done)
                                └─► 094-tameable-animal-puzzle (done)
                                      └─► 095-mount-return-flow (backlog)
                                            └─► 096-mvp-level-assembly (backlog)
```

`086-tiled-object-spawns` can land before or alongside `087`; both depend on the
map object schema. Generic animal/puzzle marker schema belongs to `090`.

`085`–`088` were implemented directly on `main` before story folders existed.
Their status below reflects the code, not SDD bookkeeping.

`093-hub-and-world-routing` sets up the shared session, location scenes,
companion slot, and Tiled exit/spawn schema needed by Ark construction and the
animal/taming system. Location scenes are separate fresh isometric phases: hub
is existing farm phase `3`; forest and Ark site are stub phases `4` and `5`.

`090-animal-capture-taming-core` is additive: it defines behaviour profiles,
event-driven taming rules, puzzle progress/completion/reset, capture/use
activation, session capture records, Tiled `Animals`/`Puzzles` schema, and the
world-anchored animal status label. Existing boot-time dog companion behaviour
remains until `091`.

`091-dog-tutorial-capture` is done: the dog waits fixed at the end of the forest
as the tutorial animal. It is always docile, shows its status label while on
screen, opens a tutorial dialogue on far approach with movement frozen, and is
captured with `E` using the automatic rule (no puzzle). Capture shows feedback
and a follow-up dialogue, then companion-action input activates the default
companion follow. A tutorial mission list covers approach, capture, activation,
and returning home, which transfers active animals to the farm hub. Forest
navigation remains locked with a visible prompt while Ark construction is
pending.

`094-tameable-animal-puzzle` adds the forest cow as the first mood-based
tameable animal: docile/stressed/hostile mood, call (`F`) and shout (`G`)
actions, a three-call rule, failure knockback/reset, and session-stored
progress; `095` handles activating and slowly riding the cow home, one-shot
farm homecoming, the wandering farm roster, and farm selection (one active
animal or none); `096` assembles and playtests the full first level.

---

## Status

| Story | Status | Notes |
|---|---|---|
| `085-noah-actor-and-controls` | done | Noah actor, JSON, 8-way sprites, movement and animation states |
| `086-tiled-object-spawns` | partial | Player, NPC, item, and obstacle layers read. Generic animal/puzzle marker schema belongs with `090` |
| `087-dog-companion-follow` | partial | Follow landed. Tutorial discovery/capture beat moved to `091` |
| `088-resource-harvesting` | done | Interact harvesting, HUD, outline, prompt, audio, obstacle removal |
| `093-hub-and-world-routing` | done | Session-owned materials/location/pending spawn/companion; hub phase 3 plus forest/Ark-site phases 4/5; Tiled `Exits`/`SpawnPoints`/`Landmarks`; session-spawned dog; cow-only Tiled NPCs; house placeholder |
| `089-ark-construction` | done | Single flat requirement (`6 wood, 3 stone`) with partial deposits; `Materials` collection caps + blocked resource prompts; `ark.Site` sprite states (`ark.json` + PNGs); 3-second black-screen completion return to fresh Ark site; Ark HUD; Tiled `ark` landmark; hub forest exit gated by `requires_ark_complete`; house landmark restored |
| `090-animal-capture-taming-core` | done | Behaviour profiles, event-driven `TamingRule` (`AutomaticRule`, step/puzzle rule), reusable `puzzles.Progress`, explicit `E` capture then optional `C` companion/mount activation, session capture/active records, Tiled `Animals`/`Puzzles` generic markers, world-anchored status overlay/HUD, `KeyC` companion input. No dog map content yet |
| `091-dog-tutorial-capture` | done | Dog fixed at forest end; on-screen status label; far approach dialogue with movement freeze; `E` capture with automatic taming, feedback, and companion dialogue; companion input activates default companion follow; tutorial mission list with return-home farm transfer; boot-time dog removed |
| `094-tameable-animal-puzzle` | done | Forest cow tutorial for behaviour and mood; call (`F`) and shout (`G`) actions; docile/stressed/hostile mood; three-call rule; failure knockback/reset; session progress |
| `095-mount-return-flow` | backlog | Slow one-purpose cow mount, persisted mounted routing, automatic farm clearing, one-shot farm homecoming dialogue/feedback, wandering dog/cow farm roster, single active animal selection; no Ark delivery |
| `096-mvp-level-assembly` | backlog | Full level assembly, cow gating behind dog capture phase, and playtest pass |

All open stories are refined as backlog `USER_STORY.md` only. Story folders
`090`, `091`, `094`, `095`, `096` exist; do not write `SPEC.md` or `NOTES.md`
until each story is approved and moved to `active/`. `093` was completed out of
order; future high IDs continue after it (`094` onward). `085`–`088` have no
story folders and are recorded here and in the epic instead.

---

## Next

`094-tameable-animal-puzzle` is complete. Remaining open stories are in
`backlog/` for human review; start with `095-mount-return-flow` once approved.

Only after human approval: Spec Engineer moves that single story to `active/`
and writes its `SPEC.md` and `NOTES.md`. Backlog stories remain story-only; no
specifications are written ahead of implementation.

`095` is refined for Option A: the cow is a slow one-purpose return mount; the
farm is the animal home/roster; arriving farm clears the active selection and
triggers one-shot cow homecoming feedback; dog and cow wander the farm; before
the next trip Noah selects one owned animal or none. Sandbox shows the cow
before the dog phase for now; gate it in `096`.

---

## Parking Lot

Future stories not yet written. One line each.

- Shared animal utility roles (barrier breakers, speed boosters).
- Additional regions and Ark upgrade tiers.
- Ark-site plot events (Noah speaking with God, neighbors taunting him) and a
  finale sequence where rescued animals enter the Ark.
- Gate cow visibility behind the dog capture phase (sandbox currently shows it).
- Save/load for Ark progress and rescued animals.
- Day/night or weather ambience.
- Isometric camera bounds clamping to map extents.
- Per-entity iso Z-offset for raised objects (crates, walls).
- Pump/irrigation or farming systems beyond the MVP.
- Sound design pass for harvest, build, taming, and farm homecoming.

---

## Landed Without Story Folders

- `085-noah-actor-and-controls` — Noah actor, entity JSON, 8-way sprites.
- `086-tiled-object-spawns` — partial: player, NPC, item, obstacle layers.
- `087-dog-companion-follow` — partial: dog actor and leash follow.
- `088-resource-harvesting` — tree/rock harvesting, materials HUD, prompts.
- Charged rock throw — `X` charge/release projectile with HUD bar; not a taming action.
- Wandering cow — Tiled-spawned animal placeholder adapted as the `094` tameable forest cow.

---

## Recently Completed Foundation

- `084-iso-kenney-farm-map` — Tiled-exact projection, tall sprites, sample map.
- `083-iso-game-wiring` — game-layer isometric phase + demo map.
- `082-iso-phase-scene` — kit isometric scene with draw order and camera.
- `081-iso-character-archetype` — `IsoCharacter` and actor entity.
- `080-iso-movement-skill` — WASD-to-world-axis movement.
- `079-iso-tilemap-rendering` — isometric Tiled rendering path.
- `078-iso-coordinate-math` — projection and depth-key math.
