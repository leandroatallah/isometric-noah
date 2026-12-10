# PROGRESS — 083-iso-game-wiring

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [-] Mock Generator — no new interfaces; reuses kit iso scene + `bodyphysics` fixtures
- [x] TDD Specialist
- [x] Feature Implementer
- [x] Workflow Gatekeeper

## Log
- Registered `SceneIsometricPhase` (types, router, scene map) and phase ID 3.
- Added `assets/tilemap/iso-000.tmj` (6×6, 32×16 world pitch, diamond projection, PlayerStart).
- Minimal player: `NewIsoCharacter` on cody sprites, `ConfigureCharacter` for health/stats, no combat wiring.
- Demo `IsoConfig{TileW:32, TileH:16, OriginX:160}` so map world coords match `ParseBaseIso`.
- Tests: asset loads/renders (192×96), router mapping incl. panic path.
- `go build ./...`, `go test ./...`, golangci-lint: clean.
