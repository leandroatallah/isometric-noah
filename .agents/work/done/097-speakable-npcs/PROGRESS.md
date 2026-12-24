# PROGRESS — 097-speakable-npcs

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [x] Implementer
- [x] Gatekeeper

## Log
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-24]: Created blank boilerplate story for new NPCs that Noah can speak with.
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-24]: Added game context, 12 fill-in questions, and 13 draft acceptance criteria for human review.
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-24]: Recorded human answers (generic human NPCs, 0-2 random at farm and Ark site, no forest NPCs, placeholder art, repeat line, E touch range, wander non-blocking, freeze only NPC and Noah, exits win, session persistence) and rewrote the final 15 acceptance criteria for human review.
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-24]: Started story and wrote SPEC.md and NOTES.md.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-24]: Added VillagerNPC, villager data loader/picker, random scene spawning, session talked state, kit interaction priority and speaker-only dialogue freeze.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-24]: Tests: villager_test.go, villagers_test.go, interaction_priority_test.go, session_npcs_test.go. Production: villager.go, villager_data.go, villagers.go, iso_init_npcs.go, scene.go (game and kit), interaction.go, session.go, engine scene InitNPCs nil guard.
- [DeepSeek V4.1 Flash] [Gatekeeper] [2026-12-24]: `go test ./...` passed; `golangci-lint run ./...` passed (0 issues). Coverage: npcs 89.7%, world 91.8%, kit isometric scene 61.8%, game isometric scene 82.8%, engine scene 74.8%. All 15 ACs mapped in SPEC.md.
