# Isometric Noah — Entry Point

Isometric Noah is a real-time isometric action-adventure in Go + Ebitengine:
harvest resources, expand the Ark, open regions, and tame animals. Physics runs
in flat world XY; the diamond-grid projection is render-only.

See `AGENTS.md` for coverage priorities, gameplay invariants, code style, and
story management scripts.

## Context Map

Where to find persistent context across sessions:

| Need                                                   | Source                                         |
| ------------------------------------------------------ | ---------------------------------------------- |
| Game design, systems, loop, MVP                        | `docs/GDD.md`                                  |
| Why a design decision was made                         | `docs/adr/`                                    |
| Isometric projection rules                             | `docs/adr/ADR-010-isometric-projection.md`     |
| Ubiquitous language + non-negotiable standards         | `.agents/constitution.md`                      |
| Active / backlog / done stories                        | `.agents/work/`                                |
| Active epic (goal, AC, child stories)                  | `.agents/work/epics/isometric-noah/EPIC.md`    |
| Cross-story sequencing (what to do next, dependencies) | `.agents/work/epics/isometric-noah/ROADMAP.md` |
| Epic index (what epics exist)                          | `.agents/work/ROADMAP.md`                      |
| Testing patterns + coverage priorities                 | `AGENTS.md`                                    |
| Engine internals                                       | `internal/engine/README.md`                    |
| Kit components                                         | `internal/kit/README.md`                       |

## Claude Code Notes

- Sub-agents are defined in `.claude/agents/` (generated from `.agents/agents/`
  via `scripts/sync-agents.sh`).
- Skills are in `.claude/skills/` (generated from `.agents/skills/` via
  `scripts/sync-skills.sh`).
- Do not edit `.claude/agents/` or `.claude/skills/` directly — edit the sources
  in `.agents/` and re-run the sync scripts.
