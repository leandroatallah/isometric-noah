---
name: doc-update
description: Guidelines for writing and updating project documentation files based on the current user story.
---


# Documentation Update

When a story adds, changes, or removes behaviour, the relevant docs must be updated as part of the same story — not as a follow-up.

## Which Agent Is Responsible

- **Implementer**: updates inline code docs (package `README.md`, `internal/engine/README.md`, `internal/game/README.md`, `internal/engine/physics/README.md`) when the implementation changes a public API, adds a new component, or removes one.
- **Gatekeeper**: verifies that docs are consistent with the final implementation before closing the story. Rejects if docs are stale.

## What to Update

| Changed | Doc to update |
|---|---|
| New engine component or package | `internal/engine/README.md` |
| New game component or package | `internal/game/README.md` |
| New physics mechanic | `internal/engine/physics/README.md` |
| New non-obvious design decision | `docs/adr/ADR-NNN-<slug>.md` + link in `README.md` |
| New agent skill | `.agents/WORKFLOW.md` or `.agents/TESTING.md`, whichever owns the rule |
| Coverage priorities changed | `.agents/TESTING.md` → "Coverage Priorities" |
| Story management scripts changed | `AGENTS.md` → "Story Scripts" |

## Rules

- **Never bloat `README.md` or `AGENTS.md`**. If the content is longer than a short paragraph, create a dedicated file and add a single-line reference in the main doc.
- **ADRs are append-only**. Never edit an existing ADR. If a decision is superseded, create a new ADR that references the old one.
- **Coverage priorities in `.agents/TESTING.md` must reflect reality**. Update them when the Gatekeeper's coverage check changes the priority order.

## Adding a New ADR

1. Run `ls docs/adr/` to find the next number.
2. Create `docs/adr/ADR-NNN-<short-slug>.md` using the template below.
3. Add a one-line entry to the `docs/adr/` list in `README.md`.

```markdown
# ADR-NNN — <Title>

## Status
Accepted

## Context
<Why this decision was needed.>

## Decision
<What was decided.>

## Consequences
<Trade-offs and implications.>
```

## Adding a New Engine or Game Component

Add a bullet to the relevant section of `internal/engine/README.md` or `internal/game/README.md`. Keep it to one or two lines — link to the source file or an ADR for details.

## Updating Coverage Priorities

After the Gatekeeper confirms a positive delta, update `.agents/TESTING.md` → "Coverage Priorities" only if the priority order changed. Do not duplicate a coverage table in `AGENTS.md`.
