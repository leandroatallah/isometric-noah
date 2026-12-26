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

## Generated Files

Edit sources in `.agents/` only, then regenerate. Lefthook does this on commit.

- Agents: `.agents/agents/` → `make sync-agents` → `.claude/`, `.gemini/`, `.kiro/`, `.opencode/`
- Skills: `.agents/skills/` → `make sync-skills` → symlinks in `.claude/`, `.kiro/` (OpenCode and Gemini read `.agents/skills/` directly)

## Workflow

Three lanes: fast (small), medium (normal feature), full (new contract, package, or state machine).

The agent picks the lane from the request; the user does not need to name it. State the chosen lane in one line before starting. If scope grows, say so and switch lanes.

**Effort check (Claude Code):** only when the request looks clearly hard or clearly trivial, run `echo $CLAUDE_EFFORT` before starting.

- Hard (design decision, unclear bug, shared contract, cross-package) on `low`/`medium`: stop, suggest `/effort high`, wait for the reply.
- Trivial on `xhigh`/`max`: stop, suggest `/effort medium`, wait for the reply.
- Trivial on `high`: mention it in one line and continue.
- Otherwise continue without comment. Pipeline agents set their own effort.

Full pipeline: Story Architect → Spec Engineer → Implementer → Gatekeeper.
Human reviews `USER_STORY.md` after Story Architect before Spec Engineer writes `SPEC.md`.

Fast path for small changes: ≤1 package, no contract/package/state-machine/design change → edit directly, add/update focused test, run targeted `go test` and `golangci-lint`. No story folder.

Medium lane: user story → human approval → implement with tests → review. No `SPEC.md`.

See `.agents/WORKFLOW.md`.

## Reports

Write short, normal sentences with important information first. Give detail only when asked.

- Finished task: **Done** / **Check** (one thing to try) / **Watch out** (only if risky, skipped, or failing).
- Plan: **Goal** / **You decide** (with recommendation) / **Steps**.

## Before Closing Work

- Read `.agents/constitution.md` before changing gameplay, contracts, or tests.
- Run `go test ./...` and `golangci-lint run ./...`.
- Commit or stage only when the user explicitly asks; each request covers that commit only. Never push or merge unless asked. No AI attribution trailers.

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
