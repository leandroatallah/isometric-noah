# PROGRESS — 090-animal-capture-taming-core

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [x] Implementer
- [x] Gatekeeper

## Log
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-22]: Created `backlog/090-animal-capture-taming-core/USER_STORY.md` for reusable animal behaviour, event-driven taming rules, puzzle progress, capture/use activation, session state, Tiled animal/puzzle schema, and status feedback. Automatic taming is the concrete rule; dog tutorial content is deferred to `091`.
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-22]: Moved story to `active/`; wrote `SPEC.md` and `NOTES.md` for animal behaviour/lifecycle/use, event-driven `TamingRule` + `AutomaticRule`, `puzzles.Progress`/`StepRule`, explicit `E` capture and `C` companion activation, session capture/active records, Tiled `Animals`/`Puzzles` markers, status overlay/HUD, and tests. Existing dog companion wiring preserved for `091`.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-22]: Wrote failing tests in `animals/`, `puzzles/`, `world/session_animals_test.go`, `tilemap/marker_test.go`, and `hud/animal_status_test.go`; Red confirmed for missing production symbols/behaviour. No engine contract changes, so no mocks generated.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-22]: Implemented `internal/game/entity/actors/animals/{behaviour,rule,animal,interaction,status}.go`, `internal/game/puzzles/{progress,step_rule}.go`, `world.Session` animal records, Tiled `Animals`/`Puzzles` marker parsing, `AnimalStatusHUD`, `[C]` companion prompt, and `KeyC` `CompanionAction`. Focused tests and full `go test ./...` pass; `golangci-lint run ./...` clean.
- [DeepSeek V4.1 Flash] [Gatekeeper] [2026-12-22]: Verified scope/ACs, Red-Green history, deterministic headless tests, no `_ =`/sleep, engine/kit layering, and updated docs (`ROADMAP.md`, `EPIC.md`, `ARCHITECTURE_MAP.md`). Full `go test ./...` passes. Coverage: new `animals` 87.3% and `puzzles` 100.0%; existing `tilemap` 86.8→87.3%, `hud` 86.8→88.3%, `world` 87.4→89.9%, `input` 100.0% maintained. `golangci-lint run ./...` 0 issues. Ready to move to `done/`.
