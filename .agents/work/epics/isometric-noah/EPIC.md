# Epic: Isometric Noah — MVP

> **Status:** Complete. MVP stories through `096` are done. The post-MVP animal
> roster work (`098`–`104`) lives in the
> [Animal Behavior and Species](../animal-behavior-and-species/EPIC.md) epic.

## Goal

Turn the isometric framework demo into the first playable vertical slice
described in the [GDD](../../../../docs/GDD.md): build the Ark to unlock the
forest, capture and activate the tutorial dog, tame a skittish animal, slowly
ride it home to the farm, and grow the wandering farm roster while choosing one
active animal or none per trip.

The engine, kit, and isometric renderer already exist. This epic adds only the
game-specific actors, Tiled integration, resources, Ark, animal capture/taming
rules, behaviour-status feedback, and level assembly.

## Acceptance Criteria

- Noah spawns in the house hub and moves with `WASD`; sprite depth is correct
  against trees, rocks, and Ark structures.
- Noah travels between separate hub, forest, and Ark-site scenes through Tiled
  exits, carrying materials and the active companion across locations.
- Noah starts in the house hub without a companion. While Ark construction is
  pending, forest navigation is disabled and the locked forest exit shows a
  locked prompt.
- Noah reaches the end of the forest once the Ark is complete and finds the
  dog fixed in place there. The dog is always docile, shows status feedback
  when on screen, opens a tutorial dialogue on far approach with movement
  frozen, and is captured by pressing `E` with no puzzle (automatic taming
  rule). Capture shows feedback and a follow-up dialogue; Noah then presses the
  companion-action input to activate the dog as the default companion, which
  follows him. A tutorial mission list covers approach, capture, activation,
  and returning home, where the dog joins the wandering farm roster and the
  active selection clears.
- Every animal must be captured before it can be used or join the wandering
  farm roster. Not every animal is usable as companion or mount; some are
  capture-only.
- Animal behaviour is separate from capture/use lifecycle. Mood (docile,
  stressed, hostile) drives wild reactions. Call (`F`) and shout (`G`) are
  separate vocal actions for different animals. Taming is an event-driven
  interface with replaceable rule implementations (automatic, call, puzzle,
  area, etc.); rules track progress, complete once, and reset on failure
  without Game Over.
- A world-anchored status label above each animal shows its current
  mood/behaviour/status while the animal is visible on screen and when it
  changes.
- Fallen timber blocks the path. Interacting with it harvests wood and clears
  the obstacle in one action.
- Harvesting stops for a resource once enough is held for the Ark requirement,
  and the node prompt explains that the resource is enough for the Ark.
- Depositing at the Ark accepts partial payments toward one flat requirement
  (`6 wood, 3 stone`). Completing it triggers a black-screen construction
  beat, then returns to the Ark site with the larger completed Ark sprite.
- Ark completion opens access to the forest, the first animal sector.
- A skittish animal can be captured via its configured taming rule. The forest
  cow is docile when Noah is far, stressed when he approaches, and docile again
  after a call (`F`). Three calm calls tame it; `E` then captures it. A
  too-fast approach, stepping too close, or a shout (`G`) makes it hostile,
  knocks Noah back, resets the animal and its progress, and lets Noah try again
  after moving out of range; there is no Game Over.
- After capture, a usable animal must be activated by approaching and pressing
  the companion-action input; the slow cow mount is a one-purpose mount used
  to return home to the farm, not a later traversal upgrade.
- Reaching the farm with a new animal triggers one-shot homecoming dialogue and
  positive feedback and adds it to the wandering farm roster. Arriving farm
  clears the active selection; before the next trip Noah chooses one owned
  animal (dog following or cow mount) or none. The dog stays owned at the farm
  and is never deleted when the cow is mounted. The Ark site remains
  construction/plot-event only, with no animal delivery.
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

All child stories through `096` are complete. No open stories remain in this
epic; the animal roster stories (`098`–`104`) moved to the
[Animal Behavior and Species](../animal-behavior-and-species/EPIC.md) epic.

`085`–`088` landed directly on `main` before their story folders were opened, so
their implementation is recorded here and in the roadmap rather than under
`.agents/work/done/`. `086` and `087` are partial; their remaining work is noted
below.

| Story | Status | Notes |
|---|---|---|
| `085-noah-actor-and-controls` | done | Noah actor, entity JSON, 8-way sprites, movement and animation states wired into the isometric phase |
| `086-tiled-object-spawns` | partial | Reads `PlayerStart`, `NPCs`, `Items`, and `Obstacles` layers. Generic animal/puzzle marker schema belongs with `090` |
| `087-dog-companion-follow` | partial | Dog actor, follow steering, and previous hub spawn landed. Tutorial discovery/capture beat moved to `091` |
| `088-resource-harvesting` | done | Trees and rocks spawn from Tiled, interact with `E`, grant shared wood/stone, clear the obstacle, and show prompt, outline, HUD, animation, and audio feedback |
| `093-hub-and-world-routing` | done | Session-owned materials/location/pending spawn/companion; phase 3 farm remains hub/sandbox with house landmark; phases 4/5 load fresh forest and Ark-site maps; Tiled `Exits`/`SpawnPoints`/`Landmarks` with `E`; dog companion session-spawned in every location; cow remains the only Tiled NPC |
| `089-ark-construction` | done | Single flat Ark requirement (`6 wood, 3 stone`) with partial deposits, resource collection caps and blocked prompts, `ark.Site` sprite states (`ark.json` + PNGs), 3-second black-screen completion return, Ark HUD, Tiled `ark` landmark, gated forest exit, shared `Session` state, and tree chop shake reset |
| `090-animal-capture-taming-core` | done | Animal behaviour profiles, event-driven taming-rule interface (`AutomaticRule` + puzzle step rule), reusable puzzle progress/completion/reset, capture/use activation lifecycle, session records, Tiled `Animals`/`Puzzles` generic markers, world-anchored status overlay/HUD, and `KeyC` companion input. No dog map content yet |
| `091-dog-tutorial-capture` | done | Dog fixed at forest end; on-screen status label; far approach dialogue with movement freeze; `E` capture with automatic taming, feedback, and companion dialogue; companion activation makes dog default companion/follows; tutorial mission list with return-home farm transfer; boot-time dog companion removed |
| `094-tameable-animal-puzzle` | done | Forest cow tutorial for behaviour and mood; call (`F`) and shout (`G`) actions; docile/stressed/hostile mood; three-call rule; failure knockback/reset; session progress; captured cow marked for `095` |
| `095-mount-return-flow` | done | Slow one-purpose cow mount, persisted mounted routing, farm-entry active clearing, one-shot cow homecoming dialogue/feedback, wandering dog/cow farm roster, single active animal selection, unmounted-return reset, forest cow exit gating; no Ark delivery |
| `096-mvp-level-assembly` | done | Assemble and validate full first level on existing hub/Ark-site/forest maps; gate forest cow behind completed dog tutorial; documented playtest script and deterministic route/map/flow coverage; no Ark delivery |

## Landed Ahead of Plan

These changes are on `main` but were not separate child stories:

- **Charged rock throw** (`X` hold and release) with a charge bar, projectile
  damage, and VFX. It is not a taming action in the MVP.
- **Wandering cow NPC** spawned from the Tiled `NPCs` layer. It is the
  placeholder for the `094` tameable forest cow; the hub cow stays decorative.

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
