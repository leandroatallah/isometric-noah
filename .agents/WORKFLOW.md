# Spec-Driven Development (SDD) Pipeline

**Scope:** Pipeline stages, story folder format, PROGRESS.md rules. Testing patterns → `.agents/TESTING.md`. Standards → `.agents/constitution.md`.

A multi-agent workflow for implementing features with formal specification and TDD. The spec is the source of truth — code is its expression.

## Design Source

Every feature must trace back to the game design in [`docs/GDD.md`](../docs/GDD.md)
or to a documented decision in `docs/adr/`. If a request contradicts the GDD,
raise the conflict before writing a spec.

## Entry Point

Any feature request, task, or improvement idea. The pipeline starts from a human-readable description.

## Story Folder Convention

Each story moves through the pipeline as a self-contained folder:

```
.agents/work/
├── backlog/[ID]-[slug]/
│   ├── USER_STORY.md   ← written by Story Architect
│   └── PROGRESS.md     ← pipeline status tracker
├── active/[ID]-[slug]/
│   ├── USER_STORY.md
│   ├── SPEC.md         ← written by Spec Engineer (agent-optimized)
│   ├── NOTES.md        ← written by Spec Engineer (human context)
│   └── PROGRESS.md
└── done/[ID]-[slug]/
    ├── USER_STORY.md
    ├── SPEC.md
    ├── NOTES.md
    └── PROGRESS.md
```

`PROGRESS.md` is the single source of truth for **per-story pipeline state**. Every agent updates it before finishing.

For **cross-story sequencing** (what to work on next, dependencies between stories), see the active epic's `ROADMAP.md` under `.agents/work/epics/[epic]/ROADMAP.md`. The epic index is at [`.agents/work/ROADMAP.md`](work/ROADMAP.md). Story IDs do not imply execution order.

## PROGRESS.md Format

```markdown
# PROGRESS — [ID]-[slug]

**Status:** 🔄 Active   (or ✅ Done)

## Pipeline State

- [x] Story Architect
- [x] Spec Engineer
- [-] Mock Generator   ← Use [-] for Skipped; add one-line reason inline
- [/] TDD Specialist   ← Use [/] for In Progress
- [ ] Feature Implementer
- [ ] Workflow Gatekeeper
```

**Rules:**
- Checklist only — no log entries, no timestamps, no narrative.
- Mark `[/]` when starting a stage; `[x]` when done; `[-]` when skipping with a one-line reason on the same line.
- If you need to record a design decision or notable finding, add it to `NOTES.md` instead.

## Pipeline Stages

### 1. Story Architect (`@story-architect`)
Translates the feature request into a User Story with Acceptance Criteria using DDD ubiquitous language.
- Creates `backlog/[ID]-[slug]/USER_STORY.md` and `PROGRESS.md`.

### 2. Spec Engineer (`@spec-engineer`)
Transforms the story into a Technical Specification: interface contracts, state machine transitions, pre/post-conditions.
- Moves folder from `backlog/` to `active/` using `bash scripts/story.sh start <id-slug>`.
- Writes `SPEC.md` (agent-optimized, token-efficient) and `NOTES.md` (human context: design tradeoffs, risks, future hooks), updates `PROGRESS.md`.

**SPEC.md vs NOTES.md:**

| File | Audience | Content |
|---|---|---|
| `SPEC.md` | Agents | Signatures, pseudocode, `pre/act/post` test triples, post-conditions. No prose rationale. |
| `NOTES.md` | Humans | **Design Choices** (why we chose X over Y; non-obvious constraints). **Risks** (quantization, regressions, gotchas). **Future** (brief list of out-of-scope work). **Playtest** (see below). Max 1 page. Drop: investigation findings (in SPEC + git blame) and exploration details. |

**NOTES.md — Playtest section:**

Add a `## Playtest` section so it's clear how to observe the story's behaviour after implementation:

```markdown
## Playtest

**Standalone:** Yes — run `go run main.go`, choose **Isometric Farm**, [steps to reproduce].

-- or --

**Standalone:** No — requires story [ID]-[slug] (input binding / next mechanic).
Until then, verified via unit tests only.
```

Spec Engineer fills this in. If the story is testable in isolation, provide the minimal steps. If it depends on a later story to wire up the trigger or UI, say so explicitly so the developer knows not to expect visible behaviour after this story alone.

### 3. Mock Generator (`@mock-generator`)
Inspects `internal/engine/contracts/` and `internal/engine/mocks/`, generates or updates mocks required by the spec.
- If spec requires mocks: generates them, updates `PROGRESS.md` with `[x]`, logs `[FINISHED]`.
- If spec has no contracts (e.g., leaf-utility package): marks `PROGRESS.md` with `[-]`, logs `[SKIPPED]` with reason.

### 4. TDD Specialist (`@tdd-specialist`)
Writes failing `_test.go` files (Red phase) that exactly match the Spec's acceptance criteria.
- Updates `PROGRESS.md` with test file path(s).

### 5. Feature Implementer (`@feature-implementer`)
Writes the minimum production code to make the failing tests pass (Green phase). Does not modify tests.
- Updates `PROGRESS.md` with production file path(s).

### 6. Workflow Gatekeeper (`@workflow-gatekeeper`)
Validates spec compliance, TDD cycle, and code quality. Runs Coverage Analyzer to confirm a positive delta. Only if all checks pass, runs `golangci-lint run ./...` as the final gate.
- Updates `PROGRESS.md` to `✅ Done`.
- Moves folder from `active/` to `done/` using `bash scripts/story.sh done <id-slug>`.

## Pipeline Flow

```
[Feature Request]
      ↓
Story Architect → Spec Engineer → Mock Generator → TDD Specialist → Feature Implementer → Gatekeeper
                                                                                               ↓
                                                                                     Coverage Analyzer
                                                                                     (verification only)
```

## When to Use the Full Pipeline

- New features or behaviours being added to the engine or game.
- Changes to existing state machines, physics, or scene lifecycle.
- Any work where the expected behaviour needs to be formally specified first.

## When to Skip Ahead

- **Known bug with a clear fix**: start at TDD Specialist (write a failing test that reproduces the bug, then fix it).
- **Coverage gap on already-understood code**: start at Mock Generator or TDD Specialist directly.
- **Refactor with no behaviour change**: skip to Feature Implementer, Gatekeeper validates no regressions.

## Useful Scripts

```bash
bash scripts/story.sh new <id-slug>       # Create story in backlog/
bash scripts/story.sh start <id-slug>     # Move backlog/ → active/
bash scripts/story.sh done <id-slug>      # Move active/ → done/
bash scripts/story.sh status              # List all stories by lane
go run scripts/next-id.go                 # Print next available story ID
go run scripts/kanban.go                  # Generate kanban.html board
```

## Notes

- See `.agents/constitution.md` for non-negotiable project standards (code style, testing, mocks, coverage goals).
- See `AGENTS.md` for testing strategy, patterns, and coverage targets.
- No commits are made by agents. Version control is the developer's responsibility.
