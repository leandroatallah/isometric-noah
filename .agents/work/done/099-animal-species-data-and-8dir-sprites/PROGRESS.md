# PROGRESS — 099-animal-species-data-and-8dir-sprites

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [x] Implementer
- [x] Gatekeeper

## Log
- [DeepSeek V4.1 Flash] [Story Architect] [2026-12-24]: Created backlog story from 098 decision spec.
- [DeepSeek V4.1 Flash] [Spec Engineer] [2026-12-25]: Started story and wrote SPEC.md and NOTES.md.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-25]: Added assets/entities/animals/species.json and typed validated loader in internal/game/entity/actors/animals/species.go.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-25]: Added scripts/gen/animals/main.go, generated 32x32 4-direction idle/walk art for dog, cow, horse, goat, wolf, updated dog/cow and added horse/goat/wolf entity JSON, removed dog/cow hurt/die and old s-direction files, updated DIRECTIONS.md.
- [DeepSeek V4.1 Flash] [Implementer] [2026-12-25]: Tests: animals/species_test.go, animals/species_assets_test.go; updated npcs/cow_test.go, npcs/iso_init_npcs_test.go, npcs/farm_animal_test.go, scenes/phases/isometric/player_footprint_test.go for 32x32 dog and 4-direction art. Production: animals/species.go, assets/entities/animals/species.json, assets/entities/npcs/*.json, assets/images/{dog,cow,horse,goat,wolf}/*.png, scripts/gen/animals/main.go.
- [DeepSeek V4.1 Flash] [Gatekeeper] [2026-12-25]: `go test ./...` passed; `golangci-lint run ./...` passed (0 issues). Coverage: animals 84.3%, npcs 89.6%, game isometric scene 81.9%. All ACs mapped in SPEC.md. No map files changed.
