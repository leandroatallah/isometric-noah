# Isometric Noah — Claude Code Entry Point

Canonical agent instructions live in `AGENTS.md`; rules live in `.agents/`.

Read on demand:
- `.agents/constitution.md` — non-negotiable standards, invariants, code style, Git rules.
- `.agents/TESTING.md` — test patterns and coverage priorities.
- `.agents/WORKFLOW.md` — pipeline and fast path.
- `docs/GDD.md`, `docs/adr/`, `.agents/work/` — only when relevant to the task.

## Claude Code Notes

- Sub-agents are generated from `.agents/agents/` by `scripts/sync-agents.sh`.
- Skills are generated from `.agents/skills/` by `scripts/sync-skills.sh`.
- Do not edit `.claude/agents/` or `.claude/skills/` directly.
