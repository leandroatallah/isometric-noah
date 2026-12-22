# PROGRESS — 089-ark-construction

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [x] Implementer
- [x] Gatekeeper

## Log
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-17]: Created `backlog/089-ark-construction/USER_STORY.md` for Ark progress, atomic deposits, staged visuals, and gated forest unlock.
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-17]: Moved story to `active/`; wrote `SPEC.md` and `NOTES.md`. Key decisions: atomic full-stage deposits owned by `ark.Progress`, `Session.Ark`, Tiled landmark `ark` + gated forest exit, Ark HUD, placeholder stage visuals. No new engine contracts; Mock Generator can be skipped. Red-phase test matrix included.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-22]: Red-phase tests added in `internal/game/entity/items/materials_test.go`, `internal/game/ark/{progress,site}_test.go`, `internal/game/world/{session,exit}_test.go`, `internal/engine/render/tilemap/map_data_test.go`, `internal/game/ui/hud/ark_test.go`, `internal/game/scenes/phases/isometric/scene_session_test.go`, and `internal/game/app/map_routing_test.go`; updated hub/forest expectations for the edited maps. Implemented `Materials.Spend`, `ark.Progress`/`DefaultStages`/`FormatCost`, `ark.Site`, `Session.Ark`/`ArkProgress`, `NewGatedExit`/`Locked`, Tiled gate fields and landmark properties, `ArkHUD`, scene wiring, hub forest gate, and edited Ark-site/hub map data (Ark landmark, house landmark restored, Ark-site return spawn fixed). No new engine contracts; mock step skipped.
- [DeepSeek V4.1 Flash] [Gatekeeper] [2026-12-22]: Spec matrix verified; `go test ./...` passes and `golangci-lint run ./...` reports 0 issues. Changed-package coverage: `game/ark` 89.0%, `game/world` 87.0%, `game/ui/hud` 84.3%, `game/scenes/phases/isometric` 69.6% (+2.6 pts from 093), `game/app` 15.8%; map JSON valid. Story complete.
- [DeepSeek V4.1 Flash] [Follow-up] [2026-12-22]: Replaced staged full-cost deposits with a single flat `6 wood, 3 stone` requirement and partial deposits, added resource collection caps and blocked prompts, replaced the Ark rectangle with sprite assets, added the 3-second black-screen completion return, fixed tree chop shake reset, and updated HUD/scene/tests/docs.
