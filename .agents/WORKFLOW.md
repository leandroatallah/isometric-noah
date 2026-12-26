# Spec-Driven Development (SDD) Pipeline

**Scope:** Pipeline stages, story folders, `PROGRESS.md` rules. Testing patterns → `.agents/TESTING.md`. Standards → `.agents/constitution.md`.

## Design Source

Every feature traces to `docs/GDD.md` or a decision in `docs/adr/`. Read only the relevant ADR. Raise conflicts with the GDD before writing a spec.

## Story Folders

```
.agents/work/
├── backlog/[ID]-[slug]/
│   ├── USER_STORY.md   ← Story Architect
│   └── PROGRESS.md
├── active/[ID]-[slug]/
│   ├── USER_STORY.md
│   ├── SPEC.md         ← Spec Engineer (agent-optimized)
│   ├── NOTES.md        ← Spec Engineer (human context)
│   └── PROGRESS.md
└── done/[ID]-[slug]/
    └── ...
```

`PROGRESS.md` is the source of truth for per-story state. Cross-story sequencing lives in the active epic's `ROADMAP.md`; see `.agents/work/ROADMAP.md`.

## PROGRESS.md

```markdown
# PROGRESS — [ID]-[slug]

**Status:** 🔄 Active   (or 📋 Backlog, ✅ Done)

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [ ] Implementer
- [ ] Gatekeeper

## Log
- [Model] [Agent] [YYYY-MM-DD]: Action or decision
```

Rules:

- Mark `[/]` when starting a stage, `[x]` when done, `[-]` when skipping with a reason.
- Log start and finish. Append only; do not delete earlier entries.
- Log actions and results. Put rationale and tradeoffs in `NOTES.md`.
- `scripts/story.sh new` creates the folder; `start` and `done` update status.
- Do not rewrite historical `done/` story checklists or logs.

## Stages

### 1. Story Architect (`@story-architect`)

Writes `backlog/[ID]-[slug]/USER_STORY.md` and `PROGRESS.md`.

**Human review gate:** Present `USER_STORY.md` and stop. The human validates and steers the story before any `SPEC.md` is written.

### 2. Spec Engineer (`@spec-engineer`)

Starts only after human approval. Moves the story with `bash scripts/story.sh start <id-slug>`.

Writes:

- `SPEC.md` — agent-optimized: signatures, pseudocode, pre/act/post test triples, contracts/mocks, AC tags. Under 200 lines for medium, 400 for large.
- `NOTES.md` — human context, max one page: Design Choices, Risks & Quirks, Future, Playtest.

### 3. Implementer (`@implementer`)

Owns the Red-Green cycle.

- Generate/update mocks only if contracts change; otherwise skip and log why.
- Write failing table-driven tests; confirm the Red failure is missing behavior.
- Write minimum production code until tests pass. Do not modify tests.
- Update `PROGRESS.md` with test and production file paths.

### 4. Gatekeeper (`@gatekeeper`)

Validates spec compliance, Red-Green cycle, coverage delta for changed packages, docs, and standards. Runs `golangci-lint run ./...` only after those pass.

On success: mark `Gatekeeper` `[x]`, set Status to `✅ Done`, log coverage delta, and run `bash scripts/story.sh done <id-slug>`.
On failure: log the rejection and backtrack target; do not move the folder.

## Fast Path for Small Changes

Use directly, without a story folder or planning agents:

- One package, no contract change, no new package/state machine, no design decision.
- Main agent edits, adds/updates a focused test if behavior changes, runs targeted `go test` and `golangci-lint`.
- If scope grows beyond this, switch to the full pipeline.

## Medium Lane for Normal Features

Use when the change is too big for the fast path but changes no shared contract (`internal/engine/contracts/`) and adds no package or state machine.

1. Story Architect writes `USER_STORY.md`; the human approves it.
2. `bash scripts/story.sh start <id-slug>`.
3. Main agent implements with tests from the user story. No `SPEC.md` or `NOTES.md`.
4. Run `go test ./...` and `golangci-lint run ./...`, then review the diff (`/code-review`).
5. In `PROGRESS.md`, mark `Spec Engineer` and `Gatekeeper` `[-]` (medium lane), mark `Implementer` `[x]`, log the test and review results, set Status to `✅ Done`.
6. `bash scripts/story.sh done <id-slug>`.

If scope grows past these limits, switch to the full pipeline.

## Pipeline Flow

```
[Feature] → Story Architect → human review → Spec Engineer → Implementer → Gatekeeper
```

## Useful Scripts

```bash
bash scripts/story.sh new <id-slug>
bash scripts/story.sh start <id-slug>
bash scripts/story.sh done <id-slug>
bash scripts/story.sh status
go run scripts/next-id.go
go run scripts/kanban.go
```

## Notes

- Version control belongs to the developer. Commit rules → `.agents/constitution.md` §Git.
- Load `HISTORY.md` only for pre-`078` Firefly-era engine/kit context. Load ADRs only for the subsystem being changed.
