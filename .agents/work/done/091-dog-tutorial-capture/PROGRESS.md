# PROGRESS — 091-dog-tutorial-capture

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [x] Implementer
- [x] Gatekeeper

## Log
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-22]: Created `backlog/091-dog-tutorial-capture/USER_STORY.md` for docile forest-end dog tutorial, automatic `E` capture, companion-action activation, default companion follow, map/status feedback, and locked forest gate visibility.
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-22]: Started branch `091-dog-tutorial-capture`; wrote `SPEC.md` and `NOTES.md` covering empty initial companion slot, map animal marker/parser, docile wandering dog actor, scene runtime/HUD wiring, forest marker authoring, and deterministic test matrix.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-22]: Implemented empty initial companion slot and `dog_0` default companion activation in `internal/game/world/session.go`; held-input sync in `internal/game/entity/actors/animals/interaction.go`; Tiled `Animals` parser and docile wandering dog actor in `internal/game/entity/actors/npcs/animal_marker.go` and `internal/game/entity/actors/npcs/wild_dog.go`; scene animal runtime/HUD wiring in `internal/game/scenes/phases/isometric/animals.go` and `internal/game/scenes/phases/isometric/scene.go`; forest-end dog marker in `assets/tilemap/noah-forest/noah-forest.tmj`. Tests added/updated in `internal/game/entity/actors/npcs/{animal_marker_test.go,wild_dog_test.go}`, `internal/game/entity/actors/animals/animal_test.go`, `internal/game/world/{session_test.go,session_animals_test.go}`, `internal/game/scenes/phases/isometric/{animals_test.go,scene_session_test.go}`, and `internal/game/app/map_routing_test.go`. No contract changes or new shared mocks needed.
- [DeepSeek V4.1 Flash] [Gatekeeper] [2026-12-22]: Verified spec compliance (AC-1..AC-10), deterministic tests, and docs. Ran `go test ./...` (pass) and `golangci-lint run ./...` (0 issues). Coverage: npcs 85.8% (new files), animals 87.6%, world 90.0%, scenes/phases/isometric 79.6%, app 27.4%. Moved story to done.
- [DeepSeek V4.1 Flash] [Follow-up] [2026-12-22]: Removed dog wandering so the dog stays fixed at its map spot; changed animal status labels to show whenever the animal is on screen; added proximity tutorial dialogue, capture dialogue/reward feedback, activation feedback, and a corner tutorial mission list with strike-through done rows. Added/updated tests in npcs, animals, isometric phase scene, and hud. Ran `go test ./...` (pass) and `golangci-lint run ./...` (0 issues).
- [DeepSeek V4.1 Flash] [Follow-up 2] [2026-12-22]: Freeze scene and pause handling while dialogue is speaking or closing so Enter advances dialogue without opening the pause menu; increased dog approach dialogue range; added "Return home to the farm" tutorial task; transfer active animals to the hub/farm on return. Added/updated tests in engine app, npcs, world, and isometric phase scene. Ran `go test ./...` (pass) and `golangci-lint run ./...` (0 issues).
- [DeepSeek V4.1 Flash] [Follow-up 3] [2026-12-22]: Refined dialogue freeze to lock only actor movement and automatic movement in the isometric scene while scene updates, animations, and rendering continue; pause and interaction are suppressed during dialogue. Added freeze/resume test. Ran `go test ./...` (pass) and `golangci-lint run ./...` (0 issues).
