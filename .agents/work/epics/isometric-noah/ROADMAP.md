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
                                      └─► 095-mount-return-flow (done)
                                            └─► 096-mvp-level-assembly (done)
                                                  └─► 097-speakable-npcs (done)
                                                        └─► 098-define-animal-species-and-roles (design spec)
                                                              ├─► 099-animal-species-data-and-8dir-sprites
                                                              │     ├─► 100-barrier-breaker-role-and-barrier-items
                                                              │     ├─► 101-throw-item-cycle-and-food
                                                              │     │     └─► 103-wolf-food-taming
                                                              │     └─► 102-shared-call-mood-rule-horse-and-goat
                                                              └─► 104-animal-map-examples-and-forest-expansion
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
| `095-mount-return-flow` | done | Slow one-purpose cow mount, persisted mounted routing, farm-entry active clearing, one-shot cow homecoming dialogue/feedback, wandering dog/cow farm roster, single active animal selection, unmounted-return reset, forest cow exit gating; no Ark delivery |
| `096-mvp-level-assembly` | done | Full first-level assembly, cow gated behind completed dog tutorial, existing forest cow encounter, mounted farm homecoming, map/route validation, playtest script; no Ark delivery |
| `097-speakable-npcs` | done | Generic unnamed human NPCs, 0-2 random at hub/Ark site from data file, placeholder shared sprite, non-blocking wander, `[E] Talk` in touch range, repeat data lines via dialogue box, speaker-only dialogue freeze, exits win over NPCs, session talked state |
| `098-define-animal-species-and-roles` | backlog | Design decision record in SPEC.md: 5 species (dog, cow, horse, goat, wolf), uses, barrier-breaker role, taming rules, food/throw items, art rules, map examples; implementation split into 099-104 |
| `099-animal-species-data-and-8dir-sprites` | backlog | Species JSON, typed loader, 32x32 4-dir idle+walk final art for 5 species, dog/cow art update, remove hurt/die |
| `100-barrier-breaker-role-and-barrier-items` | backlog | Shared role model, barrier `Items` parsing, `E` break with active goat companion, persistent broken barriers in session |
| `101-throw-item-cycle-and-food` | backlog | Session food (start 99), `Q` throw-item cycle, HUD selected item, `X` food throw with landing event, food pickup |
| `102-shared-call-mood-rule-horse-and-goat` | backlog | Shared call/shout mood rule for cow/horse/goat variants; horse avoid move and fast mount; goat charge+knockback |
| `103-wolf-food-taming` | backlog | Capture-only wolf, hostile/F calm flow, food walk inside vision radius, 3-step offer rule, `E` capture |
| `104-animal-map-examples-and-forest-expansion` | backlog | Example barriers and food pickups in current maps, forest size increase if needed, map validation tests |

Story folders `090`, `091`, `094`, `095`, `096` exist. `093` was completed out of
order; future high IDs continue after it (`094` onward). `085`–`088` have no
story folders and are recorded here and in the epic instead. Story folders
`098`–`104` are in backlog with full scopes; `098` holds the design spec.

---

## Next

The MVP first-level loop through `096-mvp-level-assembly` is complete: hub
start, Ark construction gate, forest dog tutorial, dog-gated forest cow,
mounted cow homecoming, farm roster selection, and construction-only Ark site.
`097-speakable-npcs` is done. `098-define-animal-species-and-roles` now holds
the full animal roster decision spec. Stories `099`–`104` are ready for human
review and implementation.

`096` was assembled around Option A: the existing forest cow area is used (no
new map/phase); the cow is hidden until the dog tutorial is complete (dog
captured, activated, and homed at the farm); mounting and riding the cow home
triggers one-shot farm homecoming, farm roster spawning, and active clearing;
the Ark site remains construction/plot-event only with no animal delivery.

---

## Parking Lot

Future stories not yet written. One line each.

- Shared animal utility roles (barrier breakers, speed boosters).
- Additional regions and Ark upgrade tiers.
- Ark-site plot events (Noah speaking with God, neighbors taunting him) and a
  finale sequence where rescued animals enter the Ark.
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
