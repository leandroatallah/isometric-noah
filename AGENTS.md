# Agent Guidelines

**Scope:** Router only. Canonical rules live in `.agents/`; load only what the task needs.

## Canonical Sources

- Standards, gameplay invariants, code style, Git rules → `.agents/constitution.md`
- Test patterns and coverage priorities → `.agents/TESTING.md`
- Pipeline and fast path → `.agents/WORKFLOW.md`
- Package map → `.agents/ARCHITECTURE_MAP.md`
- Game design → `docs/GDD.md`
- Architecture decisions → `docs/adr/` — load only the ADR for the subsystem being changed
- Story history → `.agents/work/HISTORY.md` — load only for pre-`078` Firefly-era engine/kit questions
- Next work → `.agents/work/ROADMAP.md` and the active epic's `ROADMAP.md`
- Story state → `.agents/work/{backlog,active,done}/`

## Architecture

`game` → `kit` → `engine`. Engine must not import kit or game; kit must not import game.

## Workflow

Full pipeline: Story Architect → Spec Engineer → Implementer → Gatekeeper.
Human reviews `USER_STORY.md` after Story Architect before Spec Engineer writes `SPEC.md`.

Fast path for small changes: ≤1 package, no contract/package/state-machine/design change → edit directly, add/update focused test, run targeted `go test` and `golangci-lint`. No story folder.

See `.agents/WORKFLOW.md`.

## Before Closing Work

- Read `.agents/constitution.md` before changing gameplay, contracts, or tests.
- Run `go test ./...` and `golangci-lint run ./...`.
- Never commit or stage files. No AI attribution trailers.

## Story Scripts

```bash
bash scripts/story.sh new <id-slug>       # Create story in backlog/
bash scripts/story.sh start <id-slug>     # Move backlog/ → active/
bash scripts/story.sh done <id-slug>      # Move active/ → done/
bash scripts/story.sh status              # List all stories by lane
go run scripts/next-id.go                 # Print next available story ID
go run scripts/kanban.go                  # Generate kanban.html board
```

Do not move story folders manually.
