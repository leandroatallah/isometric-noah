# Architecture Map — Isometric Noah

**Dependency rule:** `game` → `kit` → `engine`. No reverse imports.

**Design source:** [`docs/GDD.md`](../docs/GDD.md). **Projection rules:**
[ADR-010](../docs/adr/ADR-010-isometric-projection.md).

---

## Contracts (`internal/engine/contracts/`)

Interfaces only — no implementations. All cross-layer dependencies go through
contracts.

| Package | Key interfaces | Implemented by |
|---|---|---|
| `contracts/body` | `Movable`, `Collidable`, `MovableCollidable`, `BodiesSpace` | `physics/body`, `physics/space` |
| `contracts/scene` | `SceneManager`, `Navigable`, `Freezable` | `engine/scene` |
| `contracts/animation` | `Animator` | `engine/render/sprites` |
| `contracts/context` | `Context` | `engine/app` |
| `contracts/vfx` | VFX spawners | `engine/render/vfx` |
| `contracts/sequences` | `SequencePlayer` | `engine/sequences` |
| `contracts/dialogue` | `Manager`, `BackdropManager`, `DialogueLine` | `kit/ui/speech` |
| `contracts/combat` | `Damageable`, `CombatRequest`, `ProjectileManager`, `Weapon`, `Inventory` | `kit/combat` |
| `contracts/tilemaplayer` | Tilemap layer access used by scenes | `engine/render/tilemap` |

Framework-only contracts such as `reward` and `run` remain available but are
not required by Isometric Noah.

---

## Engine Layer (`internal/engine/`)

Core, game-agnostic systems. Must not import `kit` or `game`.

| Package | Role |
|---|---|
| **Entities** | |
| `entity/actors` | `Character` — base actor with state machine and `StateContributor` hook (ADR-008) |
| `entity/items` | `Item` — base collectible/interactive entity |
| **Physics** | |
| `physics/body` | `Body` — owns fp16 position, shape, collision callbacks |
| `physics/space` | `Space` — holds bodies, resolves collisions |
| `physics/movement` | Movement models: platformer, top-down, beat-em-up, altitude |
| `physics/skill` | Generic physics skills (`JumpSkill`, `DashSkill`, `HorizontalMovementSkill`, `ShootingSkill`) |
| `physics/tween` | Interpolation helpers for dashes and motion |
| **Scenes and sequences** | |
| `scene` | `SceneManager`, scene lifecycle, transitions, `TilemapScene`, freeze frame |
| `scene/pause` | Generic pause overlay |
| `sequences` | Scriptable frame-by-frame commands (actor, camera, music, VFX, dialogue) |
| **Input** | |
| `input` | Directional input, last-pressed-wins axis, commands |
| `input/pointer` | Pointer/mouse abstraction |
| **Rendering** | |
| `render/camera` | Camera, bounds, smoothing, shake |
| `render/sprites` | Sprite animation and factories |
| `render/tilemap` | Tiled tilemap parsing, collision, isometric orientation |
| `render/draworder` | Z-order sorting, including `SortByIsoDepth` |
| `render/particles`, `render/vfx`, `render/vfx/text` | VFX for impact, harvest, and UI feedback |
| `render/skin`, `render/screenutil` | Actor appearance and screen effects |
| **Data and config** | |
| `data/i18n` | `I18nManager` — loads `assets/lang/{langCode}.json` |
| `data/config` | `AppConfig` — resolution, physics, audio, debug flags |
| `data/schemas` | JSON schemas for actors, items, skills |
| `data/jsonutil`, `data/datamanager` | JSON parsing and asset loading |
| **Audio and utilities** | |
| `audio` | Music/SFX manager with looping |
| `utils/fp16` | Fixed-point 16.16 arithmetic |
| `utils/timing` | Frame-based timing |
| **App and debug** | |
| `app` | `Game`, `AppContext`, slow-mo, fast-forward, sequence skip |
| `debug` | Runtime debug flag registry and overlay |
| `mocks` | Shared test mocks for contracts |

---

## Kit Layer (`internal/kit/`)

Genre-reusable concrete implementations. Imports `engine`, must not import
`game`.

| Package | Role |
|---|---|
| `isometric` | `IsoConfig`, `WorldToScreen`, `ScreenToWorld`, `IsoDepth`, tile projection |
| `actors/isometric` | `IsoCharacter` — actor wrapper with world/screen position and iso movement |
| `skills` | `IsoMovementSkill`, eight-direction movement, jump, dash, shooting, click-to-move |
| `scenes/phases/isometric` | Isometric phase scene: projection install, iso draw order, camera follow, shadows |
| `scenes/phases/platformer` | Platformer sample scene (framework smoke test) |
| `scenes/phases/beatemup` | Beat-em-up sample scene composed by the iso scene for physics/pause/goals |
| `scenes/phases/pausemenu` | Reusable pause menu |
| `actors/platformer`, `actors/beatemup` | Sample actor archetypes from the framework |
| `combat/` | Weapons, projectiles, melee, inventory, faction-gated damage |
| `states/` | Genre-reusable actor state implementations |
| `render/shadow` | Oval ground shadows for airborne actors |
| `ui/speech` | Dialogue manager with portraits and choices |
| `deckbuilder` | Optional drafting utility (not used by this game) |

---

## Game Layer (`internal/game/`)

Project-specific code. Wires kit + engine to Isometric Noah art, levels, and
rules.

| Package | Role |
|---|---|
| `app/` | Config, scene registration, phase list, audio setup |
| `ark` | Flat Ark construction requirement, partial deposits, caps sync, and Ark-site interactable/sprite states |
| `entity/actors/player` | Noah actor and inherited sample characters |
| `entity/actors/animals` | Animal behaviour profiles, event-driven taming rules, capture/use interaction, and status overlay |
| `entity/actors/states` | Game-specific state wiring |
| `entity/items` | Items, power-ups, and interactables, including shared capped materials |
| `entity/obstacles` | Obstacle rectangles and Tiled collision objects |
| `puzzles` | Reusable puzzle progress and step-backed taming rule |
| `scenes/phases/isometric` | Isometric Noah phase wiring and player factory |
| `scenes/phases/platformer`, `scenes/phases/beatemup` | Framework sample phases kept as regression fixtures |
| `ui/` | Game HUD (resources, Ark, prompts, world-anchored status labels) and speech presentation |

### Planned Noah packages

These are created by their first story; do not scaffold empty packages.

| Package | Role |
|---|---|
| `entity/resources` | Tiled resource nodes, harvest interaction, material counts |
| `entity/actors/companions` | Dog follow behaviour, mount/companion switching |

---

## Dataflow (one frame)

```
[Input]
  → movement skill (IsoMovementSkill)
  → Actor.Update()
      → StateContributors polled (skill-driven states)
      → handleState() → state transition
      → MovementModel.Update()
          → Body velocity applied in world XY
          → Space.ResolveCollisions()
              → OnTouch / OnBlock callbacks
  → Sequences.Update() (scripted events)
  → UI.Update() (menus, tooltips, overlays)
  → Scene.Draw()
      → Camera transform
      → Iso projection: WorldToScreen(world, altitude)
      → Draw order: SortByIsoDepth(worldX + worldY)
      → Sprites / tilemap / VFX / particles
      → UI overlays
  → Final screen presenter
```

---

## Testing

Run `go test ./...` for the current suite. Isometric tests cover projection
round-trips, depth sorting, scene wiring, and headless rendering. Gameplay
stories must add tests for every new resource, animal, Ark, and puzzle rule.
See [`.agents/TESTING.md`](../.agents/TESTING.md).
