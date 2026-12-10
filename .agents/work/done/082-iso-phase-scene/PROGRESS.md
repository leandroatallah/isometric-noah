# PROGRESS — 082-iso-phase-scene

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [-] Mock Generator — no new engine interfaces; scene test mock embeds `*bodyphysics.CollidableBody` + `IsoDrawable`/`Player`
- [x] TDD Specialist
- [x] Feature Implementer
- [x] Workflow Gatekeeper

## Log
- Composition over duplication: `IsoPhaseScene` embeds `BeatemupPhaseScene`; draw order, per-body draw, shadows and camera injected via hooks.
- Added `draworder.SortByIsoDepth` (stable, key `x16+y16`).
- Added `shadow.DrawAt` for precomputed (projected) bounds.
- Fixed `IsoCharacter.ScreenPosition` double altitude subtraction (used `GetPositionMin`, which already subtracts altitude).
- Tilemap receives `IsoProjection` on `OnStart` when `orientation == "isometric"`.
- Coverage: `internal/kit/scenes/phases/isometric` 93.3%; `go test ./...` green; golangci-lint 0 issues.
