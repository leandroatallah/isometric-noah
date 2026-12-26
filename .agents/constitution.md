# Project Constitution — Isometric Noah

Every agent in this pipeline MUST read this file before producing any output.
These constraints are non-negotiable and apply to all specs, tests, and
production code.

## Project Identity

- **Game**: Isometric Noah — real-time isometric action-adventure / puzzle /
  exploration
- **Design source of truth**: [`docs/GDD.md`](../docs/GDD.md)
- **Engine**: Ebitengine (Go)
- **Language**: Go 1.25+
- **Perspective**: pure 2D isometric projection over a flat world plane
- **Architecture**: three-layer — `engine`, `kit`, `game`; dependency rules:
  engine must not import kit or game; kit may import engine, must not import
  game; game may import both engine and kit
- **Core module**: `internal/engine/`
- **Kit module**: `internal/kit/` — genre-reusable concrete implementations;
  may import engine, must not import game
- **Game module**: `internal/game/`

## Ubiquitous Language (DDD)

Use these terms consistently across all stories, specs, and code.

### Engine and Kit Terms

| Term | Meaning | Package |
|---|---|---|
| `Actor` | An entity with a state machine (Noah, animals, companions) | `internal/engine/entity/actors` |
| `Item` | A collectible or interactable entity | `internal/engine/entity/items` |
| `Body` | A physics body with position, velocity, and collision | `internal/engine/physics/body` |
| `Space` / `BodiesSpace` | The physics world that holds and updates bodies | `internal/engine/physics/space` |
| `Scene` | A self-contained game state (menu, phase, cutscene) | `internal/engine/scene` |
| `Phase` | A playable region/level scene | `internal/game/scenes/phases` |
| `Sequence` | A scripted, frame-by-frame event chain | `internal/engine/sequences` |
| `Contract` | A Go interface in `internal/engine/contracts/` | `internal/engine/contracts` |
| `State` | A named node in an Actor's state machine | `internal/engine/entity/actors` |
| `IsoConfig` | Tile dimensions, origin, and scale for the projection | `internal/kit/isometric` |
| `IsoDepth` | Painter's-algorithm key `worldX + worldY` | `internal/kit/isometric` |

### Game Terms

| Term | Meaning | Package |
|---|---|---|
| `Noah` | The player-controlled ark builder | `internal/game/entity/actors/player` |
| `Dog` | Noah's default companion; follows him and returns after mount delivery | `internal/game/entity/actors` (planned companions package) |
| `Animal` | A tameable wild creature with hostile, skittish, or docile behaviour | `internal/game/entity/actors/animals` (planned) |
| `Companion` | The animal currently following Noah | `internal/game/entity/actors` (planned) |
| `Mount` | A rideable companion used for mobility on the return trek | `internal/game/entity/actors` (planned) |
| `ResourceNode` | A Tiled-placed harvestable obstacle (fallen timber, rock) | `internal/game/entity/resources` (planned) |
| `Harvest` | The interact action that grants material and clears the node | `internal/game/entity/resources` (planned) |
| `Ark` | The buildable hub where rescued animals live | `internal/game/ark` (planned) |
| `ArkSection` | One constructible stage of the Ark | `internal/game/ark` (planned) |
| `TamingPuzzle` | An environmental puzzle that changes an animal to docile | `internal/game/puzzles` (planned) |
| `Region` | A map area gated by Ark construction progress | `internal/game/scenes/phases` |

Planned packages are created by their first story. Do not create empty packages
in advance.

## Bounded Contexts

| Context | Package |
|---|---|
| Physics | `internal/engine/physics/` |
| Entity | `internal/engine/entity/` |
| Scene | `internal/engine/scene/` |
| Sequences | `internal/engine/sequences/` |
| Input | `internal/engine/input/` |
| i18n | `internal/engine/data/i18n/` |
| Isometric Projection | `internal/kit/isometric/` |
| Game Logic | `internal/game/` |
| Harvesting | `internal/game/entity/resources/` (planned) |
| Taming | `internal/game/entity/actors/animals/` + `internal/game/puzzles/` (planned) |
| Ark | `internal/game/ark/` (planned) |
| Kit | `internal/kit/` |

## Non-Negotiable Standards

### Architecture and Isometric Rules

- Physics, collision, resources, animal pathing, and puzzle triggers run in
  flat world XY space. Projection is for rendering and pointer hit-testing.
- Depth order is `worldX + worldY` via `draworder.SortByIsoDepth`.
- Tile dimensions come from `IsoConfig`; never hardcode tile sizes in game
  logic.
- Isometric camera and draw code must not change gameplay state.
- Taming failure is knockback + animal reset, never Game Over.
- The dog is the default companion; delivering a mount to the Ark restores the
  dog on the next outside step.
- Tiled maps are the source of spawn points, resource nodes, obstacles, and
  puzzle markers.

### Production Code

- No `_ = variable` pattern. Use the blank identifier in parameter lists:
  `func (t *T) Method(_ Type) {}`.
- No global mutable state. Inject dependencies via interfaces
  (`internal/engine/contracts/`).
- Fixed-point positions use `x16`/`y16` — always validate with
  `fp16.From16()` / `fp16.To16()`.

### Tests

- Table-driven tests for all logic with multiple input/output scenarios.
- No `ebiten.RunGame` or GPU-dependent calls in unit tests. Use
  `ebiten.NewImage(w, h)` headlessly.
- No `time.Sleep`. Use frame counters or virtual time.
- Tests must be deterministic and non-flaky.
- Mock only at system boundaries using interfaces from
  `internal/engine/contracts/`.
- Shared mocks (used across packages) → `internal/engine/mocks/`.
- Package-local mocks → `mocks_test.go` in the same package.
- Isometric projection tests must cover round-trip conversion and documented
  quantization boundaries.

### Git

- Every story maps to a feature branch: `[ID]-[short-kebab-description]`
  (e.g., `85-noah-actor`).
- Branch is created before any code is written.
- The developer owns version control. Agents commit or stage only when the user
  explicitly asks; each request covers that commit only. Never push or merge
  unless asked.
- No `Co-Authored-By` or similar AI attribution trailers in commit messages.

## Coverage Goal

80%+ across `internal/engine/`, `internal/kit/`, and `internal/game/`. The
Gatekeeper must confirm a positive coverage delta before closing any story.
Gameplay systems added for Noah (harvesting, taming, companions, Ark) start with
tests from their first story.

## Extension Hooks

Before writing a spec, check if `.agents/hooks/before_spec.md` exists. If it
does, read and follow its instructions before proceeding.
