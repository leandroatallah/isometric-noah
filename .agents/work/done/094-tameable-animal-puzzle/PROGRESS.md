# PROGRESS — 094-tameable-animal-puzzle

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [x] Implementer
- [x] Gatekeeper

## Log
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-22]: Created `backlog/094-tameable-animal-puzzle/USER_STORY.md` for the first concrete non-automatic taming rule, skittish animal sector, status feedback, failure knockback/reset, capture persistence, and regression coverage.
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-22]: Refined after human review: forest sector, cow actor, `Call` key (`F`) step rule, session-stored progress, spook/rock-hit failure, and updated ACs/edge cases. Still awaiting approval.
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-22]: Refined after human feedback: separate `Call` (`F`) and `Shout` (`G`) actions, cow mood (docile/stressed/hostile), three calm calls with retreat-and-reapproach, hostile on too-fast approach or shout with knockback/reset, tutorial teaches behaviour and mood, rocks and food rejected. Updated `docs/GDD.md`, epic, roadmap, and ACs. Still awaiting approval.
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-23]: Human approved the story. Moved `094-tameable-animal-puzzle` to `active/` with `scripts/story.sh start`.
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-23]: Wrote `SPEC.md` and `NOTES.md`: `Call`/`Shout` inputs, mood state, `StepRule` `NextStep`/`Restore`, session progress methods, cow marker schema, `WildCowNPC` update rules, HUD prompts, cow tutorial, and test plan. Spec stage complete.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-23]: Implemented `Call` (`F`) and `Shout` (`G`) input, mood state and status labels with call progress, named capture prompts, `StepRule.NextStep`/`Restore`, session animal progress, cow/call marker schema, `WildCowNPC` with mood/failure/reset/knockback/capture, cow runtime wiring, `[F] Call cow`/back-away hint HUDs, cow tutorial dialogue and rows, and forest `cow_0` marker. Added/updated tests in `animals`, `puzzles`, `world`, `npcs`, `hud`, `input`, `scenes/phases/isometric`, and `app`; adjusted existing dog status-label tests for the second map animal.
- [DeepSeek V4.1 Flash] [Gatekeeper] [2026-12-23]: `go test ./...` passed and `golangci-lint run ./...` reported 0 issues. Coverage: animals 88.8%, puzzles 98.7%, world 90.6%, npcs 86.0%, hud 91.4%, input 100.0%, isometric scene 80.7%. Updated GDD 5.3 (tame cow ignores failure until capture), EPIC and ROADMAP rows for `094`. Story closed.
