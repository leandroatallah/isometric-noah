# Epic: Isometric Noah — MVP

## Goal

Turn the isometric framework demo into the first playable vertical slice
described in the [GDD](../../../../docs/GDD.md): find the dog, harvest timber,
raise the Ark framework, tame a skittish animal, ride it home, and advance the
Ark while the dog rejoins Noah.

The engine, kit, and isometric renderer already exist. This epic adds only the
game-specific actors, Tiled integration, resources, Ark, taming puzzles, and
level assembly.

## Acceptance Criteria

- Noah spawns in the house hub and moves with `WASD`; sprite depth is correct
  against trees, rocks, and Ark structures.
- Noah travels between separate hub, forest, and Ark-site scenes through Tiled
  exits, carrying materials and the active companion across locations.
- Noah finds the dog near the spawn; the dog follows as the default companion.
- Fallen timber blocks the path. Interacting with it harvests wood and clears
  the obstacle in one action.
- Harvesting stops for a resource once enough is held for the Ark requirement,
  and the node prompt explains that the resource is enough for the Ark.
- Depositing at the Ark accepts partial payments toward one flat requirement
  (`6 wood, 3 stone`). Completing it triggers a black-screen construction
  beat, then returns to the Ark site with the larger completed Ark sprite.
- Ark completion opens access to the first animal sector.
- A skittish animal can be calmed by manipulating the environment (gate,
  switch, or companion action). A wrong approach knocks Noah back and resets the
  animal to its puzzle sector; there is no Game Over.
- The tamed animal immediately becomes rideable and is used to return to the
  Ark.
- Delivering the animal houses it at the Ark, restores the dog as the active
  companion on the next outside step, and persists the animal visually.
- All gameplay rules run in world space and are covered by deterministic tests.
- Existing platformer and beat-em-up sample phases still pass regression tests.

## Foundation Already Available

| Capability | Location |
|---|---|
| Isometric projection | `internal/kit/isometric` |
| Isometric actor | `internal/kit/actors/isometric` |
| Isometric movement | `internal/kit/skills/iso_move.go` |
| Isometric phase scene | `internal/kit/scenes/phases/isometric` |
| Game phase wiring | `internal/game/scenes/phases/isometric` |
| Tiled `.tmj` loading, exits, spawns, and landmarks | `internal/engine/render/tilemap` |
| World session and location routing | `internal/game/world` |
| Depth sort | `internal/engine/render/draworder` |

## Child Stories

IDs are provisional. Create each folder with
`bash scripts/story.sh new <id-slug>` when the story is scheduled, then update
this table.

`085`–`088` landed directly on `main` before their story folders were opened, so
their implementation is recorded here and in the roadmap rather than under
`.agents/work/done/`. `086` and `087` are partial; their remaining work is noted
below.

| Story | Status | Notes |
|---|---|---|
| `085-noah-actor-and-controls` | done | Noah actor, entity JSON, 8-way sprites, movement and animation states wired into the isometric phase |
| `086-tiled-object-spawns` | partial | Reads `PlayerStart`, `NPCs`, `Items`, and `Obstacles` layers. Puzzle-marker schema not defined yet; defer to `090` |
| `087-dog-companion-follow` | partial | Dog actor, Tiled spawn, and leash follow landed. Tutorial discovery beat deferred; the dog follows from the start |
| `088-resource-harvesting` | done | Trees and rocks spawn from Tiled, interact with `E`, grant shared wood/stone, clear the obstacle, and show prompt, outline, HUD, animation, and audio feedback |
| `093-hub-and-world-routing` | done | Session-owned materials/location/pending spawn/companion; phase 3 farm remains hub/sandbox with house landmark; phases 4/5 load fresh forest and Ark-site maps; Tiled `Exits`/`SpawnPoints`/`Landmarks` with `E`; dog companion session-spawned in every location; cow remains the only Tiled NPC |
| `089-ark-construction` | done | Single flat Ark requirement (`6 wood, 3 stone`) with partial deposits, resource collection caps and blocked prompts, `ark.Site` sprite states (`ark.json` + PNGs), 3-second black-screen completion return, Ark HUD, Tiled `ark` landmark, gated forest exit, shared `Session` state, and tree chop shake reset |
| `090-animal-taming-puzzle` | planned | Skittish animal states, environmental puzzle, knockback + reset. Cow wanderer and charged rock throw are already in place as precursors |
| `091-mount-return-flow` | planned | Mount control, Ark delivery, dog rejoin, animal housed |
| `092-mvp-level-assembly` | planned | Assemble the full first level in Tiled and run a playtest pass. Fold the dog discovery beat in here if it stays out of `087` |

## Landed Ahead of Plan

These changes are on `main` but were not separate child stories:

- **Charged rock throw** (`X` hold and release) with a charge bar, projectile
  damage, and VFX. Treat it as a `090` puzzle tool unless the taming design
  changes.
- **Wandering cow NPC** spawned from the Tiled `NPCs` layer. It is a placeholder
  animal for `090`; it has no taming states yet.

## Out of Scope

- Additional animal species and shared utility roles beyond the first mount
- Save/load, persistent progression across sessions, time travel, and house
  interior beyond the hub landmark
- Multi-floor elevation and isometric depth-lane collision
- Combat-heavy encounters or boss fights
- Final production art; placeholder sprites are acceptable until the loop is
  proven
- Networked or multiplayer features

## Design References

- [GDD](../../../../docs/GDD.md)
- [ADR-010 isometric projection](../../../../docs/adr/ADR-010-isometric-projection.md)
- `internal/kit/isometric` package docs
