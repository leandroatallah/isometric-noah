# Isometric Noah

A real-time isometric action-adventure built in Go with Ebitengine. Noah
explores a hand-authored pixel-art world, harvests wood and stone, expands the
Ark, opens new regions, and solves behavioural puzzles to tame animals and bring
them home.

The project is in active development. The engine, kit, and isometric renderer
are functional; the first playable slice is being built story by story.

## Current State

- Isometric diamond-grid rendering with Tiled `.tmj` maps.
- World-space movement projected to screen space (`internal/kit/isometric`).
- Depth sorting by world `x + y` for correct occlusion.
- Reusable engine and kit layers for scenes, actors, physics, sequences, audio,
  input, VFX, and UI.
- Playable demo: **Isometric Farm** (phase 3) using the Kenney isometric sample
  map, placeholder Noah player sprites, a dog companion spawned from the Tiled
  `NPCs` layer that follows Noah, and a wandering cow placeholder.

Noah movement, companion follow, key-action harvesting, Ark construction, and
the charged rock throw are wired: press `E` near a tree or rock to chop or mine
it, and the top-left HUD tracks wood and stone. The target resource gets a
highlight outline and a bottom-center action prompt. Rocks grant stone when they
are removed. Rocks stop granting stone once enough is held for the Ark, and the
prompt explains why. Trees stay choppable to clear the path, but grant no wood
past the cap. Hold `X` to charge a rock throw and release it to fire;
a small bar above Noah shows the charge. Travel between the hub, forest, and Ark
site through Tiled exits: deposit partial loads at the Ark site toward its flat
`6 wood, 3 stone` requirement, then return after the construction transition to
see the completed Ark. Animal taming and mount systems are planned in the
[Isometric Noah epic](.agents/work/epics/isometric-noah/EPIC.md).

## Gameplay Loop

```
Explore → Harvest wood / stone → Build the Ark
   ↑                                      ↓
   └── Tame animals ← Explore new regions ← Unlock paths
                    ↓
             Return to the Ark
```

- **Harvest:** Fallen trees and rocks are both resources and obstacles. Clearing
  them opens the path.
- **Build:** Deposit partial loads at the Ark toward its single requirement
  list; completion reveals the larger Ark after a short black-screen beat.
- **Tame:** Solve environmental puzzles; hostile or skittish animals become
  docile companions or mounts.
- **Return:** Ride the new animal home. The dog rejoins Noah as the default
  companion; the rescued animal stays on the Ark.

Failure is gentle: a hit causes knockback and the animal resets to its puzzle
sector. There are no punishing Game Over screens.

## Controls

| Action | Current input |
|---|---|
| Move | `WASD` / arrow keys |
| Interact / harvest | `E` |
| Throw rock | Hold `X`, release to throw |
| Pause | `Esc` |
| Debug flag overlay | `F1` |
| Debug action menu (complete Ark instantly, start from a checkpoint) | `F7` |

Jump and companion ability are part of the roadmap and are not wired into the
demo yet.

## Getting Started

Requirements: Go 1.25 or later.

```bash
go run main.go
```

The demo boots into the menu; choose the **Isometric Farm** phase. For the
framework smoke test, the platformer and beat-em-up sample phases remain
available.

```bash
go test ./...                 # run all tests
go test -cover ./...          # coverage report
go run scripts/next-id.go     # next available story ID
bash scripts/story.sh status  # story lanes
```

## Project Structure

```
internal/engine/   Reusable engine: physics, scenes, actors, rendering, audio
internal/kit/      Genre-reusable implementations: isometric, skills, combat, UI
internal/game/     Isometric Noah wiring: player, phases, assets, rules
assets/            Sprites, tilemaps, fonts, audio, entity JSON
docs/              GDD, ADRs, reporting guides
.agents/work/      Epics, stories, roadmap, history, and SDD pipeline state
```

Dependency rule: `game` → `kit` → `engine`. The engine never imports the kit or
game layers.

## Documentation

- **[GDD](docs/GDD.md)** — game design, systems, loop, and MVP definition.
- **[Epic](.agents/work/epics/isometric-noah/EPIC.md)** — current implementation
  scope and acceptance criteria.
- **[Roadmap](.agents/work/epics/isometric-noah/ROADMAP.md)** — story sequencing
  and dependencies.
- **[Workflow](.agents/WORKFLOW.md)** — Story Architect → Spec Engineer →
  Implementer → Gatekeeper, plus the small-change fast path.
- **[Agent guidelines](AGENTS.md)** — router for rules, workflow, and story
  scripts.
- **[Constitution](.agents/constitution.md)** — non-negotiable standards and
  ubiquitous language.
- **[Architecture map](.agents/ARCHITECTURE_MAP.md)** — package responsibilities.
- **[ADRs](docs/adr/)** — non-obvious architecture decisions, including the
  [isometric projection](docs/adr/ADR-010-isometric-projection.md).
- **[History](.agents/work/HISTORY.md)** — lasting decisions and lessons from
  Firefly-era stories `001`–`077`.
- `internal/engine/README.md` — engine component overview.
- `internal/kit/README.md` — kit component overview.

## License

MIT
