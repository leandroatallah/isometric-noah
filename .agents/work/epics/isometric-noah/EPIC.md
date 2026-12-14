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

- Noah spawns in a Tiled isometric level and moves with `WASD`; sprite depth is
  correct against trees, rocks, and Ark structures.
- Noah finds the dog near the spawn; the dog follows as the default companion.
- Fallen timber blocks the path. Interacting with it harvests wood and clears
  the obstacle in one action.
- Depositing wood at the Ark raises its initial framework and visibly advances
  the construction stage.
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
| Tiled `.tmj` loading and iso draw path | `internal/engine/render/tilemap` |
| Depth sort | `internal/engine/render/draworder` |

## Planned Child Stories

IDs are provisional. Create each folder with
`bash scripts/story.sh new <id-slug>` when the story is scheduled, then update
this table.

| Story | Status | Notes |
|---|---|---|
| `085-noah-actor-and-controls` | planned | Replace demo cody with the Noah actor; movement, animation states, entity JSON |
| `086-tiled-object-spawns` | planned | Read spawn points, resource nodes, and puzzle markers from Tiled object layers |
| `087-dog-companion-follow` | planned | Dog actor, follow behaviour, tutorial discovery beat |
| `088-resource-harvesting` | planned | Harvest timber/stone, material counts, clear obstacle, feedback VFX |
| `089-ark-construction` | planned | Deposit resources, Ark section stages, visual progress, region unlock |
| `090-animal-taming-puzzle` | planned | Skittish animal states, environmental puzzle, knockback + reset |
| `091-mount-return-flow` | planned | Mount control, Ark delivery, dog rejoin, animal housed |
| `092-mvp-level-assembly` | planned | Assemble the full first level in Tiled and run a playtest pass |

## Out of Scope

- Additional animal species and shared utility roles beyond the first mount
- Save/load and persistent progression across sessions
- Multi-floor elevation and isometric depth-lane collision
- Combat-heavy encounters or boss fights
- Final production art; placeholder sprites are acceptable until the loop is
  proven
- Networked or multiplayer features

## Design References

- [GDD](../../../../docs/GDD.md)
- [ADR-010 isometric projection](../../../../docs/adr/ADR-010-isometric-projection.md)
- `internal/kit/isometric` package docs
