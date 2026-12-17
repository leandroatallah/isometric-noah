# PROGRESS — 093-hub-and-world-routing

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [-] Mock Generator — no new engine contracts; routing uses small package interfaces and real phase/scene test doubles
- [x] TDD Specialist
- [x] Feature Implementer
- [x] Workflow Gatekeeper

## Log
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-17]: Wrote `SPEC.md` and `NOTES.md` for hub/world routing, session persistence, and Tiled map data.
- [DeepSeek V4.1 Flash] [Mock Generator] [2026-12-17]: Skipped — no new engine contracts; routing uses package-local interfaces and real test doubles.
- [DeepSeek V4.1 Flash] [TDD Specialist] [2026-12-17]: Added failing tests in `internal/game/world/{session,router,exit}_test.go`, `internal/engine/render/tilemap/map_data_test.go`, `internal/engine/scene/scene_tilemap_spawn_test.go`, `internal/kit/scenes/phases/isometric/{interaction_start,scene_spawn}_test.go`, `internal/game/scenes/phases/isometric/scene_session_test.go`, and `internal/game/app/map_routing_test.go`; updated NPC/hub expectations for cow-only Tiled NPCs.
- [DeepSeek V4.1 Flash] [Feature Implementer] [2026-12-17]: Implemented Tiled `Exits`/`SpawnPoints`/`Landmarks` parsing, generic spawn resolution/positioning, kit spawn option and held-E edge guard, game `world` session/router/exit, session-wired isometric scene with dog companion and house placeholder, phase 3/4/5 registry, hub map routing data, and forest/ark-site stub maps with local tileset assets.
- [DeepSeek V4.1 Flash] [Workflow Gatekeeper] [2026-12-17]: `go test ./...` and `go test -cover ./...` pass (new `game/world` 86.7%, `game/scenes/phases/isometric` 67.0%); `golangci-lint run ./...` reports 0 issues. Story complete.
